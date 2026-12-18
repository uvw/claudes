package cli

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/render"
)

func TestWhereOneMatchPrintsTheBareFolder(t *testing.T) {
	h := newHarness(t)
	a := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{a, h.bg("bravo", "idle")}}

	h.ok(t, "where", "alpha")

	if h.out.String() != a.Cwd+"\n" {
		t.Fatalf("output %q", h.out.String())
	}
}

func TestWherePatternPrintsEveryMatch(t *testing.T) {
	h := newHarness(t)
	a, b := h.bg("plan-a", "idle"), h.bg("plan-b", "idle")
	h.agents.snapshots = [][]claude.Session{{a, b, h.bg("other", "idle")}}

	h.ok(t, "where", "plan*")

	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 3 || !regexp.MustCompile(`^ID +DIR +NAME$`).MatchString(lines[0]) ||
		!strings.HasPrefix(lines[1], a.ID()) || !strings.HasSuffix(lines[1], "plan-a") || !strings.Contains(lines[1], render.Middle(render.HomeShort(a.Cwd), render.MaxDir)) ||
		!strings.HasPrefix(lines[2], b.ID()) || !strings.HasSuffix(lines[2], "plan-b") || !strings.Contains(lines[2], render.Middle(render.HomeShort(b.Cwd), render.MaxDir)) {
		t.Fatalf("output:\n%s", h.out)
	}
}

func TestWhereJSON(t *testing.T) {
	h := newHarness(t)
	a := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{a}}

	h.ok(t, "where", "alpha", "-o", "json")

	fromWhere := h.out.String()
	h.out.Reset()
	h.ok(t, "ls", "alpha", "-o", "json")
	if fromWhere != h.out.String() {
		t.Fatalf("where:\n%s\nls:\n%s", fromWhere, h.out)
	}
	var got []map[string]any
	if err := json.Unmarshal([]byte(fromWhere), &got); err != nil || len(got) != 1 {
		t.Fatalf("got %v, err %v", got, err)
	}
	if got[0]["sessionId"] != a.SessionID || got[0]["cwd"] != a.Cwd {
		t.Fatalf("got %v", got[0])
	}
}

func TestWhereTakesPathTargetsAndIn(t *testing.T) {
	h := newHarness(t)
	api := treeWorld(h)
	t.Chdir(api)
	sub := filepath.Join(api, "sub")

	h.ok(t, "where", "./sub")
	if h.out.String() != sub+"\n" {
		t.Fatalf("where ./sub: %q", h.out)
	}
	h.out.Reset()
	h.ok(t, "where", ".")
	if out := h.out.String(); !strings.Contains(out, "api-sub") || strings.Contains(out, "docs") {
		t.Fatalf("where .:\n%s", out)
	}
	h.out.Reset()
	h.ok(t, "where", "-i", "./sub")
	if h.out.String() != sub+"\n" {
		t.Fatalf("where -i ./sub: %q", h.out)
	}
	h.out.Reset()
	h.ok(t, "where", "api", "--in", api)
	if out := h.out.String(); !strings.Contains(out, "api-sub") || strings.Contains(out, "docs") {
		t.Fatalf("where api --in:\n%s", out)
	}
}

func TestWhereFailsOnAPathThatMatchesNothing(t *testing.T) {
	h := newHarness(t)
	t.Chdir(treeWorld(h))

	h.exits(t, 2, "where", "./nowhere")
	assertContains(t, h.err.String(), `no session matches "./nowhere"`)
	h.err.Reset()
	h.exits(t, 2, "where", "-i", h.folder("empty"))
	assertContains(t, h.err.String(), "no session runs in")
	h.err.Reset()
	h.fails(t, "where")
	assertContains(t, h.err.String(), "-i DIR")
}
