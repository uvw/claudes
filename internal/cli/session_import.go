package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/files"
	"github.com/uvw/claudes/internal/history"
	"github.com/uvw/claudes/internal/paths"
	"github.com/uvw/claudes/internal/render"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/transcripts"
)

type importFlags struct {
	to                 string
	maps               []string
	resume, bg, dryRun bool
}

func (app *App) sessionImportCommand() *cobra.Command {
	var f importFlags
	cmd := &cobra.Command{
		Use:   "import FILE",
		Short: "Unpack an exported session, with its paths mapped to this machine",
		Long: `Unpack an archive that claudes session export wrote, so claude --resume finds
the session here. It lands in --to DIR, or else in the clone of the session's
git repository that Claudes finds in this directory or in one a past session
ran in. Without either, it is refused.

Paths in the session's records are mapped to this machine. The rule with the
longest matching old path wins, and a tie goes to the first of these:

  1. The repository's top directory, or the session's directory outside a
     repository, to DIR.
  2. The old home directory to this one, so a different user name works.
  3. Each --map OLD=NEW, such as --map 'C:\=/mnt/c' for a WSL path.

Separators and drive letters are converted, matching ignores case for a
session from Windows or macOS, and macOS's /private/var is /var. Claudes maps
each record's directory, the paths in tool calls' input, such as file_path, and
the files file history tracks. Message text and tool output keep the old paths,
and a path no rule matches stays as it was. --dry-run prints the rules and how
many paths each would map, and writes nothing.

A session id this machine already has is refused, and so is an archive of a
format this Claudes does not know, or with an entry that could land outside
the session's directories. Logins, background jobs, and pins do not travel.

--resume (-r) resumes the session in this terminal, or with --bg (-b) in the
background. Its first prompt says what changed: the paths, the OS, the git
remote and branch, and what did not travel, followed by the archive's
handoff.md. Without --resume, nothing is sent.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if f.bg && !f.resume {
				return errors.New("--bg goes with --resume")
			}
			return app.importSession(cmd.Context(), args[0], f)
		},
	}
	cmd.Flags().StringVar(&f.to, "to", "", "the directory to unpack the session's repository, or its directory, into")
	cmd.Flags().StringArrayVar(&f.maps, "map", nil, "map the paths under OLD, as the old machine wrote them, to NEW here (repeatable)")
	cmd.Flags().BoolVarP(&f.resume, "resume", "r", false, "resume the session once it is unpacked, with what changed as its first prompt")
	cmd.Flags().BoolVarP(&f.bg, "bg", "b", false, "with --resume, resume in the background, as claude --bg does")
	cmd.Flags().BoolVarP(&f.dryRun, "dry-run", "n", false, "show how paths would be mapped and change nothing")
	app.addForce(cmd, "unpack although Claude Code may name project directories differently now")
	return cmd
}

func (app *App) importSession(ctx context.Context, file string, f importFlags) error {
	a, err := transcripts.OpenArchive(file)
	if errors.Is(err, transcripts.ErrArchive) {
		return refusal(err)
	}
	if err != nil {
		return err
	}
	defer a.Close()
	m := a.Manifest
	every := app.Transcripts
	every.Projects, every.Homes = app.otherDirs(app.Accounts, app.Accounts)
	if err := every.CheckNew(m.SessionID); err != nil {
		return refusal(fmt.Errorf("%w. Import it only once, or remove that one first", err))
	}
	if list, err := app.Transcripts.List(); err == nil && !transcripts.FolderNamesMatch(list) {
		if err := app.refuse(app.Transcripts.Dir, []string{"recent sessions live in directories Claudes would not name that way"}); err != nil {
			return err
		}
	}
	root, err := app.importRoot(ctx, m, f.to)
	if err != nil {
		return err
	}
	mapper, err := app.importMapper(m, root, f.maps)
	if err != nil {
		return err
	}
	cwd, ok := mapper.Path(m.Cwd)
	if !ok {
		return fmt.Errorf("no rule maps %s, the directory the session ran in", m.Cwd)
	}
	label := cmp.Or(shell.Printable(m.Name), claude.ShortID(m.SessionID))
	if f.dryRun {
		if err := a.Count(mapper); err != nil {
			return err
		}
		app.say("%s (%s) would go to %s, with these paths mapped:\n", label, claude.ShortID(m.SessionID), cwd)
		if err := app.mappingTable(mapper); err != nil {
			return err
		}
		app.dryRunDone()
		return nil
	}
	var prompt, note string
	if f.resume {
		if !paths.IsDir(cwd) {
			return fmt.Errorf("%s does not exist here, and claude resumes a session only from its own directory. Create it, or import without --resume", cwd)
		}
		if prompt, note, err = app.firstPrompt(ctx, a, mapper, cwd); err != nil {
			return err
		}
	}
	if _, err := app.Transcripts.Import(a, cwd, mapper); err != nil {
		if note != "" {
			os.Remove(note)
		}
		return err
	}
	app.say("imported %s (%s) to %s, with these paths mapped:\n", label, claude.ShortID(m.SessionID), cwd)
	if err := app.mappingTable(mapper); err != nil {
		return err
	}
	if !f.resume {
		if !paths.IsDir(cwd) {
			app.warn("claudes: %s does not exist here. Create it before you resume the session, since claude resumes it only from there.", cwd)
		}
		app.say("\nResume it with:\n  %s", app.resumeAccount().ConfigDir.ResumeCommand(m.SessionID, cwd, true))
		return nil
	}
	if note != "" {
		app.say("\nWhat changed is in %s, since claude cannot take it as a prompt here.", note)
	}
	p := history.Session{ShortID: claude.ShortID(m.SessionID), Session: transcripts.Session{SessionID: m.SessionID, Name: m.Name, Cwd: cwd}}
	return app.resumePast(ctx, p, prompt, f.bg)
}

// firstPrompt is what import --resume sends, checked before anything is
// imported. It is arrivalPrompt, unless claude cannot take that as an
// argument, as npm's claude.cmd shim on Windows cannot take a line break.
// Then it writes arrivalPrompt to note, in claudes' state directory, and
// returns a one-line prompt to read it.
func (app *App) firstPrompt(ctx context.Context, a *transcripts.Archive, mapper *transcripts.Mapper, cwd string) (prompt, note string, err error) {
	prompt = arrivalPrompt(a.Manifest, mapper, cwd, app.gitAt(ctx, cwd), a.Handoff)
	if app.Agents.CheckPrompt(prompt) == nil {
		return prompt, "", nil
	}
	note = filepath.Join(filepath.Dir(app.Park.Path), "arrivals", a.Manifest.SessionID+".md")
	short := "Claudes moved this session here from another machine. Before anything else, read " + note +
		", which says what changed and holds the handoff note when there is one."
	if err := app.Agents.CheckPrompt(short); err != nil {
		return "", "", fmt.Errorf("cannot resume it with what changed as its first prompt, so nothing was imported: %w. Import it without --resume", err)
	}
	if err := files.WriteFileAll(note, []byte(prompt+"\n"), 0o600); err != nil {
		return "", "", fmt.Errorf("cannot write what changed to %s, so nothing was imported: %w", note, err)
	}
	return short, note, nil
}

// importRoot is where the repository's top directory, or the session's
// directory outside a repository, goes: --to, or a clone of its remote.
func (app *App) importRoot(ctx context.Context, m transcripts.Manifest, to string) (string, error) {
	if to != "" {
		dir, err := paths.Real(to)
		if errors.Is(err, paths.ErrNoDir) {
			return "", fmt.Errorf("%w. Create or clone it first", err)
		}
		return dir, err
	}
	if m.Remote == "" {
		return "", refusal(fmt.Errorf("the session ran in %s, in no git repository with a remote, so Claudes cannot find where it goes. Pass --to DIR", m.Cwd))
	}
	return app.checkoutOf(ctx, m.Remote)
}

// importMapper maps the repository to root, the old home to this one, and
// each --map.
func (app *App) importMapper(m transcripts.Manifest, root string, maps []string) (*transcripts.Mapper, error) {
	rules := []transcripts.PathRule{{Name: "repository", Old: cmp.Or(m.RepoDir, m.Cwd), New: root}}
	if home, err := app.Home(); err == nil && home != "" && m.Home != "" {
		rules = append(rules, transcripts.PathRule{Name: "home", Old: m.Home, New: home})
	}
	for _, s := range maps {
		old, new, ok := strings.Cut(s, "=")
		if !ok || old == "" || new == "" {
			return nil, fmt.Errorf("--map takes OLD=NEW, not %s", s)
		}
		rules = append(rules, transcripts.PathRule{Name: "--map", Old: old, New: new})
	}
	return transcripts.NewMapper(m.OS, runtime.GOOS, rules)
}

func (app *App) mappingTable(m *transcripts.Mapper) error {
	table := [][]string{{"RULE", "FROM", "TO", "PATHS"}}
	for i, r := range m.Rules {
		table = append(table, []string{r.Name, shell.Printable(r.Old), render.DirCell(r.New), strconv.Itoa(m.Counts[i])})
	}
	return app.writeTable(app.Out, table, tableFit{margin: 2})
}

// osNames are what the facts call each OS.
var osNames = map[string]string{"darwin": "macOS", "windows": "Windows", "linux": "Linux"}

// maxStatus bounds the git status lines the facts quote from each machine.
const maxStatus = 20

// arrivalPrompt is the first prompt of an imported session that import
// --resume resumes: what changed with the move, then handoff.md when the
// archive has one.
func arrivalPrompt(m transcripts.Manifest, mapper *transcripts.Mapper, cwd string, here gitRepo, handoff []byte) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	osName := func(goos string) string { return cmp.Or(osNames[goos], goos) }
	line("Claudes moved this session here from another machine. What changed:")
	line("")
	line("- The directory was %s and is now %s.", m.Cwd, cwd)
	if m.OS == runtime.GOOS {
		line("- Both machines run %s.", osName(m.OS))
	} else {
		line("- The OS was %s and is now %s.", osName(m.OS), osName(runtime.GOOS))
	}
	var rules []string
	for _, r := range mapper.Rules {
		rules = append(rules, r.Old+" is now "+r.New)
	}
	line("- Claudes rewrote the paths in tool calls and each record's directory: %s. Message text and tool output still show the old paths.", strings.Join(rules, "; "))
	if m.Remote != "" || here.remote != "" {
		line("- The git remote was %s and is now %s.", cmp.Or(m.Remote, "none"), cmp.Or(here.remote, "none"))
	}
	if m.Branch != "" || here.branch != "" {
		line("- The git branch was %s and is now %s.", cmp.Or(m.Branch, "none"), cmp.Or(here.branch, "none"))
	}
	if !slices.Equal(m.GitStatus, here.status) {
		line("- Uncommitted changes did not travel. git status --porcelain there:")
		quote(&b, m.GitStatus)
		line("  and here:")
		quote(&b, here.status)
	}
	if m.BackgroundJob {
		line("- It ran as a background job there. The job did not travel.")
	}
	if m.Pinned {
		line("- It was pinned in agent view there. Pins did not travel.")
	}
	if note := strings.TrimSpace(string(handoff)); note != "" {
		line("")
		line("The handoff note the session wrote before it moved:")
		line("")
		line("%s", note)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func quote(b *strings.Builder, lines []string) {
	if len(lines) == 0 {
		b.WriteString("    (clean)\n")
		return
	}
	for i, l := range lines {
		if i == maxStatus {
			fmt.Fprintf(b, "    and %d more\n", len(lines)-maxStatus)
			return
		}
		fmt.Fprintf(b, "    %s\n", l)
	}
}
