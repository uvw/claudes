package cli

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/uvw/claudes/internal/transcripts"
)

// exportedFrom exports the session named name from h, which ran in a clone
// of git@github.com:you/api.git with uncommitted changes, and returns the
// archive and the session id.
func exportedFrom(t *testing.T, h *harness, handoff string) (string, string) {
	t.Helper()
	api := h.folder("api")
	h.repos = map[string]fakeRepo{api: {remote: "git@github.com:you/api.git", branch: "main", status: []string{" M a.go"}}}
	id := h.transcript(t, "api work", api, time.Hour)
	file := filepath.Join(t.TempDir(), "api.claudes.zip")
	args := []string{"session", "export", "api work", "-o", file}
	if handoff != "" {
		h.agents.forkReply = handoff
		args = append(args, "--handoff")
	}
	h.ok(t, args...)
	return file, id
}

func TestSessionImportRoundTripsAnExport(t *testing.T) {
	file, id := exportedFrom(t, newHarness(t), "")
	h := newHarness(t)
	to := h.folder("api here")

	h.ok(t, "session", "import", file, "--to", to)
	assertContains(t, h.out.String(), "imported api work ("+id[:8]+") to "+to)
	assertContains(t, h.out.String(), "claude --resume "+id)
	h.out.Reset()
	h.ok(t, "session", "where", "--one", "api work")
	if got := strings.TrimSpace(h.out.String()); got != to {
		t.Fatalf("where %q, want %q", got, to)
	}
	h.out.Reset()
	h.ok(t, "session", "ls")
	assertContains(t, h.out.String(), "api work")
	if len(h.agents.calls) != 0 {
		t.Fatalf("calls %q, though nothing was to be resumed", h.agents.calls)
	}

	h.exits(t, exitRefused, "session", "import", file, "--to", to)
	assertContains(t, h.err.String(), "already here")
}

func TestSessionImportFindsTheCloneByItsRemote(t *testing.T) {
	file, _ := exportedFrom(t, newHarness(t), "")
	h := newHarness(t)

	h.exits(t, exitRefused, "session", "import", file)
	assertContains(t, h.err.String(), "found no clone of git@github.com:you/api.git")

	clone := h.folder("my-api")
	h.repos = map[string]fakeRepo{clone: {remote: "https://github.com/You/api"}}
	h.transcript(t, "earlier", clone, 2*time.Hour)
	h.ok(t, "session", "import", file)
	assertContains(t, h.out.String(), "to "+clone)
}

// foreignArchive writes an archive of a session that ran in another user's
// home on another OS: Windows, or macOS when this is Windows. Its records name
// the repository, a file in it, a file under the old home, and one on a
// second drive or volume.
func foreignArchive(t *testing.T) (file, id string, paths map[string]string) {
	t.Helper()
	id = sessionID("foreign")
	otherOS, paths := "windows", map[string]string{
		"repo": `C:\Users\someone\src\api`, "file": `C:\Users\someone\src\api\cmd\main.go`,
		"home": `C:\Users\someone`, "notes": `C:\Users\someone\notes.md`, "data": `D:\data\big.csv`, "old": `D:\data`,
	}
	if runtime.GOOS == "windows" {
		otherOS, paths = "darwin", map[string]string{
			"repo": "/Users/someone/src/api", "file": "/Users/someone/src/api/cmd/main.go",
			"home": "/Users/someone", "notes": "/Users/someone/notes.md", "data": "/Volumes/data/big.csv", "old": "/Volumes/data",
		}
	}
	src := transcripts.Store{Dir: filepath.Join(t.TempDir(), "projects")}
	path := filepath.Join(src.Dir, transcripts.Folder(paths["repo"]), id+".jsonl")
	var lines []string
	for _, rec := range []any{
		map[string]any{"type": "user", "sessionId": id, "cwd": paths["repo"], "message": map[string]any{"content": "read " + paths["file"]}},
		map[string]any{"type": "custom-title", "customTitle": "foreign", "sessionId": id},
		map[string]any{"type": "assistant", "cwd": paths["repo"], "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_use", "name": "Read", "input": map[string]any{"file_path": paths["file"]}},
			map[string]any{"type": "tool_use", "name": "Read", "input": map[string]any{"file_path": paths["notes"]}},
			map[string]any{"type": "tool_use", "name": "Read", "input": map[string]any{"file_path": paths["data"]}},
		}}},
	} {
		data, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(data))
	}
	writeFile(t, path, strings.Join(lines, "\n")+"\n")
	list, err := src.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list %+v, err %v", list, err)
	}
	file = filepath.Join(t.TempDir(), "foreign.claudes.zip")
	m := transcripts.Manifest{SessionID: id, Name: "foreign", Cwd: paths["repo"], RepoDir: paths["repo"], Home: paths["home"], OS: otherOS}
	if err := src.Export(file, list[0], m, nil, false); err != nil {
		t.Fatal(err)
	}
	return file, id, paths
}

