package cli

import (
	"context"
	"errors"
	"slices"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/park"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/selection"
	"github.com/uvw/claudes/internal/target"
)

// resumable is a session resume can bring back: a parked entry, or a stopped
// session named as a target. dir is how claude reaches its account.
type resumable struct {
	park.Entry
	parked bool
	dir    claude.ConfigDir
}

// ManualCommand is the shell command that brings the session back by hand,
// under its own account.
func (r resumable) ManualCommand() string {
	return r.dir.ResumeCommand(r.SessionID, r.Cwd, r.Interactive())
}

func (app *App) resumeCommand() *cobra.Command {
	var f lifecycleFlags
	cmd := &cobra.Command{
		Use:     "resume [TARGET...]",
		Aliases: []string{"up"},
		Short:   "Bring paused sessions back, or recover stopped ones by name",
		Long: `Bring back the sessions claudes pause stopped. With targets, resumes those:
parked sessions, or any stopped or failed session by name, such as one killed by
accident.

--ping sends a prompt to parked sessions that were mid-turn when paused, and to
every named session that was not parked.

An interactive session stays parked until it is seen running again, so its
command is printed by every resume until then. --forget drops it instead.`,
		ValidArgsFunction: app.completeResumable,
		RunE: func(cmd *cobra.Command, args []string) error {
			if f.forget {
				return app.forget(args, f.dryRun)
			}
			return app.resume(cmd.Context(), args, &f)
		},
	}
	f.addCommon(cmd, app.completeResumeSkip)
	f.addPing(cmd, app.pingPrompt(defaultPing), app.Config.Restart.Ping.On)
	app.addForce(cmd, forceUsage)
	cmd.Flags().BoolVar(&f.interactiveBG, "interactive-bg", false, "resume interactive sessions in the background, not print commands")
	cmd.Flags().BoolVar(&f.forget, "forget", false, "drop the named sessions from the park list without resuming them")
	app.addParallel(cmd, &f.parallel)
	return cmd
}

func (app *App) forget(targets []string, dryRun bool) error {
	if len(targets) == 0 {
		return errors.New("--forget needs the sessions to drop")
	}
	if dryRun {
		entries, err := app.Park.Load()
		if err != nil {
			return err
		}
		picked, err := target.Resolve(targets, slices.DeleteFunc(entries, func(e park.Entry) bool { return !app.parkedSelected(e) }))
		if err != nil {
			return err
		}
		for _, e := range picked {
			app.say("Would drop from the park list: %s", e.Label())
			app.record(func(r *report) { r.Plan = append(r.Plan, render.EntryOf(e)) })
		}
		app.dryRunDone()
		return nil
	}
	var dropped []park.Entry
	var resolveErr error
	err := app.Park.Update(func(entries []park.Entry) []park.Entry {
		mine := slices.DeleteFunc(slices.Clone(entries), func(e park.Entry) bool { return !app.parkedSelected(e) })
		if dropped, resolveErr = target.Resolve(targets, mine); resolveErr != nil {
			return entries
		}
		return slices.DeleteFunc(entries, func(e park.Entry) bool {
			return slices.ContainsFunc(dropped, func(p park.Entry) bool { return p.SessionID == e.SessionID })
		})
	})
	if err = errors.Join(resolveErr, err); err != nil {
		return err
	}
	for _, e := range dropped {
		app.say("Dropped from the park list: %s", e.Label())
		app.record(func(r *report) {
			x := render.EntryOf(e)
			x.Result = "forgotten"
			r.Results = append(r.Results, x)
		})
	}
	return nil
}

