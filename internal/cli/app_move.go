package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/compat"
	"github.com/uvw/claudes/internal/park"
	"github.com/uvw/claudes/internal/paths"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/selection"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/transcripts"
)

// destination is the accounts token names. Sessions move to the first; one
// already in any of them stays, since ~/.claude and a cswap profile can both
// hold the same login.
func (app *App) destination(token string) ([]*account, error) {
	found, err := app.Found.Resolve(token)
	if err != nil {
		return nil, err
	}
	var out []*account
	for _, f := range found {
		if i := slices.IndexFunc(app.Accounts, func(a *account) bool { return a.Dir == f.Dir }); i >= 0 {
			out = append(out, app.Accounts[i])
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no account %q", token)
	}
	return out, nil
}

type moving struct {
	move park.Move
	// job is what claude --bg --resume gets there: empty when the account
	// already has a job for the session, which then wakes.
	job claude.NewJob
	// asks is a session Claude Code may still stop to ask about its new
	// account.
	asks bool
}

// planMoves checks that each session can come back under to before any of
// them stops.
func (app *App) planMoves(ctx context.Context, sessions []claude.Session, to *account) (map[string]moving, error) {
	// listIn, unlike listedIn, keeps the listing app.current reads.
	there, err := app.listIn(ctx, []*account{to}, true)
	if err != nil {
		return nil, err
	}
	if err := app.compatible(ctx, there); err != nil {
		return nil, err
	}
	projects := transcripts.Store{Dir: filepath.Join(to.Dir, "projects")}
	target := accountUUID(to)
	out := map[string]moving{}
	for _, s := range sessions {
		path, err := projects.Find(s.SessionID, s.Cwd)
		if err != nil {
			return nil, refusal(fmt.Errorf("%s cannot move to %s: claude there would not find its transcript (%w)", s.Label(), to.Name, err))
		}
		m := moving{move: park.Move{FromDir: app.accountOf(s).Dir, Name: s.Name}}
		wakes := false
		if i := slices.IndexFunc(there, func(x claude.Session) bool { return x.SessionID == s.SessionID && x.JobID != "" }); i >= 0 {
			if dir := to.Jobs.Folder(there[i].JobID, s.SessionID); dir != "" && !paths.Same(dir, s.Cwd) {
				return nil, refusal(fmt.Errorf("%s has a job in %s under %s, which would wake there, not in %s. Remove it first with claudes gc %s --account %s",
					s.Label(), dir, to.Name, s.Cwd, there[i].JobID, shell.Arg(to.Name)))
			}
			wakes = true
		}
		if s.JobID != "" {
			from := app.accountOf(s)
			options, ok := from.Jobs.Options(s.JobID, s.SessionID)
			if !ok {
				if err := app.refuse(app.inAccount(from, filepath.Join("jobs", s.JobID, "state.json")),
					[]string{"no options saved for " + s.Label() + ", so its new job would start without them"}); err != nil {
					return nil, err
				}
			}
			pins, err := from.Jobs.PinSet()
			if err != nil {
				return nil, err
			}
			m.move.Options, m.move.Pinned = options, pins[s.JobID]
		}
		owner, _ := transcripts.Owner(path)
		home := owner != "" && owner == target
		m.move.Options, m.asks = switchAccount(m.move.Options, home)
		if wakes {
			m.asks = !home
		} else {
			m.job = claude.NewJob{Name: s.Name, Options: m.move.Options}
		}
		out[s.SessionID] = m
	}
	return out, nil
}

// switchAccount turns the account question off for a session leaving the
// account that started it, and back on for one going home. asks is true when
// it cannot turn the question off.
func switchAccount(options []string, home bool) (_ []string, asks bool) {
	if home {
		return claude.DisallowAccountSwitch(options), false
	}
	allowed, err := claude.AllowAccountSwitch(options)
	if err != nil {
		return options, true
	}
	return allowed, false
}

// accountUUID is the account a's Claude Code is signed in as, or "".
func accountUUID(a *account) string {
	c, err := claude.ReadConfig(a.ConfigFile)
	if err != nil {
		return ""
	}
	return c.AccountUUID()
}

// move is restart --to and hop.
func (app *App) move(ctx context.Context, sel selection.Selection, dests []*account, f *lifecycleFlags, text string) error {
	to := dests[0]
	var here, chosen []claude.Session
	for _, s := range sel.Chosen {
		if slices.Contains(dests, app.accountOf(s)) {
			here = append(here, s)
		} else {
			chosen = append(chosen, s)
		}
	}
	plans, err := app.planMoves(ctx, chosen, to)
	if err != nil {
		return err
	}
	byHand := func(s claude.Session) bool { return s.Interactive() && (!f.interactiveBG || app.host().Is(s)) }
	promptFor := func(s claude.Session) string {
		if app.host().Is(s) || byHand(s) || !app.midTurn(s) {
			return ""
		}
		return text
	}
	rows := make([]render.PlanRow, 0, len(chosen))
	for _, s := range chosen {
		note := ""
		switch {
		case app.host().Is(s):
			note = "this session: moved last, then parked for claudes resume"
		case promptFor(s) != "":
			note = "will be pinged"
		}
		if plans[s.SessionID].move.Pinned {
			note = render.JoinNotes(note, "pinned there too")
		}
		if plans[s.SessionID].asks && !byHand(s) {
			note = render.JoinNotes(note, "may ask to approve "+to.Name+": answer it in claudes attach")
		}
		note = render.JoinNotes(note, app.teamNote(s), app.accountNote(s))
		rows = append(rows, render.PlanRow{ID: s.ID(), Name: s.Label(), Label: render.Dash(s.Activity()), Cwd: s.Cwd, Note: note})
	}
	if len(chosen) > 0 {
		app.printPlan("Moving to account "+to.Name+",", rows)
	}
	if len(here) > 0 {
		app.say("Already in account %s, left as they are: %s", to.Name, render.Labels(here))
		for _, s := range here {
			app.record(func(rep *report) {
				rep.LeftOut = append(rep.LeftOut, render.Result(s, "already in account "+to.Name, ""))
			})
		}
	}
	if len(chosen) == 0 {
		app.printLeftOut(sel, "moved")
		return nil
	}
	if proceed, err := app.gate(f.planFlags, "Move these sessions?"); !proceed {
		if err == nil {
			app.printLeftOut(sel, "moved")
		}
		return err
	}

	others, host := app.host().Split(chosen)
	var failures []render.Failure
	var manual []claude.Session
	rest := inParallel(ctx, f.parallel.n, others, func(ctx context.Context, s claude.Session) {
		s, running, err := app.current(ctx, s)
		switch {
		case err != nil:
			inLane(ctx, func() {
				failures = append(failures, render.Failure{Label: s.Label(), Reason: err.Error(), Of: s})
				app.progressFailed(s)
			})
			return
		case !running:
			inLane(ctx, func() { app.progress("skipped", s, ", which stopped meanwhile") })
			return
		}
		e := app.moveEntry(s, to, plans[s.SessionID].move)
		prompt := promptFor(s)
		if byHand(s) {
			err = app.parkEntryAndStop(ctx, s, e)
		} else {
			err = app.relaunchTo(ctx, s, e, plans[s.SessionID].job, prompt)
		}
		inLane(ctx, func() {
			switch {
			case err != nil:
				failures = append(failures, render.Failure{Label: s.Label(), Reason: err.Error(), Of: s})
				app.progressFailed(s)
			case byHand(s):
				s.ConfigDir = to.ConfigDir
				manual = append(manual, s)
				app.progress("stopped", s, "")
			case prompt != "":
				app.progress("moved", s, " and pinged")
			default:
				app.progress("moved", s, "")
			}
		})
	})
	notReached(app, rest)
	printManual(app, "Resume each interactive session in its own terminal, or run claudes resume:", manual)
	app.printLeftOut(sel, "moved")
	result := app.reportFailures(failures)
	if host != nil && ctx.Err() == nil {
		if err := app.moveHost(ctx, *host, app.moveEntry(*host, to, plans[host.SessionID].move)); err != nil {
			app.warn("claudes: this session (%s): %v", host.Label(), err)
			return errSomeFailed
		}
	}
	return result
}

func (app *App) moveEntry(s claude.Session, to *account, m park.Move) park.Entry {
	e := park.FromSession(s, app.midTurn(s), app.Now().UTC().Format(time.RFC3339))
	e.Account, e.AccountDir, e.Move = to.Name, to.Dir, &m
	return e
}

func (app *App) parkEntryAndStop(ctx context.Context, s claude.Session, e park.Entry) error {
	if err := app.Park.Update(func(entries []park.Entry) []park.Entry { return park.Merge(entries, []park.Entry{e}) }); err != nil {
		return err
	}
	if err := app.stopSession(ctx, s); err != nil {
		return app.stopFailed(ctx, s, err)
	}
	return nil
}

// relaunchTo is relaunch into the account e names. The session stays parked
// until its old job is gone, so claudes resume can finish a move cut short.
func (app *App) relaunchTo(ctx context.Context, s claude.Session, e park.Entry, job claude.NewJob, prompt string) error {
	if !paths.IsDir(s.Cwd) {
		return fmt.Errorf("directory %s is gone, so it was not stopped", s.Cwd)
	}
	if err := app.parkEntryAndStop(ctx, s, e); err != nil {
		return err
	}
	parked := "Still parked: run claudes resume " + shell.Arg(s.ID())
	if err := app.waitGone(ctx, s); err != nil {
		return fmt.Errorf("stopped, but not moved (%w). %s", err, parked)
	}
	landed, err := app.resumeAs(ctx, app.parkedConfigDir(e), s.SessionID, s.Cwd, prompt, job)
	if errors.Is(err, errNotYetRunning) {
		inLane(ctx, func() { app.warn("claudes: %s: %v.", s.Label(), err) })
		return nil
	} else if err != nil {
		return fmt.Errorf("stopped, but not resumed under %s (%w). %s", e.Account, err, parked)
	}
	if err := app.finishMove(ctx, e, landed); err != nil {
		return fmt.Errorf("%w. %s", err, parked)
	}
	return app.unpark(s.SessionID)
}

// finishMove pins the job a moved session landed in when its old one was
// pinned, then removes the old job, so claude --bg --resume in the old
// account cannot wake a second copy.
func (app *App) finishMove(ctx context.Context, e park.Entry, landed claude.Session) error {
	from := app.Found.ConfigDirOf(e.Move.FromDir)
	if !landed.Running() || landed.ConfigDir == from {
		return fmt.Errorf("not running under %s, so its old job stays", e.Account)
	}
	var errs []error
	if e.Move.Pinned && landed.JobID != "" {
		if err := app.pinIn(app.accountAt(landed.ConfigDir), landed.JobID); err != nil {
			errs = append(errs, fmt.Errorf("moved, but not pinned under %s: %w", e.Account, err))
		}
	}
	if e.JobID != "" {
		ctx := context.WithoutCancel(ctx)
		out, err := app.Agents.Remove(ctx, from, e.JobID)
		if err == nil {
			after, listErr := app.Agents.Sessions(ctx, from, true)
			if reason := checkRemoved(e.JobID, from, out, after, listErr); reason != "" {
				err = errors.New(reason)
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("moved, but its old job %s stays: %w", e.JobID, err))
		}
	}
	return errors.Join(errs...)
}

func (app *App) pinIn(a *account, jobID string) error {
	current, err := a.Jobs.Pins()
	if err != nil {
		return err
	}
	if err := app.refuse(app.inAccount(a, "pins.json"), compat.CheckPins(current)); err != nil {
		return err
	}
	_, err = a.Jobs.SetPinned([]string{jobID}, true)
	return err
}

// moveHost parks the session running claudes under the account it moves to,
// then stops it. It cannot resume itself once stopped.
func (app *App) moveHost(ctx context.Context, host claude.Session, e park.Entry) error {
	if err := app.Park.Update(func(entries []park.Entry) []park.Entry { return park.Merge(entries, []park.Entry{e}) }); err != nil {
		return err
	}
	app.say("\nMoving this session (%s) last. Output ends here. To bring it back under %s, run claudes resume.", host.Label(), e.Account)
	if host.Interactive() {
		moved := host
		moved.ConfigDir = app.parkedConfigDir(e)
		app.say("Or run, in its terminal:\n  %s", moved.ManualCommand())
		app.record(func(rep *report) {
			x := render.EntryOf(host)
			x.Command = moved.ManualCommand()
			rep.Manual = append(rep.Manual, x)
		})
	}
	app.lastWords(host, "moving")
	if err := app.stopSession(ctx, host); err != nil {
		return app.stopFailed(ctx, host, err)
	}
	return nil
}
