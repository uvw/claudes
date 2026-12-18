package cli

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/uvw/claudes/internal/claude"
)

func TestBrokenConfigStopsCommandsButConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "output:\n  fromat: json\n")
	if code := h.run("ls"); code != 1 || !strings.Contains(h.err.String(), "claudes config edit") {
		t.Fatalf("ls: exit %d, %q", code, h.err)
	}
	if len(h.agents.calls) > 0 {
		t.Fatalf("ls reached claude with a broken config: %v", h.agents.calls)
	}
	h.err.Reset()
	if code := h.run("-v", "ls"); code != 1 || !strings.Contains(h.err.String(), "claudes config edit") || len(h.agents.calls) > 0 {
		t.Fatalf("-v ls: exit %d, %q, calls %v", code, h.err, h.agents.calls)
	}
	h.err.Reset()
	if code := h.run("config", "get"); code != 1 || !strings.Contains(h.err.String(), "fromat") {
		t.Fatalf("config get: exit %d, %q", code, h.err)
	}
	h.ok(t, "config", "path")
	h.ok(t, "--help")
}

func TestConfigSetsFlagDefaults(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "ping:\n  text: keep going\nwait:\n  timeout: 5m\noutput:\n  format: json\n")
	root := h.app.rootCommand()
	// The commands docs/reference.md says follow output.format, and two it
	// says stay text.
	for _, c := range []struct{ cmd, flag, want string }{
		{"ls", "output", "json"},
		{"where", "output", "json"},
		{"team ls", "output", "json"},
		{"session ls", "output", "json"},
		{"session show", "output", "json"},
		{"session where", "output", "json"},
		{"session du", "output", "json"},
		{"session search", "output", "json"},
		{"session triage", "output", "json"},
		{"doctor", "output", "json"},
		{"doctor env", "output", "json"},
		{"mcp ls", "output", "json"},
		{"mcp profiles", "output", "json"},
		{"logs", "output", "text"},
		{"restart", "output", "text"},
		{"restart", "timeout", (5 * time.Minute).String()},
		{"pause", "timeout", (5 * time.Minute).String()},
	} {
		cmd, _, err := root.Find(strings.Fields(c.cmd))
		if err != nil {
			t.Fatal(err)
		}
		if got := cmd.Flags().Lookup(c.flag).DefValue; got != c.want {
			t.Errorf("%s --%s defaults to %q, want %q", c.cmd, c.flag, got, c.want)
		}
	}
}

func TestConfigPingTextIsWhatPingSends(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "ping:\n  text: keep going\n")
	var f lifecycleFlags
	f.addPing(&cobra.Command{}, h.app.pingPrompt(defaultPing), false)
	f.ping = true
	if f.text() != "keep going" {
		t.Fatalf("--ping sends %q", f.text())
	}
	f.pingText = "x"
	if f.text() != "x" {
		t.Fatal("--ping-text lost to the config")
	}
}

func TestABrokenConfigLeavesShellSetupAlone(t *testing.T) {
	for _, args := range [][]string{{"init", "zsh"}, {"completion", "bash"}, {"--version"}, {"skill"}} {
		h := newHarness(t)
		h.withConfig(t, "output:\n  fromat: json\n")
		if code := h.run(args...); code != 0 {
			t.Errorf("%v: exit %d, %s", args, code, h.err)
		}
	}
}

func TestConfigDefaultsReachTheirFlags(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, `restart:
  ping: true
ls:
  all: true
  wide: true
session:
  resume:
    bg: true
  ls:
    wide: true
    since: 7d
`)
	root := h.app.rootCommand()
	for _, c := range []struct{ cmd, flag, want string }{
		{"restart", "ping", "true"},
		{"hop", "ping", "true"},
		{"resume", "ping", "true"},
		{"ls", "all", "true"},
		{"ls", "wide", "true"},
		{"session resume", "bg", "true"},
		{"session ls", "wide", "true"},
		{"session ls", "since", "7d"},
	} {
		cmd, _, err := root.Find(strings.Fields(c.cmd))
		if err != nil {
			t.Fatal(err)
		}
		if got := cmd.Flags().Lookup(c.flag).DefValue; got != c.want {
			t.Errorf("%s --%s defaults to %q, want %q", c.cmd, c.flag, got, c.want)
		}
	}
}

func TestRestartPingFromConfigAndPingFalseForOneRun(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "restart:\n  ping: true\n")
	busy := h.bg("busy", "busy")
	h.agents.snapshots = [][]claude.Session{{busy}}

	h.ok(t, "restart", "busy")
	assertCalls(t, h, "stop "+busy.JobID, "resume "+busy.SessionID+" in busy prompt="+defaultPing)

	h.world([]claude.Session{busy})
	h.ok(t, "restart", "busy", "--ping=false")
	assertCalls(t, h, "respawn "+busy.JobID)
}

func TestLsAllAndWideFromConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "ls:\n  all: true\n  wide: true\n")
	h.agents.snapshots = [][]claude.Session{{h.bg("live", "idle")}}
	h.agents.finished = []claude.Session{stopped(h.bg("finished-one", "idle"))}

	h.ok(t, "ls")
	assertContains(t, h.out.String(), "finished-one")
	assertContains(t, h.out.String(), "SHELLS")

	h.out.Reset()
	h.ok(t, "ls", "--all=false", "--wide=false")
	if out := h.out.String(); strings.Contains(out, "finished-one") || strings.Contains(out, "SHELLS") {
		t.Fatalf("the flags lost to the config:\n%s", out)
	}
}

func TestSessionLsWideAndSinceFromConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "session:\n  ls:\n    wide: true\n    since: 1d\n")
	h.transcript(t, "recent", h.folder("recent"), time.Hour)
	h.transcript(t, "old", h.folder("old"), 3*24*time.Hour)
	h.agents.snapshots = [][]claude.Session{{}}

	h.ok(t, "session", "ls")
	if out := h.out.String(); !strings.Contains(out, "BRANCH") || !strings.Contains(out, "recent") || strings.Contains(out, "old") {
		t.Fatalf("session ls:\n%s", out)
	}

	h.out.Reset()
	h.ok(t, "session", "ls", "--since", "all", "--wide=false")
	if out := h.out.String(); strings.Contains(out, "BRANCH") || !strings.Contains(out, "old") {
		t.Fatalf("session ls --since all --wide=false:\n%s", out)
	}
}

// logs.tail is where logs -f starts, and leaves bare logs to claude logs.
func TestLogsTailFromConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "logs:\n  tail: 1\n")
	s := h.bg("lead", "idle")
	h.agents.snapshots = [][]claude.Session{{s}}
	h.logLines(t, s, prompt("first"), prompt("second"))
	h.app.Sleep = func(ctx context.Context, _ time.Duration) error {
		h.interrupt()
		return ctx.Err()
	}

	h.ok(t, "logs", "lead")
	if len(h.execs) != 1 || !slices.Equal(h.execs[0], []string{"claude", "logs", s.JobID}) {
		t.Fatalf("execs %q", h.execs)
	}

	h.ok(t, "logs", "lead", "-f")
	if out := h.out.String(); strings.Contains(out, "first") || !strings.Contains(out, "second") {
		t.Fatalf("logs -f with logs.tail 1:\n%s", out)
	}

	h.out.Reset()
	h.ok(t, "logs", "lead", "-f", "-t", "2")
	assertContains(t, h.out.String(), "first")
}

func TestSessionResumeBgFromConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "session:\n  resume:\n    bg: true\n")
	gamma := h.transcript(t, "gamma", h.folder("gamma"), time.Hour)
	delta := h.transcript(t, "delta", h.folder("delta"), time.Hour)
	h.agents.snapshots = [][]claude.Session{{}}

	h.ok(t, "session", "resume", "gamma")
	assertCalls(t, h, "resume "+gamma+" in gamma prompt= name=gamma")

	h.ok(t, "session", "resume", "delta", "--bg=false")
	if len(h.execs) != 1 || !slices.Equal(h.execs[0], []string{"claude", "--resume", delta}) {
		t.Fatalf("execs %q", h.execs)
	}
}

func TestSessionGcKindsFromConfig(t *testing.T) {
	h := newHarness(t)
	h.withConfig(t, "session:\n  gc:\n    kinds: [trivial]\n")
	work := h.folder("work")
	week := 7 * 24 * time.Hour
	empty := h.sessionOf(t, "empty", work, week)
	trivial := h.sessionOf(t, "ping", work, week, prompt("ping"), reply)
	h.agents.snapshots = [][]claude.Session{{}}
	trashed := func(id string) bool {
		return slices.ContainsFunc(h.trashed, func(p string) bool { return strings.Contains(p, id) })
	}

	h.ok(t, "session", "gc")
	if !trashed(trivial) || trashed(empty) {
		t.Fatalf("session gc with kinds [trivial] trashed %q", h.trashed)
	}
	h.ok(t, "session", "gc", "--empty")
	if !trashed(empty) {
		t.Fatalf("--empty lost to the config: %q", h.trashed)
	}
}
