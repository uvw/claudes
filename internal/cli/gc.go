package cli

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/park"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/selection"
	"github.com/uvw/claudes/internal/target"
	"github.com/uvw/claudes/internal/teams"
	"github.com/uvw/claudes/internal/trash"
)

func (app *App) gcCommand() *cobra.Command {
	olderThan := app.daysFlag(7 * 24 * time.Hour)
	var plan planFlags
	var withTeams, withPinned, purge bool
	cmd := &cobra.Command{
		Use:   "gc [TARGET...]",
		Short: "Remove finished background sessions from the list",
		Long: `Remove finished background sessions (done, stopped, or failed, with no process)
from the list with claude rm, which keeps each conversation and deletes its
worktree only when that is safe. With targets, removes those. Without, removes
every finished session last active longer ago than --older-than, except parked
ones, and pinned ones unless --pinned is given.

--teams removes the agent team directories under ~/.claude/teams and the task
lists under ~/.claude/tasks that Claude Code leaves behind: those of sessions
that no longer run and have not changed for longer than --older-than. They go to
the system trash; --purge deletes them for good.`,
		ValidArgsFunction: app.completeSessions(finishedSession, false),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if purge && !withTeams {
				return errors.New("--purge goes with --teams: claude rm keeps each conversation")
			}
			if withTeams {
				if len(args) > 0 {
					return errors.New("gc --teams takes no targets")
				}
				return app.gcTeams(ctx, gcTeamsOpts{olderThan: olderThan.d, plan: plan, withPinned: withPinned, purge: purge})
			}
			sessions, err := app.listed(ctx, true)
			if err != nil {
				return err
			}
			finished := slices.DeleteFunc(slices.Clone(sessions), func(s claude.Session) bool { return !selection.IsFinished(s) })
			var picked []claude.Session
			if len(args) > 0 {
				if picked, err = target.Resolve(args, sessions); err == nil {
					err = selection.RequireFinished(picked)
				}
			} else {
				picked, err = app.oldFinished(finished, app.Now().Add(-olderThan.d), withPinned)
			}
			if err != nil {
				return err
			}
			if len(picked) == 0 {
				app.say("Nothing to clean up.")
				return nil
			}
			rows := make([]render.PlanRow, 0, len(picked))
			for _, s := range picked {
				note := render.JoinNotes("last active "+render.Ago(app.Now(), app.lastActive(s)), app.accountNote(s))
				rows = append(rows, render.PlanRow{ID: s.ID(), Name: s.Label(), Label: s.State, Cwd: s.Cwd, Note: note})
			}
			app.printPlanOf("Removing", "session(s)", "STATE", rows)
			if proceed, err := app.gate(plan, "Remove these sessions from the list?"); !proceed {
				return err
			}
			return app.removeJobs(ctx, picked)
		},
	}
	cmd.Flags().Var(&olderThan, "older-than", "without targets, only sessions older than this, such as 7d, 12h, or today")
	cmd.Flags().BoolVar(&withTeams, "teams", false, "remove leftover agent team directories and task lists instead of sessions")
	cmd.Flags().BoolVar(&withPinned, "pinned", false, "without targets, remove pinned sessions too")
	cmd.Flags().BoolVar(&purge, "purge", false, "with --teams, delete for good instead of moving to the trash")
	plan.add(cmd)
	app.addForce(cmd, forceUsage)
	return cmd
}

// removeJobs removes picked with claude rm and reports a job still listed
// afterwards as a failure, whatever claude rm's exit code said.
func (app *App) removeJobs(ctx context.Context, picked []claude.Session) error {
	hand := context.WithoutCancel(ctx)
	type removal struct {
		s   claude.Session
		out string
		err error
	}
	var done []removal
	var removed, unreached []claude.Session
	for i, s := range picked {
		if ctx.Err() != nil {
			unreached = picked[i:]
			break
		}
		out, err := app.Agents.Remove(hand, s.ConfigDir, s.JobID)
		done = append(done, removal{s, out, err})
		if err == nil {
			removed = append(removed, s)
		}
	}
	var left []claude.Session
	var listErr error
	if len(removed) > 0 {
		left, listErr = app.listOwners(hand, removed...)
	}
	var failures []render.Failure
	for _, r := range done {
		reason := ""
		switch {
		case r.err != nil:
			reason = r.err.Error()
		case listErr != nil:
			reason = "claude rm finished, but listing the sessions again to check failed: " + listErr.Error()
		case slices.ContainsFunc(left, func(x claude.Session) bool { return x.JobID == r.s.JobID && x.ConfigDir == r.s.ConfigDir }):
			reason = "claude rm left it listed"
			if r.out != "" {
				reason += ": " + r.out
			}
		}
		if reason == "" {
			app.progress("removed", r.s, "")
			continue
		}
		failures = append(failures, render.Failure{Label: r.s.Label(), Reason: reason, Of: r.s})
		app.progressFailed(r.s)
	}
	notReached(app, unreached)
	return app.reportFailures(failures)
}

