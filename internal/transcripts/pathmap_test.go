package transcripts

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func mapper(t *testing.T, from, to string, rules ...PathRule) *Mapper {
	t.Helper()
	m, err := NewMapper(from, to, rules)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMapperTakesAMacSessionToWindowsAndBack(t *testing.T) {
	toWindows := mapper(t, "darwin", "windows",
		PathRule{Name: "repository", Old: "/Users/you/src/api", New: `D:\work\api`},
		PathRule{Name: "home", Old: "/Users/you", New: `C:\Users\me`},
		PathRule{Name: "--map", Old: "/opt/data", New: `E:\data\`},
	)
	toMac := mapper(t, "windows", "darwin",
		PathRule{Name: "repository", Old: `D:\work\api`, New: "/Users/you/src/api"},
		PathRule{Name: "home", Old: `C:\Users\me`, New: "/Users/you"},
		PathRule{Name: "--map", Old: `E:\data`, New: "/opt/data"},
	)
	for _, tc := range []struct{ mac, windows string }{
		{"/Users/you/src/api", `D:\work\api`},
		{"/Users/you/src/api/internal/cli/ls.go", `D:\work\api\internal\cli\ls.go`},
		{"/Users/you/.claude/plans/x.md", `C:\Users\me\.claude\plans\x.md`},
		{"/opt/data/a.csv", `E:\data\a.csv`},
	} {
		if got, ok := toWindows.Path(tc.mac); !ok || got != tc.windows {
			t.Errorf("%s to Windows: %q, %v, want %q", tc.mac, got, ok, tc.windows)
		}
		if got, ok := toMac.Path(tc.windows); !ok || got != tc.mac {
			t.Errorf("%s to macOS: %q, %v, want %q", tc.windows, got, ok, tc.mac)
		}
	}
}

func TestMapperMatchesAsTheOldOSDoes(t *testing.T) {
	mac := mapper(t, "darwin", "linux", PathRule{Name: "repository", Old: "/private/var/folders/x/api", New: "/home/you/api"})
	for _, p := range []string{"/var/folders/x/api/a.go", "/private/var/folders/x/API/a.go", "/var/folders/x/./api/b/../a.go"} {
		if got, ok := mac.Path(p); !ok || got != "/home/you/api/a.go" {
			t.Errorf("%s: %q, %v", p, got, ok)
		}
	}
	windows := mapper(t, "windows", "linux", PathRule{Name: "--map", Old: `c:\`, New: "/mnt/c"})
	if got, ok := windows.Path(`C:/Users/You/a.go`); !ok || got != "/mnt/c/Users/You/a.go" {
		t.Errorf("windows: %q, %v", got, ok)
	}
	linux := mapper(t, "linux", "darwin", PathRule{Name: "home", Old: "/home/you", New: "/Users/you"})
	for _, p := range []string{"/home/You/a.go", "/home/youth/a.go", "relative/a.go", `C:\home\you`} {
		if got, ok := linux.Path(p); ok || got != p {
			t.Errorf("%s mapped to %q", p, got)
		}
	}
}

func TestTheLongestOldPathWinsAndATieGoesToTheFirstRule(t *testing.T) {
	m := mapper(t, "darwin", "darwin",
		PathRule{Name: "repository", Old: "/Users/you/src/api", New: "/Users/me/api"},
		PathRule{Name: "home", Old: "/Users/you", New: "/Users/me"},
		PathRule{Name: "--map", Old: "/Users/you/src/api/vendor", New: "/vendor"},
		PathRule{Name: "--map", Old: "/Users/you", New: "/elsewhere"},
	)
	for p, want := range map[string]string{
		"/Users/you/src/api/a.go":        "/Users/me/api/a.go",
		"/Users/you/src/api/vendor/b.go": "/vendor/b.go",
		"/Users/you/notes.md":            "/Users/me/notes.md",
	} {
		if got, _ := m.Path(p); got != want {
			t.Errorf("%s: %q, want %q", p, got, want)
		}
	}
}

func TestNewMapperRefusesARelativePath(t *testing.T) {
	if _, err := NewMapper("darwin", "windows", []PathRule{{Name: "--map", Old: "src", New: `C:\src`}}); err == nil {
		t.Error("a relative old path went through")
	}
	if _, err := NewMapper("darwin", "windows", []PathRule{{Name: "--map", Old: "/src", New: "/src"}}); err == nil {
		t.Error("a POSIX path went through as a Windows one")
	}
}

func TestRewriteMapsPathsButNotWhatWasSaid(t *testing.T) {
	m := mapper(t, "darwin", "windows",
		PathRule{Name: "repository", Old: "/Users/you/src/api", New: `C:\Users\me\api`},
		PathRule{Name: "home", Old: "/Users/you", New: `C:\Users\me`},
	)
	in := strings.Join([]string{
		`{"type":"user","cwd":"/Users/you/src/api","message":{"role":"user","content":"look at /Users/you/src/api/a.go & tell me"}}`,
		`{"type":"assistant","cwd":"/Users/you/src/api","message":{"content":[{"type":"text","text":"Reading /Users/you/src/api/a.go"},{"type":"tool_use","name":"Read","input":{"file_path":"/Users/you/src/api/a.go"}},{"type":"tool_use","name":"Grep","input":{"pattern":"x","path":"/Users/you/notes"}},{"type":"tool_use","name":"Bash","input":{"command":"cat /Users/you/src/api/a.go"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","content":"/Users/you/src/api/a.go: 3 lines"}]},"toolUseResult":{"filePath":"/Users/you/src/api/a.go"}}`,
		`{"type":"file-history-snapshot","snapshot":{"trackedFileBackups":{"/Users/you/src/api/a.go":{"backupFileName":"abc@v1"},"rel.go":{"backupFileName":"def@v1"}}}}`,
		`{"type":"mode","mode":"plan"}`,
		`not json "cwd"`,
		``,
	}, "\n")
	var out bytes.Buffer
	if err := m.Rewrite(&out, strings.NewReader(in)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")
	var rec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["cwd"] != `C:\Users\me\api` || rec["message"].(map[string]any)["content"] != "look at /Users/you/src/api/a.go & tell me" {
		t.Errorf("user record: %s", lines[0])
	}
	for _, want := range []string{
		`"file_path":"C:\\Users\\me\\api\\a.go"`, `"path":"C:\\Users\\me\\notes"`,
		`"text":"Reading /Users/you/src/api/a.go"`, `"command":"cat /Users/you/src/api/a.go"`,
	} {
		if !strings.Contains(lines[1], want) {
			t.Errorf("tool calls lack %s: %s", want, lines[1])
		}
	}
	if lines[2] != strings.Split(in, "\n")[2] || lines[4] != `{"type":"mode","mode":"plan"}` || lines[5] != `not json "cwd"` {
		t.Errorf("tool output or a record without paths changed:\n%s", out.String())
	}
	if !strings.Contains(lines[3], `"C:\\Users\\me\\api\\a.go":{"backupFileName":"abc@v1"}`) || !strings.Contains(lines[3], `"rel.go"`) {
		t.Errorf("snapshot: %s", lines[3])
	}
	if want := []int{4, 1}; m.Counts[0] != want[0] || m.Counts[1] != want[1] {
		t.Errorf("counts %v, want %v", m.Counts, want)
	}
}
