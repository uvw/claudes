package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/history"
	"github.com/uvw/claudes/internal/park"
	"github.com/uvw/claudes/internal/paths"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/selection"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/transcripts"
	"github.com/uvw/claudes/internal/trash"
)

func (app *App) sessionMvCommand() *cobra.Command {
	var resume, rm, purge bool
	cmd := &cobra.Command{
		Use:     "mv TARGET DIR",
		Aliases: []string{"move"},
		Short:   "Copy a session to another directory, so it resumes from there",
		Long: `Copy a session's transcript into DIR's project directory, so claude --resume
finds it when started there. The original stays, so the session still resumes
from its old directory too; claudes prints the command that removes it. The old
directory's project memory and the directory recorded inside the transcript are
left alone. --rm moves the original to the system trash once the copy matches it
byte for byte, and --rm --purge deletes it for good.

A running session is refused, since what it says after the copy stays in the old
transcript. The session running claudes is the exception: copy it, then exit it
and resume it from DIR. --resume resumes the copy in this terminal.

A stopped background session's job would wake in the old directory, so mv
removes the job with claude rm and keeps the options Claude Code saved for it.
claudes session resume --bg then starts a new job in DIR with those options.`,
		Args: cobra.ExactArgs(2),
		ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
			if len(args) == 1 {
				return nil, cobra.ShellCompDirectiveFilterDirs
			}
			return app.completePast(true)(cmd, args, toComplete)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if purge && !rm {
				return errors.New("--purge goes with --rm")
			}
			return app.moveSession(cmd.Context(), args[0], args[1], resume, rm, purge)
		},
	}
	cmd.Flags().BoolVarP(&resume, "resume", "r", false, "resume the session from DIR once it is copied")
	cmd.Flags().BoolVar(&rm, "rm", false, "move the original to the trash once the copy matches it")
	cmd.Flags().BoolVar(&purge, "purge", false, "with --rm, delete the original for good instead")
	app.addForce(cmd, "copy although claudes cannot tell whether the session runs, or Claude Code may name project directories differently now")
	return cmd
}

func (app *App) moveSession(ctx context.Context, token, to string, resume, rm, purge bool) error {
	dir, err := paths.Real(to)
	if errors.Is(err, paths.ErrNoDir) {
		return fmt.Errorf("%w. Create or clone it first", err)
	}
	if err != nil {
		return err
	}
	list, err := app.pastSessions(ctx)
	if err != nil {
		return err
	}
	p, err := history.Pick(token, list)
	if err != nil {
		return err
	}
	host := app.host().IsID(p.SessionID)
	switch {
	case p.Running && !host:
		return refusal(fmt.Errorf("%s is running, and what it says after the copy would stay behind. Stop it first", p.Label()))
	case !app.runningKnown && !host && !app.force:
		return refusal(fmt.Errorf("cannot tell whether %s is running, and what a running session says after the copy stays behind. Try again, or pass --force", p.Label()))
	case host && resume:
		return fmt.Errorf("%s is the session running claudes, so it cannot resume here. Drop --resume, then exit it and run the printed command", p.Label())
	case host && rm:
		return fmt.Errorf("%s is the session running claudes, which writes to its transcript until it exits. Drop --rm, then exit it and run the printed remove command", p.Label())
	}
	sessions := make([]transcripts.Session, len(list))
	for i, s := range list {
		sessions[i] = s.Session
	}
	if !transcripts.FolderNamesMatch(sessions) {
		if err := app.refuse(app.Transcripts.Dir, []string{"recent sessions live in directories claudes would not name that way"}); err != nil {
			return err
		}
	}
	if paths.Same(p.Cwd, dir) {
		return fmt.Errorf("%s already lives under %s", p.Label(), dir)
	}
	job := movingJob{options: p.JobOptions()}
	if !host && app.runningKnown {
		if job, err = app.jobToMove(ctx, p, dir); err != nil {
			return err
		}
	}
	dest, err := app.Transcripts.Copy(p.Session, dir, job.options)
	if err != nil {
		return err
	}
	app.say("copied %s (%s)\n  from %s\n  to   %s", shell.Printable(p.Label()), p.ShortID, filepath.Dir(p.Path), dest)
	switch {
	case job.remove:
		if err := app.removeJob(context.WithoutCancel(ctx), job); err != nil {
			return fmt.Errorf("copied, but cannot remove its background job: %w. Remove it with claudes gc %s, so claudes session resume --bg starts a new job in %s", err, job.id, dir)
		}
		app.say("removed its stopped background job %s: claudes session resume --bg %s starts a new one in %s%s",
			job.id, p.ShortID, dir, job.withOptions())
	case job.keep != "":
		app.say("kept its background job %s, since %s. Until it is removed, claude --bg --resume wakes it in %s", job.id, job.keep, job.dir)
	}
	remove := shell.RemoveCommand(transcripts.Files(p.Session))
	if rm {
		rec := trash.Record{SessionID: p.SessionID, Name: p.Label(), Cwd: p.Cwd}
		err := app.Transcripts.RemoveOriginal(p.Session, dest, app.remover(purge, &rec))
		app.keepTrashed("session mv --rm", rec)
		if err != nil {
			return fmt.Errorf("copied, but %w. Remove it by hand with: %s", err, remove)
		}
		if purge {
			app.say("deleted the original from %s", filepath.Dir(p.Path))
		} else {
			app.say("moved the original from %s to the trash", filepath.Dir(p.Path))
		}
	} else {
		app.say("\nThe original stays, so it still resumes from %s. Remove it with:\n  %s", p.Cwd, remove)
	}
	if resume {
		p.Cwd = dir
		return app.resumePast(ctx, p, "", false)
	}
	app.say("\nResume it with:\n  %s", shell.ResumeCommand(p.SessionID, dir, true))
	if host {
		app.say("\nThis is the session running claudes. Exit it now: what it says from here on stays in the old transcript.")
	}
	return nil
}

