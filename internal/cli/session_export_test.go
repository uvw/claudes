package cli

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/transcripts"
)

// readArchive is each entry of the zip at path, by name.
func readArchive(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(data)
	}
	return out
}

func TestSessionExportWritesTheSessionAndWhereItRan(t *testing.T) {
	h := newHarness(t)
	api := h.folder("api")
	h.repos = map[string]fakeRepo{api: {remote: "git@github.com:you/api.git", branch: "main", status: []string{" M a.go"}}}
	id := h.transcript(t, "api work", api, time.Hour)
	writeFile(t, filepath.Join(h.app.Transcripts.Dir, transcripts.Folder(api), id, "subagents", "a.jsonl"), "{}\n")
	writeFile(t, filepath.Join(h.root, "file-history", id, "abc@v1"), "old\n")
	file := filepath.Join(h.root, "out.claudes.zip")

	h.ok(t, "session", "export", "api work", "-o", file)
	assertContains(t, h.out.String(), "exported api work ("+id[:8]+") to "+file)
	assertContains(t, h.err.String(), "secrets included")
	entries := readArchive(t, file)
	for _, name := range []string{"manifest.json", "transcript.jsonl", "sidecar/subagents/a.jsonl", "file-history/abc@v1"} {
		if _, ok := entries[name]; !ok {
			t.Errorf("no %s in %v", name, entries)
		}
	}
	if _, ok := entries["handoff.md"]; ok {
		t.Error("a handoff note without --handoff")
	}
	var m transcripts.Manifest
	if err := json.Unmarshal([]byte(entries["manifest.json"]), &m); err != nil {
		t.Fatal(err)
	}
	if m.Format != transcripts.FormatVersion || m.SessionID != id || m.Cwd != api || m.RepoDir != api ||
		m.Remote != "git@github.com:you/api.git" || m.Branch != "main" || m.Home != filepath.Join(h.root, "home") || len(m.GitStatus) != 1 {
		t.Fatalf("manifest %+v", m)
	}
	if len(h.agents.calls) != 0 {
		t.Fatalf("calls %q", h.agents.calls)
	}
}

func TestSessionExportRecordsTheJobAndPinThatStayBehind(t *testing.T) {
	h := newHarness(t)
	s := h.stoppedJob(t, "plan")
	h.pin(t, s)
	file := filepath.Join(h.root, "plan.claudes.zip")

	h.ok(t, "session", "export", "plan", "-o", file)
	var m transcripts.Manifest
	if err := json.Unmarshal([]byte(readArchive(t, file)["manifest.json"]), &m); err != nil {
		t.Fatal(err)
	}
	if !m.BackgroundJob || !m.Pinned {
		t.Fatalf("manifest %+v", m)
	}
}

func TestSessionExportRefusesARunningSessionAndAnExistingFile(t *testing.T) {
	h := newHarness(t)
	running := h.bg("running", "busy")
	h.transcriptAs(t, running.SessionID, "running", running.Cwd, time.Minute)
	h.agents.snapshots = [][]claude.Session{{running}}
	h.transcript(t, "plan", h.folder("plan"), time.Hour)
	file := filepath.Join(h.root, "plan.claudes.zip")

	h.exits(t, exitRefused, "session", "export", "running", "-o", file)
	assertContains(t, h.err.String(), "Stop it first")
	h.ok(t, "session", "export", "plan", "-o", file)
	h.exits(t, exitRefused, "session", "export", "plan", "-o", file)
	assertContains(t, h.err.String(), "Pass --force")
	h.ok(t, "session", "export", "plan", "-o", file, "--force")
	h.fails(t, "session", "export", "plan", "-o", "json")
	assertContains(t, h.err.String(), "must end in .zip")
}

func TestSessionExportNamesTheArchiveAfterTheSession(t *testing.T) {
	h := newHarness(t)
	h.transcript(t, "fix: the build/ci", h.folder("plan"), time.Hour)
	t.Chdir(h.root)

	h.ok(t, "session", "export", "fix: the build/ci")
	if _, err := os.Stat(filepath.Join(h.root, "fix--the-build-ci.claudes.zip")); err != nil {
		t.Fatal(err)
	}
}

func TestSessionExportHandoffAsksAnUnsavedFork(t *testing.T) {
	h := newHarness(t)
	id := h.transcript(t, "plan", h.folder("plan"), time.Hour)
	h.agents.forkReply = "## Goal\n\nShip it."
	file := filepath.Join(h.root, "plan.claudes.zip")

	h.ok(t, "session", "export", "--handoff", "plan", "-o", file)
	assertCalls(t, h, "fork "+id+" in plan")
	if len(h.agents.forkPrompts) != 1 || h.agents.forkPrompts[0] != handoffPrompt {
		t.Fatalf("prompts %q", h.agents.forkPrompts)
	}
	for _, heading := range []string{"Goal", "Where it stands", "Next steps", "Open questions", "Files in play"} {
		assertContains(t, handoffPrompt, heading)
	}
	if got := readArchive(t, file)["handoff.md"]; got != "## Goal\n\nShip it.\n" {
		t.Fatalf("handoff.md %q", got)
	}

	// A failed fork writes nothing.
	h.agents.failures = map[string]string{"fork " + id + " in plan": "not logged in"}
	other := filepath.Join(h.root, "other.claudes.zip")
	h.fails(t, "session", "export", "--handoff", "plan", "-o", other)
	assertContains(t, h.err.String(), "not logged in")
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatalf("wrote %s: %v", other, err)
	}
}

func TestArchiveNameKeepsOnlyWhatEveryOSAllows(t *testing.T) {
	h := newHarness(t)
	id := h.transcript(t, "", h.folder("plan"), time.Hour)
	list, err := h.app.pastSessions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := archiveName(list[0]); got != id[:8]+".claudes.zip" {
		t.Errorf("unnamed: %q", got)
	}
	list[0].Name = `a<b>:c"d|e?f*g\h é.`
	if got := archiveName(list[0]); strings.ContainsAny(strings.TrimSuffix(got, ".claudes.zip"), `<>:"|?*\/ .`) {
		t.Errorf("named: %q", got)
	}
}
