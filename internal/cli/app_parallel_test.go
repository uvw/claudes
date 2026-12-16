package cli

import (
	"context"
	"regexp"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/uvw/claudes/internal/claude"
)

// gate holds each call that enters it until n are inside at once, which only
// happens when that many run at once, and counts the most inside at a time.
type gate struct {
	t      *testing.T
	n      int
	mu     sync.Mutex
	in     int
	most   int
	full   chan struct{}
	opened bool
	// whenFull runs once, when n are inside.
	whenFull func()
}

func newGate(t *testing.T, n int) *gate {
	return &gate{t: t, n: n, full: make(chan struct{})}
}

func (g *gate) enter() {
	g.mu.Lock()
	g.in++
	g.most = max(g.most, g.in)
	if g.in == g.n && !g.opened {
		g.opened = true
		if g.whenFull != nil {
			g.whenFull()
		}
		close(g.full)
	}
	g.mu.Unlock()
	select {
	case <-g.full:
	case <-time.After(5 * time.Second):
		g.t.Errorf("%d sessions never ran at once", g.n)
	}
	// Long enough that a session started beyond the limit would be counted.
	time.Sleep(20 * time.Millisecond)
	g.mu.Lock()
	g.in--
	g.mu.Unlock()
}

func (h *harness) idle(names ...string) []claude.Session {
	sessions := make([]claude.Session, 0, len(names))
	for _, n := range names {
		sessions = append(sessions, h.bg(n, "idle"))
	}
	return sessions
}

func TestSessionsRunUpToTheLimitAtOnceAndNeverMore(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config string
		args   []string
		want   int
	}{
		{"default", "", nil, defaultParallel},
		{"flag", "", []string{"--parallel", "3"}, 3},
		{"config", "restart:\n  parallel: 2\n", nil, 2},
		{"flag over config", "restart:\n  parallel: 2\n", []string{"--parallel", "3"}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.withConfig(t, tc.config)
			sessions := h.idle("alpha", "beta", "gamma", "delta", "epsilon", "zeta")
			h.agents.snapshots = [][]claude.Session{sessions}
			g := newGate(t, tc.want)
			h.agents.beforeRespawn = func(string) { g.enter() }

			h.ok(t, append([]string{"restart"}, tc.args...)...)

			if g.most != tc.want {
				t.Fatalf("%d sessions at once, want %d", g.most, tc.want)
			}
			if len(h.agents.calls) != len(sessions) {
				t.Fatalf("calls %q", h.agents.calls)
			}
		})
	}
}

func TestPauseResumeAndPingRunSessionsAtOnce(t *testing.T) {
	for _, args := range [][]string{{"pause"}, {"ping", "alpha", "beta", "gamma"}, {"resume"}} {
		t.Run(args[0], func(t *testing.T) {
			h := newHarness(t)
			sessions := h.idle("alpha", "beta", "gamma")
			h.agents.snapshots = [][]claude.Session{sessions}
			g := newGate(t, 3)
			if args[0] == "resume" {
				h.ok(t, "pause")
				h.world([]claude.Session{})
				h.app.Agents = gatedResume{h.agents, g}
			} else {
				h.agents.beforeStop = func(string) { g.enter() }
			}

			h.ok(t, append(args, "--parallel", "3")...)

			if g.most != 3 {
				t.Fatalf("%d sessions at once, want 3", g.most)
			}
		})
	}
}

// gatedResume holds each resume in g.
type gatedResume struct {
	*fakeAgents
	g *gate
}

func (r gatedResume) Resume(ctx context.Context, dir claude.ConfigDir, sessionID, cwd, prompt string, job claude.NewJob) (string, error) {
	r.g.enter()
	return r.fakeAgents.Resume(ctx, dir, sessionID, cwd, prompt, job)
}

