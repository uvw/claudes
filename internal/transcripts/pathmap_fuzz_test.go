package transcripts

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// fuzzOS are the systems the mapper converts between, as runtime.GOOS names
// them.
var fuzzOS = []string{"darwin", "linux", "windows"}

// FuzzMapPath maps any path, and a record holding it, from each OS to each
// other. A mapped path starts with a rule's new path; an unmapped one, and a
// record holding only it, stay byte for byte; and any line that was JSON
// stays JSON.
func FuzzMapPath(f *testing.F) {
	for _, seed := range []string{
		"/Users/you/src/api/a.go", "/private/var/folders/x/a", "/Users/You/SRC/api", "/home/you/../you/src/api/b",
		`C:\Users\you\src\api\a.go`, `c:/users/you/src/api`, `C:`, `C:x`, `\\server\share\a`, "relative/a.go", "", "/",
		"/Users/you/src/api/\u00e9\u0000\"\\<>&", "/Users/you/src/apix",
	} {
		f.Add(seed, uint8(0))
		f.Add(seed, uint8(5))
	}
	f.Fuzz(func(t *testing.T, p string, pair uint8) {
		from, to := fuzzOS[int(pair)%3], fuzzOS[int(pair/3)%3]
		rules := map[string][]PathRule{
			"darwin":  {{Name: "repository", Old: "/Users/you/src/api", New: "/x/api"}, {Name: "home", Old: "/Users/you", New: "/x"}, {Name: "--map", Old: "/private/var", New: "/v"}},
			"linux":   {{Name: "repository", Old: "/home/you/src/api", New: "/x/api"}, {Name: "home", Old: "/home/you", New: "/x"}, {Name: "--map", Old: "/", New: "/r"}},
			"windows": {{Name: "repository", Old: `C:\Users\you\src\api`, New: "/x/api"}, {Name: "home", Old: `C:\Users\you`, New: "/x"}, {Name: "--map", Old: `D:\`, New: "/d"}},
		}[from]
		for i := range rules {
			if to == "windows" {
				rules[i].New = `E:` + strings.ReplaceAll(rules[i].New, "/", `\`)
			}
		}
		m, err := NewMapper(from, to, rules)
		if err != nil {
			t.Fatal(err)
		}
		out, ok := m.Path(p)
		if !ok {
			if out != p {
				t.Fatalf("unmapped %q came back as %q", p, out)
			}
		} else if !underNewPath(out, m.Rules) {
			t.Fatalf("%q mapped to %q, under no rule's new path", p, out)
		}

		record, err := json.Marshal(map[string]any{
			"type": "assistant", "cwd": p,
			"message": map[string]any{"content": []any{
				map[string]any{"type": "text", "text": p},
				map[string]any{"type": "tool_use", "input": map[string]any{"file_path": p, "command": p}},
			}},
		})
		if err != nil {
			t.Skip()
		}
		if got := throughRewrite(t, m, record); !ok && !bytes.Equal(got, record) {
			t.Fatalf("%q changed with no path mapped: %q", record, got)
		}
		throughRewrite(t, m, []byte(p))
	})
}

// throughRewrite is line through m.Rewrite, which must keep JSON valid.
func throughRewrite(t *testing.T, m *Mapper, line []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := m.Rewrite(&buf, bytes.NewReader(line)); err != nil {
		t.Fatal(err)
	}
	if json.Valid(line) && !json.Valid(buf.Bytes()) {
		t.Fatalf("%q became %q, which is not JSON", line, buf.Bytes())
	}
	return buf.Bytes()
}

func underNewPath(p string, rules []PathRule) bool {
	for _, r := range rules {
		if strings.HasPrefix(p, r.newPath) {
			return true
		}
	}
	return false
}