// movingJob is what session mv does with a session's background job.
type movingJob struct {
	id, dir string
	// config is how claude reaches the job's account.
	config claude.ConfigDir
	// options are the job's saved options, which the move keeps for the job
	// claude --bg --resume starts once this one is gone.
	options []string
	remove  bool
	// keep says why a job that would wake in its old directory stays.
	keep string
}

// jobToMove looks up p's background job. A stopped one is removed, since
// claude --bg --resume wakes a job in its own directory, wherever it is run.
// A paused one stays, since claudes resume wakes it where it was paused.
func (app *App) jobToMove(ctx context.Context, p history.Session, dir string) (movingJob, error) {
	job := movingJob{options: p.JobOptions()}
	s, found, err := app.listedJob(ctx, app.Accounts, p.SessionID)
	if err != nil || !found {
		return job, err
	}
	jobs := app.accountOf(s).Jobs
	options, ok := jobs.Options(s.JobID, s.SessionID)
	if ok {
		job.options = options
	}
	job.id, job.dir, job.config = s.JobID, cmp.Or(jobs.Folder(s.JobID, s.SessionID), s.Cwd), s.ConfigDir
	if paths.Same(job.dir, dir) {
		return movingJob{options: job.options}, nil
	}
	parked, err := app.Park.Load()
	switch {
	case !ok:
		job.keep = "claudes cannot read the options Claude Code saved for it"
	case !selection.IsFinished(s):
		job.keep = fmt.Sprintf("it is not stopped (%s)", render.Dash(s.State))
	case err != nil:
		job.keep = fmt.Sprintf("claudes cannot tell whether it is paused: %v", err)
	case slices.ContainsFunc(parked, func(e park.Entry) bool { return e.SessionID == s.SessionID }):
		job.keep = "it is paused, and claudes resume wakes it there"
	default:
		job.remove = true
	}
	return job, nil
}

// removeJob removes job with claude rm, then lists its account again to check
// that it is gone.
func (app *App) removeJob(ctx context.Context, job movingJob) error {
	out, err := app.Agents.Remove(ctx, job.config, job.id)
	if err != nil {
		return err
	}
	after, err := app.Agents.Sessions(ctx, job.config, true)
	if reason := checkRemoved(job.id, job.config, out, after, err); reason != "" {
		return errors.New(reason)
	}
	return nil
}

// withOptions shows the options the new job gets, if any.
func (j movingJob) withOptions() string {
	if len(j.options) == 0 {
		return ""
	}
	return ", with " + shell.Printable(strings.Join(j.options, " "))
}
