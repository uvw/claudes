package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/history"
	"github.com/uvw/claudes/internal/paths"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/transcripts"
	"github.com/uvw/claudes/internal/version"
)

// handoffPrompt asks a session for handoff.md. It stays on one line, without
// the characters cmd.exe reads as syntax, so npm's claude.cmd shim on Windows
// passes it intact.
const handoffPrompt = "Write a handoff note for whoever picks up this session on another machine. " +
	"Reply with the note alone, in Markdown, under these five level-two headings, in this order: " +
	"Goal, Where it stands, Next steps, Open questions, and Files in play. " +
	"Under Files in play, list each file with its path relative to the repository's top directory and why it matters. " +
	"Leave out secrets, such as keys and passwords."

func (app *App) sessionExportCommand() *cobra.Command {
	var out string
	var handoff bool
	cmd := &cobra.Command{
		Use:   "export TARGET",
		Short: "Write a past session to an archive, to import on another machine",
		Long: `Write a past session to a zip archive that claudes session import unpacks on
another machine, including one on another OS. The archive holds the transcript,
subagent transcripts, tool results, and file history, so /rewind still works,
plus manifest.json, which records the session's directory, git repository,
home directory, and OS.

The archive is a plain zip and holds everything the session saw, secrets
included. Claudes writes it, says where it is and what it holds, and stops
there: how it travels is up to you. Uncommitted and unpushed changes, and the
project's memory, stay behind.

--output (-o) names the archive, which must end in .zip. It defaults to
NAME.claudes.zip in the current directory, after the session's name or short id.
An existing file is refused unless you pass --force.

--handoff also asks the session for handoff.md, a note on its goal, where it
stands, next steps, open questions, and the files in play. Claudes runs
claude -p in a fork of the session that is never saved, so the session's own
transcript stays as it was. It costs one model call. Only import --resume gives
the session the note.

A running session is refused, since what it says after the export would not
travel. The session running Claudes is the exception: the archive holds it up
to now.`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: app.completePast(true),
		RunE: func(cmd *cobra.Command, args []string) error {
			return app.exportSession(cmd.Context(), args[0], out, handoff)
		},
	}
	cmd.Flags().StringVarP(&out, "output", "o", "", "the archive to write, ending in .zip (default NAME.claudes.zip)")
	cmd.Flags().BoolVar(&handoff, "handoff", false, "add handoff.md, which the session writes in an unsaved fork")
	app.addForce(cmd, "replace an existing archive, or export although Claudes cannot tell whether the session runs")
	return cmd
}

func (app *App) exportSession(ctx context.Context, token, out string, handoff bool) error {
	if out != "" && !strings.EqualFold(filepath.Ext(out), ".zip") {
		return fmt.Errorf("the archive's name must end in .zip, not %s", out)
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
		return refusal(fmt.Errorf("%s is running, and what it says after the export would not travel. Stop it first", p.Label()))
	case !app.runningKnown && !host && !app.force:
		return refusal(fmt.Errorf("cannot tell whether %s is running, and what a running session says after the export would not travel. Try again, or pass --force", p.Label()))
	}
	if out == "" {
		out = archiveName(p)
	}
	dest, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(dest); err == nil && !app.force {
		return refusal(fmt.Errorf("%s exists. Pass --force to replace it, or name another file with -o", dest))
	}
	m := app.manifest(ctx, p)
	var note []byte
	if handoff {
		if note, err = app.askHandoff(ctx, p); err != nil {
			return fmt.Errorf("cannot get a handoff note from %s, so nothing was written: %w", p.Label(), err)
		}
	}
	if err := app.Transcripts.Export(dest, p.Session, m, note, app.force); errors.Is(err, fs.ErrExist) {
		return refusal(fmt.Errorf("%s exists. Pass --force to replace it, or name another file with -o", dest))
	} else if err != nil {
		return err
	}
	app.say("exported %s (%s) to %s", shell.Printable(p.Label()), p.ShortID, dest)
	app.warn("claudes: the archive holds everything the session saw, secrets included. Share it only as you would share those secrets.")
	app.say("\nOn the other machine, import it with:\n  claudes session import %s", shell.Arg(filepath.Base(dest)))
	if host {
		app.say("\nThis is the session running Claudes. What it says from here on is not in the archive.")
	}
	return nil
}

// archiveName is NAME.claudes.zip, after the session's name, or its short id
// when it has none, with what a file name cannot hold on any OS replaced.
func archiveName(p history.Session) string {
	name := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' || r == '.' {
			return r
		}
		return '-'
	}, p.Name)
	name = strings.Trim(name, "-.")
	return cmp.Or(name, p.ShortID) + ".claudes.zip"
}

// manifest is what session export records about p and this machine. Git and
// agent view add what they can tell; a failure leaves their fields out.
func (app *App) manifest(ctx context.Context, p history.Session) transcripts.Manifest {
	m := transcripts.Manifest{
		SessionID: p.SessionID, Name: p.Name, Cwd: p.Cwd, OS: runtime.GOOS,
		ClaudeVersion: p.Version, ClaudesVersion: version.Build(), ExportedAt: app.Now().UTC(),
	}
	m.Home, _ = app.Home()
	if paths.IsDir(p.Cwd) {
		repo := app.gitAt(ctx, p.Cwd)
		m.RepoDir, m.Remote, m.Branch, m.GitStatus = repo.top, repo.remote, repo.branch, repo.status
	}
	listed, err := app.listIn(ctx, app.Accounts, true)
	if err != nil {
		return m
	}
	i := slices.IndexFunc(listed, func(s claude.Session) bool { return s.SessionID == p.SessionID && s.JobID != "" })
	if i < 0 {
		return m
	}
	m.BackgroundJob = true
	if pins, err := app.accountOf(listed[i]).Jobs.PinSet(); err == nil {
		m.Pinned = pins[listed[i].JobID]
	}
	return m
}

// askHandoff has p write handoff.md in a fork that is never saved, under the
// account whose projects directory holds its transcript.
func (app *App) askHandoff(ctx context.Context, p history.Session) ([]byte, error) {
	if !paths.IsDir(p.Cwd) {
		return nil, fmt.Errorf("it ran in %s, which is gone, and claude resumes a session only from its own directory", p.Cwd)
	}
	config := app.resumeAccount().ConfigDir
	for _, a := range app.Accounts {
		if paths.Within(p.Path, filepath.Join(a.Dir, "projects")) {
			config = a.ConfigDir
			break
		}
	}
	app.say("asking %s for a handoff note, which takes one model call", shell.Printable(p.Label()))
	note, err := app.Agents.Fork(ctx, config, p.SessionID, p.Cwd, handoffPrompt)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(note) == "" {
		return nil, errors.New("claude replied with nothing")
	}
	return []byte(note + "\n"), nil
}