func TestParallelOneHandlesOneSessionAtATimeAsBefore(t *testing.T) {
	h := newHarness(t)
	busy, idle, last := h.bg("busy", "busy"), h.bg("idle", "idle"), h.bg("last", "idle")
	h.agents.snapshots = [][]claude.Session{{busy, idle, last}}
	g := newGate(t, 1)
	h.agents.beforeStop = func(string) { g.enter() }
	h.agents.beforeRespawn = func(string) { g.enter() }

	h.ok(t, "restart", "--ping", "--parallel", "1")

	if g.most != 1 {
		t.Fatalf("%d sessions at once", g.most)
	}
	assertCalls(t, h,
		"stop "+busy.JobID,
		"resume "+busy.SessionID+" in busy prompt="+defaultPing,
		"respawn "+idle.JobID,
		"respawn "+last.JobID,
	)
	progress := regexp.MustCompile(`(?m)^  restarted .*$`).FindAllString(h.out.String(), -1)
	want := []string{"  restarted  busy and pinged", "  restarted  idle", "  restarted  last"}
	if diff := cmp.Diff(want, progress); diff != "" {
		t.Fatalf("progress (-want +got):\n%s", diff)
	}
}

func TestParallelTakesOnlyAPositiveCount(t *testing.T) {
	h := newHarness(t)
	h.agents.snapshots = [][]claude.Session{h.idle("alpha")}
	for _, bad := range []string{"0", "-2", "many"} {
		h.err.Reset()
		h.fails(t, "restart", "--parallel", bad)
		assertContains(t, h.err.String(), "must be a whole number, 1 or more")
	}
	assertCalls(t, h)
}

