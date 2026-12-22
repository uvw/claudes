package cli

import (
	"context"
	"errors"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/shell"
)

func (app *App) restartCommand() *cobra.Command {
	var f lifecycleFlags
	cmd := &cobra.Command{
		Use:     "restart [TARGET...]",
		Aliases: []string{"respawn"},
		Short:   "Restart running sessions: those named, or in the background",
		Long: `Restart running sessions. With targets, restarts exactly those. Without,
restarts every running background session except pinned ones, which --pinned, or
--all as in claude respawn, takes too, and those that lead an agent team at
work.

Background sessions are restarted with claude respawn. A session that is busy,
waiting on a question, or running a shell task comes back idle, so --ping sends
it a prompt to carry on: it is stopped and resumed with the prompt instead.
Interactive sessions are left alone unless asked.

Up to --parallel sessions restart at a time. The session running Claudes goes
last, alone, after everything else is printed, because stopping it ends this
command.

--to moves the named sessions to another account: each is parked and stopped
under its own account, then resumed under the new one, and its old job is
removed once it runs there. claudes hop does the same.`,
		ValidArgsFunction: app.completeSessions(runningSession, false),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.restart(cmd.Context(), args, &f)
		},
	}
	f.addCommon(cmd, app.completeSkip(runningSession))
	f.addWait(cmd, app.waitTimeout())
	f.addPing(cmd, app.pingPrompt(defaultPing), app.Config.Restart.Ping.On)
	f.addInteractive(cmd, "also stop interactive sessions and print their resume commands",
		"also stop interactive sessions and resume them in the background")
	app.addForce(cmd, forceUsage)
	cmd.Flags().BoolVarP(&f.outdated, "outdated", "u", false, "only sessions behind the installed Claude Code")
	f.addPinned(cmd, "without targets, restart pinned sessions too")
	cmd.Flags().BoolVar(&f.pinned, "all", false, "same as --pinned")
	app.addParallel(cmd, &f.parallel)
	cmd.Flags().StringVar(&f.to, "to", "", "move the named sessions to this account")
	cmd.RegisterFlagCompletionFunc("to", app.completeAccounts)
	return cmd
}

func (app *App) restart(ctx context.Context, targets []string, f *lifecycleFlags) error {
	text := f.text()
	if err := app.Agents.CheckPrompt(text); err != nil {
		return err
	}
	var dests []*account
	if f.to != "" {
		if len(targets) == 0 {
			return errors.New("--to moves only the sessions you name")
		}
		var err error
		if dests, err = app.destination(f.to); err != nil {
			return err
		}
	}
	sel, err := app.acquire(ctx, targets, f)
	if err != nil {
		return err
	}
	if len(sel.Chosen) == 0 {
		if f.outdated {
			app.say("No running session is on an older Claude Code than the one installed.")
		} else {
			app.say("No running sessions to restart.")
		}
		app.printLeftOut(sel, "restarted")
		return nil
	}
	if dests != nil {
		return app.move(ctx, sel, dests, f, text)
	}
	promptFor := func(s claude.Session) string {
		if app.host().Is(s) || (s.Interactive() && !f.interactiveBG) || !app.midTurn(s) {
			return ""
		}
		return text
	}
	rows := make([]render.PlanRow, 0, len(sel.Chosen))
	for _, s := range sel.Chosen {
		note := ""
		switch {
		case app.host().Is(s):
			note = "this session: restarted last, not pinged"
		case promptFor(s) != "":
			note = "will be pinged"
		case app.midTurn(s) && !s.Interactive():
			note = render.Dash(s.Activity()) + ": its turn ends, and --ping would carry it on"
		}
		note = render.JoinNotes(note, app.teamNote(s), app.accountNote(s))
		rows = append(rows, render.PlanRow{ID: s.ID(), Name: s.Label(), Label: render.Dash(s.Activity()), Cwd: s.Cwd, Note: note})
	}
	app.printPlan("Restarting", rows)
	if proceed, err := app.gate(f.planFlags, "Restart these sessions?"); !proceed {
		if err == nil {
			app.printLeftOut(sel, "restarted")
		}
		return err
	}

	others, host := app.host().Split(sel.Chosen)
	var failures []render.Failure
	var manual, respawned []claude.Session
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
		prompt := promptFor(s)
		how, err := app.restartOne(ctx, s, prompt, f.interactiveBG)
		inLane(ctx, func() {
			switch {
			case err != nil:
				reason := err.Error()
				if how == restartRespawned {
					reason += ". If it is down, claudes resume " + shell.Arg(s.ID()) + " brings it back"
				}
				failures = append(failures, render.Failure{Label: s.Label(), Reason: reason, Of: s})
				app.progressFailed(s)
			case how == restartByHand:
				manual = append(manual, s)
				app.progress("stopped", s, "")
			case prompt != "":
				app.progress("restarted", s, " and pinged")
			default:
				if how == restartRespawned {
					respawned = append(respawned, s)
				}
				app.progress("restarted", s, "")
			}
		})
	})
	notReached(app, rest)
	hand := context.WithoutCancel(ctx)
	failures = append(failures, app.checkBack(hand, respawned)...)
	printManual(app, "Resume each interactive session in its own terminal, or run claudes resume:", manual)
	app.printLeftOut(sel, "restarted")
	result := app.reportFailures(failures)
	if host != nil && ctx.Err() == nil {
		if err := app.restartHost(ctx, *host); err != nil {
			app.warn("claudes: this session (%s): %v", host.Label(), err)
			return errSomeFailed
		}
	}
	return result
}

// restartHow is how restartOne brought a session back.
type restartHow int

const (
	restartRespawned restartHow = iota
	restartRelaunched
	restartByHand
)

// restartOne restarts one session that is not the host. An interactive one is
// resumed in the background with interactiveBG, and otherwise parked and
// stopped for the user to resume.
func (app *App) restartOne(ctx context.Context, s claude.Session, prompt string, interactiveBG bool) (restartHow, error) {
	switch {
	case s.Interactive() && !interactiveBG:
		return restartByHand, app.parkAndStop(ctx, s)
	case s.Interactive() || prompt != "":
		return restartRelaunched, app.relaunch(ctx, s, prompt)
	case s.JobID == "":
		return restartRespawned, errors.New("claude agents gave no job id for this session")
	default:
		return restartRespawned, app.Agents.Respawn(ctx, s.ConfigDir, s.JobID)
	}
}

// restartHost restarts the session running claudes, which ends this command.
func (app *App) restartHost(ctx context.Context, host claude.Session) error {
	if host.Interactive() {
		return app.stopHost(ctx, host, "Stopping", false)
	}
	if host.JobID == "" {
		return errors.New("claude agents gave no job id for this session")
	}
	app.say("")
	app.say("Restarting this session (%s) last. Output ends here.", host.Label())
	app.lastWords(host, "restarting")
	return app.Agents.Respawn(ctx, host.ConfigDir, host.JobID)
}
