package cli

import (
	"testing"

	"github.com/uvw/claudes/internal/claude"
)

func TestHopRefusesALastArgumentThatIsNoAccount(t *testing.T) {
	h := newHarness(t)
	h.account("work")
	alpha, beta := h.bg("alpha", "idle"), h.bg("beta", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha, beta}}

	h.exits(t, exitRefused, "hop", "alpha", "beta")
	assertContains(t, h.err.String(), `the last argument is the account to move to: no account "beta"`)
	h.fails(t, "hop", "alpha")
	h.fails(t, "restart", "--to", "work")
	assertContains(t, h.err.String(), "--to moves only the sessions you name")
	assertCalls(t, h)
}