func TestTheHostGoesAloneAfterEveryOtherSession(t *testing.T) {
	h := newHarness(t)
	host := h.bg("host", "idle")
	others := h.idle("alpha", "beta", "gamma")
	h.host(host)
	h.agents.snapshots = [][]claude.Session{append([]claude.Session{host}, others...)}
	g := newGate(t, 3)
	h.agents.beforeRespawn = func(id string) {
		if id != host.SessionID {
			g.enter()
			return
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.in != 0 {
			t.Errorf("the host restarted with %d other session(s) in flight", g.in)
		}
	}

	h.ok(t, "restart")

	if g.most != 3 {
		t.Fatalf("%d sessions at once, want 3", g.most)
	}
	if last := h.agents.calls[len(h.agents.calls)-1]; last != "respawn "+host.JobID {
		t.Fatalf("calls %q, want the host last", h.agents.calls)
	}
	assertContains(t, h.out.String(), "Restarting this session (host) last. Output ends here.")
}

func TestCtrlCLetsTheSessionsInFlightFinishAndStartsNoMore(t *testing.T) {
	h := newHarness(t)
	sessions := h.idle("alpha", "beta", "gamma", "delta", "epsilon")
	h.agents.snapshots = [][]claude.Session{sessions}
	g := newGate(t, 3)
	// The Ctrl-C comes while three sessions are in flight.
	g.whenFull = func() { h.interrupt() }
	h.agents.beforeRespawn = func(string) { g.enter() }

	h.exits(t, exitInterrupted, "restart", "--parallel", "3")

	assertCallsBySession(t, h,
		[]string{"respawn " + sessions[0].JobID},
		[]string{"respawn " + sessions[1].JobID},
		[]string{"respawn " + sessions[2].JobID},
	)
	for _, name := range []string{"alpha", "beta", "gamma"} {
		assertContains(t, h.out.String(), "restarted  "+name)
	}
	assertContains(t, h.err.String(), "Not reached after Ctrl-C, left as they were: delta, epsilon")
}

// outOfOrder makes alpha's respawn wait until beta's and gamma's are done, so
// the sessions finish in the reverse of the plan's order.
func outOfOrder(t *testing.T, h *harness) []claude.Session {
	sessions := h.idle("alpha", "beta", "gamma")
	h.agents.snapshots = [][]claude.Session{sessions}
	h.agents.beforeRespawn = func(id string) {
		if id != sessions[0].SessionID {
			return
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			h.agents.mu.Lock()
			n := len(h.agents.calls)
			h.agents.mu.Unlock()
			if n == 2 {
				return
			}
			if time.Now().After(deadline) {
				t.Error("beta and gamma never ran while alpha waited")
				return
			}
			time.Sleep(time.Millisecond)
		}
	}
	return sessions
}

func TestProgressAndTheReportKeepThePlansOrder(t *testing.T) {
	h := newHarness(t)
	sessions := outOfOrder(t, h)

	h.ok(t, "restart")

	if last := h.agents.calls[2]; last != "respawn "+sessions[0].JobID {
		t.Fatalf("calls %q, want alpha's last", h.agents.calls)
	}
	progress := regexp.MustCompile(`(?m)^  restarted .*$`).FindAllString(h.out.String(), -1)
	want := []string{"  restarted  alpha", "  restarted  beta", "  restarted  gamma"}
	if diff := cmp.Diff(want, progress); diff != "" {
		t.Fatalf("progress (-want +got):\n%s", diff)
	}

	h = newHarness(t)
	outOfOrder(t, h)
	h.ok(t, "restart", "-o", "json")
	if diff := cmp.Diff([]string{"alpha restarted", "beta restarted", "gamma restarted"}, results(readReport(t, h).Results)); diff != "" {
		t.Fatalf("results (-want +got):\n%s", diff)
	}
}

func TestAFailedSessionDoesNotStopTheOthers(t *testing.T) {
	h := newHarness(t)
	sessions := h.idle("alpha", "beta", "gamma")
	h.agents.snapshots = [][]claude.Session{sessions}
	h.agents.failures = map[string]string{"stop " + sessions[0].JobID: "boom"}
	g := newGate(t, 3)
	h.agents.beforeStop = func(string) { g.enter() }

	h.fails(t, "pause")

	assertCallsBySession(t, h,
		[]string{"stop " + sessions[0].JobID},
		[]string{"stop " + sessions[1].JobID},
		[]string{"stop " + sessions[2].JobID},
	)
	assertContains(t, h.out.String(), "paused     beta")
	assertContains(t, h.out.String(), "paused     gamma")
	assertContains(t, h.err.String(), "alpha: boom")
}

// Another session's listing may be newer than the one a session came from, so
// a stop checks the PID against its own session's listing.
func TestAStopGetsTheTimeItsOwnSessionWasListed(t *testing.T) {
	h := newHarness(t)
	term := h.tty("terminal", "idle")
	h.agents.snapshots = [][]claude.Session{{term}}
	listed, err := h.app.listIn(context.Background(), h.app.Accounts, true)
	if err != nil || len(listed) != 1 || !listed[0].ListedAt.Equal(start) {
		t.Fatalf("listed %+v, err %v", listed, err)
	}
	h.advance(freshFor)
	if _, err := h.app.relist(context.Background(), h.app.Accounts, true); err != nil {
		t.Fatal(err)
	}

	if err := h.app.stopSession(context.Background(), listed[0]); err != nil {
		t.Fatal(err)
	}
	if len(h.terminatedListed) != 1 || !h.terminatedListed[0].Equal(start) {
		t.Fatalf("the stop got listing time %v, want %v", h.terminatedListed, start)
	}
}

func TestWaitsShareListings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		h.agents.snapshots = [][]claude.Session{h.idle("alpha")}
		release := make(chan struct{})
		h.agents.beforeList = func() { <-release }
		ctx := context.Background()
		var dir claude.ConfigDir
		early := []func(context.Context) ([]claude.Session, error){h.app.waitList(dir), h.app.waitList(dir), h.app.waitList(dir)}
		got := make([]int, 4)
		go func() { s, _ := early[0](ctx); got[0] = len(s) }()
		synctest.Wait()
		// A wait that begins once a listing has started needs a later one.
		late := h.app.waitList(dir)
		go func() { s, _ := early[1](ctx); got[1] = len(s) }()
		go func() { s, _ := early[2](ctx); got[2] = len(s) }()
		go func() { s, _ := late(ctx); got[3] = len(s) }()
		synctest.Wait()
		close(release)
		synctest.Wait()

		if h.agents.lists != 2 {
			t.Fatalf("%d listings for four waits, want 2", h.agents.lists)
		}
		if !slices.Equal(got, []int{1, 1, 1, 1}) {
			t.Fatalf("sessions each wait saw: %v", got)
		}
	})
}
