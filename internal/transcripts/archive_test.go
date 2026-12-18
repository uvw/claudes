package transcripts

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// exported writes a session that ran in /Users/you/src/api on a Mac, with a
// subagent, a tool result, and file history, and exports it. It returns the
// archive.
func exported(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	at := time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)
	src := Store{Dir: filepath.Join(root, "old", "projects"), Home: filepath.Join(root, "old")}
	path := filepath.Join(src.Dir, Folder("/Users/you/src/api"), sid+".jsonl")
	write(t, path, at,
		line(t, map[string]any{"type": "user", "sessionId": sid, "cwd": "/Users/you/src/api", "message": map[string]any{"content": "fix /Users/you/src/api/a.go"}}),
		line(t, map[string]any{"type": "custom-title", "customTitle": "api", "sessionId": sid}),
		`{"type":"assistant","cwd":"/Users/you/src/api","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/Users/you/src/api/a.go"}}]}}`+"\n",
		`{"type":"assistant","partial`)
	sidecar := strings.TrimSuffix(path, ".jsonl")
	write(t, filepath.Join(sidecar, "subagents", "agent-1.jsonl"), at,
		`{"type":"user","cwd":"/Users/you/src/api","isSidechain":true}`+"\n")
	write(t, filepath.Join(sidecar, "tool-results", "t.txt"), at, "/Users/you/src/api/a.go\n")
	write(t, filepath.Join(src.Home, "file-history", sid, "abc@v1"), at, "old a.go\n")
	if err := os.Symlink("/etc/passwd", filepath.Join(sidecar, "link")); err != nil && runtime.GOOS != "windows" {
		t.Fatal(err)
	}
	list, err := src.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list %+v, err %v", list, err)
	}
	archive := filepath.Join(root, "api.claudes.zip")
	m := Manifest{SessionID: sid, Name: "api", Cwd: "/Users/you/src/api", RepoDir: "/Users/you/src/api", Home: "/Users/you", OS: "darwin", ExportedAt: at}
	if err := src.Export(archive, list[0], m, []byte("## Goal\n"), false); err != nil {
		t.Fatal(err)
	}
	if err := src.Export(archive, list[0], m, nil, false); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("a second export replaced the first: %v", err)
	}
	return archive
}