func (app *App) resume(ctx context.Context, targets []string, f *lifecycleFlags) error {
	text := f.text()
	if err := app.Agents.CheckPrompt(text); err != nil {
		return err
	}
	entries, err := app.Park.Load()
	if err != nil {
		return err
	}
	if len(targets) == 0 && !slices.ContainsFunc(entries, app.parkedSelected) {
		app.say("Nothing is parked.")
		return nil
	}
	// A session that runs under any account counts as running, since
	// resuming it would start a copy.
	listed, err := app.listedIn(ctx, app.Accounts, true)
	if err != nil {
		return err
	}
	running := map[string]bool{}
	for _, s := range listed {
		if s.Running() {
			running[s.SessionID] = true
		}
	}

	candidates := make([]resumable, 0, len(entries))
	parkedIDs := map[string]bool{}
	for _, e := range entries {
		if !app.parkedSelected(e) {
			continue
		}
		candidates = append(candidates, resumable{Entry: e, parked: true, dir: app.parkedConfigDir(e)})
		parkedIDs[e.SessionID] = true
	}
	picked := candidates
	if len(targets) > 0 {
		for _, s := range listed {
			if !parkedIDs[s.SessionID] && slices.Contains(app.selected(), app.accountOf(s)) {
				e := app.parkEntry(s, true, "")
				candidates = append(candidates, resumable{Entry: e, dir: s.ConfigDir})
			}
		}
		if picked, err = target.Resolve(targets, candidates); err != nil {
			return err
		}
	}

	skip, err := selection.Skip(f.skip, candidates, func(r resumable) string { return r.SessionID })
	if err != nil {
		return err
	}
	var todo, already, skippedHere []resumable
	for _, r := range picked {
		switch {
		case running[r.SessionID]:
			already = append(already, r)
		case skip[r.SessionID]:
			skippedHere = append(skippedHere, r)
		default:
			todo = append(todo, r)
		}
	}

	printsCommand := func(r resumable) bool { return r.Interactive() && !f.interactiveBG }
	promptFor := func(r resumable) string {
		if r.WasBusy {
			return text
		}
		return ""
	}
	if len(todo) > 0 {
		rows := make([]render.PlanRow, 0, len(todo))
		for _, r := range todo {
			label, note := "idle", ""
			if r.WasBusy && r.parked {
				label = "was busy"
			}
			if !r.parked {
				label = "stopped"
			}
			switch {
			case printsCommand(r):
				note = "interactive: prints its command"
			case promptFor(r) != "":
				note = "will be pinged"
			}
			if app.multi() {
				note = render.JoinNotes(note, "account "+app.accountAt(r.dir).Name)
			}
			rows = append(rows, render.PlanRow{ID: r.ShortID(), Name: r.Label(), Label: label, Cwd: r.Cwd, Note: note})
		}
		app.printPlan("Resuming", rows)
	}
	for _, r := range already {
		if _, ok := landed(r, listed); ok {
			app.say("Already running under account %s, so its move finishes now: %s", r.Account, r.Label())
		} else if r.parked {
			app.say("Already running, dropped from the park list: %s", r.Label())
		} else {
			app.say("Already running: %s", r.Label())
		}
	}
	if len(skippedHere) > 0 {
		app.say("Skipped, still parked: %s", render.Labels(skippedHere))
	}
	if len(todo) > 0 || f.dryRun {
		if proceed, err := app.gate(f.planFlags, "Resume these sessions?"); !proceed {
			return err
		}
	}

	// Parked entries stay unless they are resumed or already running. An
	// interactive one stays until it is seen running, since its command is
	// only printed here.
	done := map[string]bool{}
	var failures []render.Failure
	for _, r := range already {
		if err := app.finishMoveIfLanded(ctx, r, listed); err != nil {
			failures = append(failures, render.Failure{Label: r.Label(), Reason: err.Error(), Of: r})
			continue
		}
		done[r.SessionID] = true
	}
	var manual []resumable
	rest := inParallel(ctx, f.parallel.n, todo, func(ctx context.Context, r resumable) {
		if printsCommand(r) {
			inLane(ctx, func() { manual = append(manual, r) })
			return
		}
		prompt := promptFor(r)
		err := app.resumeParked(ctx, r, prompt)
		inLane(ctx, func() {
			switch {
			case errors.Is(err, errNotYetRunning):
				// It stays parked. If it never came up, the next claudes
				// resume tries again; if it did, that run skips it as running.
				app.warn("claudes: %s: %v.", r.Label(), err)
			case err != nil:
				failures = append(failures, render.Failure{Label: r.Label(), Reason: err.Error(), Of: r})
				app.progressFailed(r)
				return
			default:
				done[r.SessionID] = true
			}
			if prompt != "" {
				app.progress("resumed", r, " and pinged")
			} else {
				app.progress("resumed", r, "")
			}
		})
	})
	notReached(app, rest)

	printManual(app, "Resume each interactive session in its own terminal:", manual)
	var kept []park.Entry
	err = app.Park.Update(func(entries []park.Entry) []park.Entry {
		kept = slices.DeleteFunc(entries, func(e park.Entry) bool { return done[e.SessionID] })
		return kept
	})
	if err != nil {
		failures = append(failures, render.Failure{Label: "park file", Reason: err.Error()})
	}
	if len(kept) > 0 {
		app.say("\n%d session(s) still parked in %s.", len(kept), app.Park.Path)
	}
	return app.reportFailures(failures)
}

// resumeParked resumes r in the background, and finishes its move when it
// was moving to another account.
func (app *App) resumeParked(ctx context.Context, r resumable, prompt string) error {
	if r.Move == nil {
		return app.resumeSession(ctx, r.dir, r.SessionID, r.Cwd, prompt)
	}
	_, found, err := app.findJob(ctx, app.accountAt(r.dir), r.SessionID)
	if err != nil {
		return err
	}
	var job claude.NewJob
	if !found {
		job = claude.NewJob{Name: r.Move.Name, Options: r.Move.Options}
	}
	landed, err := app.resumeAs(ctx, r.dir, r.SessionID, r.Cwd, prompt, job)
	if err != nil {
		return err
	}
	return app.finishMove(ctx, r.Entry, landed)
}

func (app *App) finishMoveIfLanded(ctx context.Context, r resumable, listed []claude.Session) error {
	if s, ok := landed(r, listed); ok {
		return app.finishMove(ctx, r.Entry, s)
	}
	return nil
}

// landed is r running under the account it was moving to. One running
// anywhere else has left the move, and its old job stays.
func landed(r resumable, listed []claude.Session) (claude.Session, bool) {
	if r.Move == nil {
		return claude.Session{}, false
	}
	i := slices.IndexFunc(listed, func(x claude.Session) bool {
		return x.SessionID == r.SessionID && x.Running() && x.ConfigDir == r.dir
	})
	if i < 0 {
		return claude.Session{}, false
	}
	return listed[i], true
}
