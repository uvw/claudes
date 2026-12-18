package cli

import (
	"strings"
	"testing"

	"github.com/uvw/claudes/internal/claude"
)

func TestTeamAndItsAliasesListTeams(t *testing.T) {
	h := newHarness(t)
	lead, other := h.bg("lead", "busy"), h.bg("other", "busy")
	h.agents.snapshots = [][]claude.Session{{lead, other}}
	h.team(t, lead, "writer", "tester")
	h.team(t, other, "reader")

	for _, args := range [][]string{{"teams"}, {"teams", "ls"}, {"team"}, {"t", "ls"}, {"teams", "-a", "--account", "~/.claude"}} {
		h.out.Reset()
		h.ok(t, args...)
		assertContains(t, h.out.String(), "writer, tester")
		assertContains(t, h.out.String(), "reader")
	}
	h.out.Reset()
	h.ok(t, "teams", "lead")
	if out := h.out.String(); !strings.Contains(out, "writer, tester") || strings.Contains(out, "reader") {
		t.Fatalf("teams lead listed:\n%s", out)
	}
	if len(h.execs) != 0 {
		t.Fatalf("an alias passed through to claude agents: %q", h.execs)
	}
}