func TestExportThenImportMapsPathsAndKeepsTheRest(t *testing.T) {
	archive := exported(t)
	a, err := OpenArchive(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Manifest.Format != FormatVersion || a.Manifest.SessionID != sid || string(a.Handoff) != "## Goal\n" {
		t.Fatalf("manifest %+v, handoff %q", a.Manifest, a.Handoff)
	}
	for _, f := range a.zr.File {
		if strings.Contains(f.Name, "link") || filepath.IsAbs(f.Name) {
			t.Errorf("entry %q", f.Name)
		}
	}

	home := t.TempDir()
	cwd := filepath.Join(home, "api")
	st := Store{Dir: filepath.Join(home, "projects"), Home: home, Moves: filepath.Join(home, "moves.json")}
	m := mapper(t, "darwin", runtime.GOOS, PathRule{Name: "repository", Old: "/Users/you/src/api", New: cwd})
	target, err := st.Import(a, cwd, m)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(st.Dir, Folder(cwd), sid+".jsonl"); target != want {
		t.Fatalf("imported to %s, want %s", target, want)
	}
	data, _ := os.ReadFile(target)
	text := string(data)
	if strings.Contains(text, "partial") || !strings.Contains(text, "fix /Users/you/src/api/a.go") ||
		!strings.Contains(text, jsonString(filepath.Join(cwd, "a.go"))) {
		t.Errorf("transcript:\n%s", text)
	}
	sub, _ := os.ReadFile(filepath.Join(st.Dir, Folder(cwd), sid, "subagents", "agent-1.jsonl"))
	result, _ := os.ReadFile(filepath.Join(st.Dir, Folder(cwd), sid, "tool-results", "t.txt"))
	backup, _ := os.ReadFile(filepath.Join(home, "file-history", sid, "abc@v1"))
	if !strings.Contains(string(sub), jsonString(cwd)) || string(result) != "/Users/you/src/api/a.go\n" || string(backup) != "old a.go\n" {
		t.Errorf("subagent %q, tool result %q, backup %q", sub, result, backup)
	}

	list, err := st.List()
	if err != nil || len(list) != 1 || list[0].Cwd != cwd || list[0].Name != "api" ||
		!list[0].LastActive.Equal(time.Date(2026, 11, 14, 18, 0, 0, 0, time.UTC)) {
		t.Fatalf("list %+v, err %v", list, err)
	}
	if _, err := st.Import(a, cwd, m); err == nil || !strings.Contains(err.Error(), "already here") {
		t.Fatalf("a second import: %v", err)
	}
}

func jsonString(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// archiveOf writes a zip of entries, a name and its content each, with the
// links named in links.
func archiveOf(t *testing.T, entries [][2]string, links ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.claudes.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name, body string, mode fs.FileMode) {
		h := &zip.FileHeader{Name: name}
		h.SetMode(mode)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	for _, e := range entries {
		add(e[0], e[1], 0o644)
	}
	for _, l := range links {
		add(l, "/etc/passwd", fs.ModeSymlink|0o777)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return path
}

const goodManifest = `{"format":1,"sessionId":"` + sid + `","cwd":"/Users/you/src/api","home":"/Users/you","os":"darwin"}`

func TestOpenArchiveRefusesWhatCouldLandElsewhere(t *testing.T) {
	ok := [][2]string{{"manifest.json", goodManifest}, {"transcript.jsonl", "{}\n"}}
	for name, tc := range map[string]struct {
		extra [][2]string
		links []string
	}{
		"climbs out":      {extra: [][2]string{{"sidecar/../../evil", "x"}}},
		"absolute":        {extra: [][2]string{{"/etc/evil", "x"}}},
		"backslash":       {extra: [][2]string{{`sidecar\..\..\evil`, "x"}}},
		"drive":           {extra: [][2]string{{"sidecar/C:evil", "x"}}},
		"unknown":         {extra: [][2]string{{"evil.sh", "x"}}},
		"twice":           {extra: [][2]string{{"sidecar/a", "x"}, {"sidecar/a", "y"}}},
		"link":            {links: []string{"sidecar/link"}},
		"link to history": {links: []string{"file-history/abc@v1"}},
	} {
		_, err := OpenArchive(archiveOf(t, append(append([][2]string{}, ok...), tc.extra...), tc.links...))
		if !errors.Is(err, ErrArchive) {
			t.Errorf("%s: %v", name, err)
		}
	}
	a, err := OpenArchive(archiveOf(t, append(ok, [2]string{"sidecar/subagents/a.jsonl", "{}\n"})))
	if err != nil {
		t.Fatal(err)
	}
	a.Close()
}

func TestOpenArchiveRefusesAFormatItDoesNotKnow(t *testing.T) {
	for _, manifest := range []string{
		strings.Replace(goodManifest, `"format":1`, `"format":2`, 1),
		strings.Replace(goodManifest, `"format":1,`, ``, 1),
		strings.Replace(goodManifest, sid, "../../x", 1),
		`not json`,
	} {
		_, err := OpenArchive(archiveOf(t, [][2]string{{"manifest.json", manifest}, {"transcript.jsonl", "{}\n"}}))
		if !errors.Is(err, ErrArchive) {
			t.Errorf("%s: %v", manifest, err)
		}
	}
	if _, err := OpenArchive(archiveOf(t, [][2]string{{"manifest.json", goodManifest}})); !errors.Is(err, ErrArchive) {
		t.Errorf("no transcript: %v", err)
	}
	notZip := filepath.Join(t.TempDir(), "x.zip")
	write(t, notZip, time.Now(), "hello")
	if _, err := OpenArchive(notZip); !errors.Is(err, ErrArchive) {
		t.Errorf("not a zip: %v", err)
	}
}

func TestCountWritesNothing(t *testing.T) {
	a, err := OpenArchive(exported(t))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	m := mapper(t, "darwin", "linux", PathRule{Name: "repository", Old: "/Users/you/src/api", New: "/home/you/api"})
	if err := a.Count(m); err != nil {
		t.Fatal(err)
	}
	// Two cwd fields and a file_path in the transcript, and a cwd in the
	// subagent's.
	if m.Counts[0] != 4 {
		t.Fatalf("counts %v", m.Counts)
	}
}