func TestSessionImportMapsPathsFromAnotherOSAndUser(t *testing.T) {
	file, id, old := foreignArchive(t)
	h := newHarness(t)
	to, data := h.folder("api"), h.folder("data")
	home := filepath.Join(h.root, "home")

	h.ok(t, "session", "import", file, "--to", to, "--map", old["old"]+"="+data)
	text, err := os.ReadFile(filepath.Join(h.app.Transcripts.Dir, transcripts.Folder(to), id+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"cwd":` + jsonQuote(to),
		`"file_path":` + jsonQuote(filepath.Join(to, "cmd", "main.go")),
		`"file_path":` + jsonQuote(filepath.Join(home, "notes.md")),
		`"file_path":` + jsonQuote(filepath.Join(data, "big.csv")),
		`"content":` + jsonQuote("read "+old["file"]),
	} {
		assertContains(t, string(text), want)
	}
	for _, want := range []string{"repository", "home", "--map", old["repo"]} {
		assertContains(t, h.out.String(), want)
	}
}

func TestSessionImportDryRunWritesNothing(t *testing.T) {
	file, _, _ := foreignArchive(t)
	h := newHarness(t)
	to := h.folder("api")

	h.ok(t, "session", "import", "--dry-run", file, "--to", to)
	assertContains(t, h.out.String(), "Dry run: nothing was changed.")
	var counts []string
	for line := range strings.Lines(h.out.String()) {
		if f := strings.Fields(line); len(f) > 0 && (f[0] == "repository" || f[0] == "home") {
			counts = append(counts, f[0]+" "+f[len(f)-1])
		}
	}
	if want := []string{"repository 3", "home 1"}; !slices.Equal(counts, want) {
		t.Fatalf("counts %q, want %q:\n%s", counts, want, h.out)
	}
	for _, dir := range []string{h.app.Transcripts.Dir, filepath.Join(h.root, "file-history"), filepath.Join(h.root, "state")} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("%s exists: %v", dir, err)
		}
	}
}

func TestSessionImportRefusesAnUnsafeOrUnknownArchive(t *testing.T) {
	h := newHarness(t)
	to := h.folder("api")
	manifest := `{"format":1,"sessionId":"` + sessionID("x") + `","cwd":"/src/api","os":"linux"}`
	write := func(name string, entries map[string]string, link string) string {
		path := filepath.Join(h.root, name)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		zw := zip.NewWriter(f)
		for n, body := range entries {
			w, _ := zw.Create(n)
			w.Write([]byte(body))
		}
		if link != "" {
			hdr := &zip.FileHeader{Name: link}
			hdr.SetMode(os.ModeSymlink | 0o777)
			w, _ := zw.CreateHeader(hdr)
			w.Write([]byte("/etc"))
		}
		zw.Close()
		f.Close()
		return path
	}
	for name, file := range map[string]string{
		"zip-slip": write("slip.zip", map[string]string{"manifest.json": manifest, "transcript.jsonl": "{}\n", "sidecar/../../../evil": "x"}, ""),
		"link":     write("link.zip", map[string]string{"manifest.json": manifest, "transcript.jsonl": "{}\n"}, "sidecar/tool-results"),
		"format":   write("new.zip", map[string]string{"manifest.json": strings.Replace(manifest, `"format":1`, `"format":9`, 1), "transcript.jsonl": "{}\n"}, ""),
	} {
		h.err.Reset()
		h.exits(t, exitRefused, "session", "import", file, "--to", to)
		if name == "format" {
			assertContains(t, h.err.String(), "Upgrade claudes")
		}
	}
	if _, err := os.Stat(h.app.Transcripts.Dir); !os.IsNotExist(err) {
		t.Fatalf("wrote %s: %v", h.app.Transcripts.Dir, err)
	}
	foreign, _, _ := foreignArchive(t)
	h.fails(t, "session", "import", foreign, "--to", to, "--map", "nope")
	assertContains(t, h.err.String(), "--map takes OLD=NEW")
}

func TestSessionImportResumeSendsWhatChangedAndTheHandoff(t *testing.T) {
	file, id := exportedFrom(t, newHarness(t), "## Goal\n\nShip the API.")
	h := newHarness(t)
	to := h.folder("api")
	h.repos = map[string]fakeRepo{to: {remote: "git@github.com:you/api.git", branch: "next"}}

	h.ok(t, "session", "import", "-r", file, "--to", to)
	if len(h.execs) != 1 || len(h.execs[0]) != 4 || !slices.Equal(h.execs[0][:3], []string{"claude", "--resume", id}) {
		t.Fatalf("execs %q", h.execs)
	}
	prompt := h.execs[0][3]
	for _, want := range []string{
		"moved this session here from another machine",
		"is now " + to,
		"The git remote was git@github.com:you/api.git and is now git@github.com:you/api.git.",
		"The git branch was main and is now next.",
		"Uncommitted changes did not travel",
		" M a.go",
		"(clean)",
		"## Goal\n\nShip the API.",
	} {
		assertContains(t, prompt, want)
	}
	if !slices.Equal(h.chdirs, []string{to}) {
		t.Fatalf("chdirs %q", h.chdirs)
	}
}

func TestSessionImportResumeBgResumesInTheBackground(t *testing.T) {
	file, id := exportedFrom(t, newHarness(t), "")
	h := newHarness(t)
	to := h.folder("api")

	h.fails(t, "session", "import", "--bg", file, "--to", to)
	assertContains(t, h.err.String(), "--bg goes with --resume")
	h.ok(t, "session", "import", "-r", "-b", file, "--to", to)
	if len(h.agents.calls) == 0 {
		t.Fatal("no resume")
	}
	call := h.agents.calls[len(h.agents.calls)-1]
	if !strings.HasPrefix(call, "resume "+id+" in api prompt=claudes moved this session") {
		t.Fatalf("calls %q", h.agents.calls)
	}
	if len(h.execs) != 0 {
		t.Fatalf("execs %q", h.execs)
	}
}

func TestArrivalPromptSaysWhatDidNotTravel(t *testing.T) {
	m := transcripts.Manifest{Cwd: "/old/api", OS: runtime.GOOS, Remote: "r", Branch: "b", BackgroundJob: true, Pinned: true, GitStatus: []string{"?? x"}}
	mapper, err := transcripts.NewMapper(runtime.GOOS, runtime.GOOS, nil)
	if err != nil {
		t.Fatal(err)
	}
	same := arrivalPrompt(m, mapper, "/new/api", gitRepo{remote: "r", branch: "b", status: []string{"?? x"}}, nil)
	for _, want := range []string{"Both machines run", "background job there", "pinned in agent view there"} {
		assertContains(t, same, want)
	}
	if strings.Contains(same, "Uncommitted") || strings.Contains(same, "handoff") {
		t.Fatalf("same status, no note:\n%s", same)
	}
	m.GitStatus = make([]string, maxStatus+5)
	assertContains(t, arrivalPrompt(m, mapper, "/new/api", gitRepo{}, nil), "and 5 more")
}

func TestSessionImportGoesToTheAccountNamed(t *testing.T) {
	file, id := exportedFrom(t, newHarness(t), "")
	h := newHarness(t)
	work, _ := h.account("work")
	to := h.folder("api")

	h.ok(t, "session", "import", "-A", "work", file, "--to", to)
	if _, err := os.Stat(filepath.Join(work.Dir, "projects", transcripts.Folder(to), id+".jsonl")); err != nil {
		t.Fatal(err)
	}
	assertContains(t, h.out.String(), "CLAUDE_CONFIG_DIR")
}

// refuseLineBreaks refuses a prompt as npm's claude.cmd shim on Windows does.
func refuseLineBreaks(prompt string) error {
	if strings.ContainsAny(prompt, "\r\n") {
		return errors.New("claude.cmd is a batch script, which cannot pass a line break safely")
	}
	return nil
}

func TestSessionImportResumeReadsANoteWhenClaudeCannotTakeThePrompt(t *testing.T) {
	file, id := exportedFrom(t, newHarness(t), "## Goal\n\nShip the API.")
	h := newHarness(t)
	h.agents.checkPrompt = refuseLineBreaks
	to := h.folder("api")

	h.ok(t, "session", "import", "-r", file, "--to", to)
	note := filepath.Join(h.root, "state", "arrivals", id+".md")
	if len(h.execs) != 1 || len(h.execs[0]) != 4 {
		t.Fatalf("execs %q", h.execs)
	}
	prompt := h.execs[0][3]
	if refuseLineBreaks(prompt) != nil || !strings.Contains(prompt, "read "+note) {
		t.Fatalf("prompt %q", prompt)
	}
	data, err := os.ReadFile(note)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(data), "moved this session here from another machine")
	assertContains(t, string(data), "## Goal\n\nShip the API.")
}

func TestSessionImportResumeImportsNothingWhenNoPromptWouldReachClaude(t *testing.T) {
	file, _ := exportedFrom(t, newHarness(t), "")
	h := newHarness(t)
	h.agents.checkPrompt = func(string) error { return errors.New("no prompt passes") }
	to := h.folder("api")

	h.fails(t, "session", "import", "-r", file, "--to", to)
	assertContains(t, h.err.String(), "nothing was imported")
	for _, gone := range []string{h.app.Transcripts.Dir, filepath.Join(h.root, "state", "arrivals")} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("%s exists: %v", gone, err)
		}
	}
	if len(h.execs) != 0 {
		t.Fatalf("execs %q", h.execs)
	}
}