// oldFinished is the finished sessions last active before cutoff, except
// parked ones, and pinned ones unless withPinned.
func (app *App) oldFinished(finished []claude.Session, cutoff time.Time, withPinned bool) ([]claude.Session, error) {
	pins := map[string]bool{}
	if !withPinned {
		var err error
		if pins, err = app.protectedPins(finished); err != nil {
			return nil, err
		}
	}
	entries, err := app.Park.Load()
	if err != nil {
		return nil, fmt.Errorf("cannot read the park file, so cannot tell which sessions are paused: %w", err)
	}
	var out []claude.Session
	for _, s := range finished {
		isParked := slices.ContainsFunc(entries, func(e park.Entry) bool { return e.SessionID == s.SessionID })
		last := app.lastActive(s)
		if !pins[s.JobID] && !isParked && !last.IsZero() && last.Before(cutoff) {
			out = append(out, s)
		}
	}
	return out, nil
}

// lastActive is when a session last changed state: its state.json, or when it
// started if that is unknown.
func (app *App) lastActive(s claude.Session) time.Time {
	if t := app.accountOf(s).Jobs.LastActive(s.JobID); !t.IsZero() {
		return t
	}
	return s.Started()
}

// teamLeftover is a team directory or task list, in the account that keeps it.
type teamLeftover struct {
	teams.Leftover
	acct *account
}

// gcTeamsOpts are the flags of gc --teams.
type gcTeamsOpts struct {
	olderThan         time.Duration
	plan              planFlags
	withPinned, purge bool
}

// gcTeams removes the team directories and task lists of sessions that no longer
// run and that have not changed since olderThan ago, keeping a pinned
// session's unless withPinned.
func (app *App) gcTeams(ctx context.Context, o gcTeamsOpts) error {
	sessions, err := app.listed(ctx, true)
	if err != nil {
		return err
	}
	// Kept: a running session's, and one claudes resume or a pin brings back.
	// A pinned job id is its session's short id, so a pin keeps its team even
	// when claude agents no longer lists the session.
	keep := map[string]bool{}
	pinned := map[string]bool{}
	if !o.withPinned {
		if pinned, err = app.protectedPins(sessions); err != nil {
			return err
		}
		maps.Copy(keep, pinned)
	}
	for _, s := range sessions {
		if s.Running() || pinned[s.JobID] {
			keep[claude.ShortID(s.SessionID)] = true
		}
	}
	parked, err := app.Park.Load()
	if err != nil {
		return err
	}
	for _, e := range parked {
		keep[claude.ShortID(e.SessionID)] = true
	}
	var folders []teamLeftover
	for _, a := range app.selected() {
		found, err := a.Teams.Leftovers(keep, app.Now().Add(-o.olderThan))
		if err != nil {
			return err
		}
		for _, l := range found {
			folders = append(folders, teamLeftover{l, a})
		}
	}
	if len(folders) == 0 {
		app.say("No team directories or task lists to clean up.")
		return nil
	}
	rows := make([]render.PlanRow, 0, len(folders))
	for _, l := range folders {
		note := "last changed " + render.Ago(app.Now(), l.Modified)
		if app.multi() {
			note = render.JoinNotes(note, "account "+l.acct.Name)
		}
		rows = append(rows, render.PlanRow{ID: l.ID(), Name: l.Label(), Cwd: l.Path, Note: note})
	}
	app.printPlanOf("Removing", "team dir(s) and task list(s)", "", rows)
	if proceed, err := app.gate(o.plan, "Remove these team dirs and task lists?"); !proceed {
		return err
	}
	verb := "trashed"
	if o.purge {
		verb = "deleted"
	}
	var failures []render.Failure
	for i, l := range folders {
		if ctx.Err() != nil {
			notReached(app, folders[i:])
			break
		}
		rec := trash.Record{SessionID: l.ID(), Name: l.Label(), Cwd: l.Path}
		err := l.acct.Teams.Remove(l.Leftover, app.remover(o.purge, &rec))
		app.keepTrashed("gc --teams", rec)
		if err != nil {
			failures = append(failures, render.Failure{Label: l.Label() + " " + l.ID(), Reason: err.Error(), Of: l})
			app.progressFailed(l)
			continue
		}
		app.progress(verb, l, "")
	}
	return app.reportFailures(failures)
}
