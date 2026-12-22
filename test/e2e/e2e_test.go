package e2e

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/uvw/claudes/test/e2e/internal/fake"
)

const restartPing = "Claude Code was restarted while you were working. Pick up where you left off."

func TestLsJSONPrintsEveryKeyInCamelCase(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "busy")
	w.tty("console")
	w.pin(alpha)
	w.jobVersion(alpha, "2.1.300")

	r := w.ok("ls", "-o", "json")

	var rows []map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
		t.Fatalf("ls -o json printed something other than a list: %v\n%s", err, r.stdout)
	}
	want := []string{"cwd", "doing", "id", "kind", "name", "outdated", "pid", "pinned", "prs", "sessionId", "shells", "startedAt", "state", "status", "subagents", "teammates", "tokens", "version"}
	for _, row := range rows {
		keys := make([]string, 0, len(row))
		for k := range row {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		if !slices.Equal(keys, want) {
			t.Fatalf("keys %q, want %q", keys, want)
		}
	}
	if len(rows) != 2 {
		t.Fatalf("%d rows", len(rows))
	}
	first := rows[0]
	if first["name"] != "alpha" || first["id"] != alpha.ID || first["sessionId"] != alpha.SessionID ||
		first["pinned"] != true || first["version"] != "2.1.300" || first["outdated"] != true ||
		first["pid"] != float64(alpha.PID) || first["startedAt"] != float64(alpha.StartedAt) {
		t.Fatalf("pinned row %v", first)
	}
	if tty := rows[1]; tty["id"] != "" || tty["kind"] != "interactive" || tty["pinned"] != false || tty["version"] != "" {
		t.Fatalf("interactive row %v", tty)
	}
}

func TestLsAndWhereMatchWordsAndPatterns(t *testing.T) {
	w := newWorld(t)
	one := w.bg("plan-one", "idle")
	w.bg("plan-two", "idle")
	w.bg("replan", "idle")
	w.bg("other", "idle")

	names := func(r result) []string {
		var rows []struct{ Name string }
		if err := json.Unmarshal([]byte(r.stdout), &rows); err != nil {
			t.Fatalf("%v\n%s", err, r.stdout)
		}
		var out []string
		for _, row := range rows {
			out = append(out, row.Name)
		}
		slices.Sort(out)
		return out
	}
	if got := names(w.ok("ls", "plan", "--json")); !slices.Equal(got, []string{"plan-one", "plan-two", "replan"}) {
		t.Fatalf("ls plan: %q", got)
	}
	if got := names(w.ok("ls", "plan*", "--json")); !slices.Equal(got, []string{"plan-one", "plan-two"}) {
		t.Fatalf("ls plan*: %q", got)
	}
	if got := names(w.ok("where", "PLAN-T*", "-o", "json")); !slices.Equal(got, []string{"plan-two"}) {
		t.Fatalf("where PLAN-T*: %q", got)
	}

	if r := w.ok("where", "plan-one"); r.stdout != one.Cwd+"\n" {
		t.Fatalf("where plan-one printed %q, want the bare directory %q", r.stdout, one.Cwd)
	}
	if r := w.ok("where", one.ID[:5]); r.stdout != one.Cwd+"\n" {
		t.Fatalf("where by id prefix printed %q", r.stdout)
	}
	r := w.ok("where", "plan*")
	if lines := strings.Split(strings.TrimSpace(r.stdout), "\n"); len(lines) != 3 || !strings.HasPrefix(lines[0], "ID") ||
		!strings.HasSuffix(lines[1], "plan-one") && !strings.HasSuffix(lines[1], "plan-two") {
		t.Fatalf("where plan* printed:\n%s", r.stdout)
	}
	r = w.ok("ls", "-o", "yaml", "other")
	assertContains(t, r.stdout, "sessionId: "+sessionID("other"))

	r = w.run("where", "nothing-like-it")
	if r.code != 2 || !strings.Contains(r.stderr, "nothing-like-it") || r.stdout != "" {
		t.Fatalf("an unmatched target: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	if r := w.run("ls", "-o", "xml"); r.code != 1 || !strings.Contains(r.stderr, "must be text, json, or yaml") {
		t.Fatalf("-o xml: exit %d, stderr %q", r.code, r.stderr)
	}
}

func TestLsIsColoredOnlyWithCLICOLORFORCEWhenStdoutIsAPipe(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "busy")

	if r := w.ok("ls"); strings.Contains(r.stdout, "\x1b") {
		t.Fatalf("ls to a pipe has colors:\n%q", r.stdout)
	}
	w.env = append(w.env, "CLICOLOR=1")
	if r := w.ok("ls"); strings.Contains(r.stdout, "\x1b") {
		t.Fatalf("ls to a pipe with CLICOLOR=1 has colors:\n%q", r.stdout)
	}
	w.env = append(w.env, "CLICOLOR_FORCE=1")
	if r := w.ok("ls"); !strings.Contains(r.stdout, "\x1b[32mbusy\x1b[m") {
		t.Fatalf("ls with CLICOLOR_FORCE=1 has no colors:\n%q", r.stdout)
	}
	w.env = append(w.env, "NO_COLOR=1")
	if r := w.ok("ls"); strings.Contains(r.stdout, "\x1b") {
		t.Fatalf("ls with NO_COLOR has colors:\n%q", r.stdout)
	}
}

func TestPinAndUnpinWriteWhatAgentViewWrites(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "idle")
	beta := w.bg("beta", "idle")
	w.tty("console")
	pins := filepath.Join(w.jobsDir(), "pins.json")

	r := w.ok("pin", "alpha", beta.SessionID)
	assertContains(t, r.stdout, "pinned alpha ("+alpha.ID+")")
	want := "[\n  \"" + alpha.ID + "\",\n  \"" + beta.ID + "\"\n]"
	if data, _ := os.ReadFile(pins); string(data) != want {
		t.Fatalf("pins.json\n got: %q\nwant: %q", data, want)
	}
	if r := w.ok("pin", "alpha"); !strings.Contains(r.stdout, "already pinned: alpha") {
		t.Fatalf("pinning again printed %q", r.stdout)
	}

	order := filepath.Join(w.jobsDir(), alpha.ID, "order")
	w.writeFile(order, "0")
	w.ok("unpin", "alpha")
	if _, err := os.Stat(order); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unpin left jobs/%s/order: %v", alpha.ID, err)
	}
	if data, _ := os.ReadFile(pins); string(data) != "[\n  \""+beta.ID+"\"\n]" {
		t.Fatalf("pins.json after unpin %q", data)
	}
	if entries, _ := os.ReadDir(w.jobsDir()); slices.ContainsFunc(entries, func(e fs.DirEntry) bool {
		return strings.Contains(e.Name(), ".lock") || strings.HasPrefix(e.Name(), "pins.json.")
	}) {
		t.Fatalf("lock or temporary file left in jobs: %v", entries)
	}

	if r := w.run("pin", "console"); r.code != 4 || !strings.Contains(r.stderr, "only background sessions can be pinned") {
		t.Fatalf("pinning an interactive session: exit %d, stderr %q", r.code, r.stderr)
	}
	if len(w.actions()) != 0 {
		t.Fatalf("pin called claude: %q", argsOf(w.actions()))
	}
}

func TestRestartRespawnsByJobID(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "idle")
	beta := w.bg("beta", "idle")

	r := w.ok("restart", beta.SessionID[:8])

	assertContains(t, r.stdout, "restarted  beta")
	assertArgs(t, w.actions(), []string{"respawn", beta.ID})
	if s := w.state()["beta"]; s.PID == beta.PID || s.PID == 0 {
		t.Fatalf("beta pid %d after respawn", s.PID)
	}
}

func TestRestartPingStopsAndResumesInTheSessionsFolder(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "busy")
	// Quotes, a backslash before a quote, and shell operators must reach
	// claude as one argument, unchanged.
	prompt := `carry on: "quoted" \"escaped\" it's $HOME & | ; %PATH% \`

	r := w.ok("restart", "alpha", "--ping-text", prompt)

	assertContains(t, r.stdout, "restarted  alpha and pinged")
	got := w.actions()
	assertArgs(t, got, []string{"stop", alpha.ID}, []string{"--bg", "--resume", alpha.SessionID, prompt})
	assertIn(t, got[1], alpha.Cwd)
	if s := w.state()["alpha"]; s.PID == 0 {
		t.Fatal("alpha is not running after restart --ping")
	}
	if _, err := os.Stat(w.parkPath()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("park file left after a resume that worked: %v", err)
	}
}

func TestBulkRestartLeavesPinnedAndInteractiveAloneAndDoesItsOwnSessionLast(t *testing.T) {
	w := newWorld(t)
	host := w.bg("host", "busy")
	alpha := w.bg("alpha", "busy")
	beta := w.bg("beta", "idle")
	gamma := w.bg("gamma", "busy")
	console := w.tty("console")
	w.finished("old", "done", time.Hour)
	w.pin(gamma)
	w.env = append(w.env, "CLAUDE_CODE_SESSION_ID="+host.SessionID)

	r := w.ok("restart", "--ping")

	got := w.actions()
	if len(got) == 0 || !slices.Equal(got[len(got)-1].Args, []string{"respawn", host.ID}) {
		t.Fatalf("the host was not restarted last: %q", argsOf(got))
	}
	assertArgsBySession(t, got[:len(got)-1],
		[][]string{{"stop", alpha.ID}, {"--bg", "--resume", alpha.SessionID, restartPing}},
		[][]string{{"respawn", beta.ID}},
	)
	assertIn(t, callOf(t, got, "--bg", "--resume", alpha.SessionID, restartPing), alpha.Cwd)
	assertContains(t, r.stdout, "Pinned, not restarted: gamma")
	assertContains(t, r.stdout, "# console")
	assertContains(t, r.stdout, "--resume "+console.SessionID)
	if !strings.HasSuffix(strings.TrimSpace(r.stdout), "Restarting this session (host) last. Output ends here.") {
		t.Fatalf("the host was not last:\n%s", r.stdout)
	}
}

func TestRestartDryRunChangesNothing(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "busy")

	r := w.ok("restart", "-n", "--ping")

	assertContains(t, r.stdout, "will be pinged")
	assertContains(t, r.stdout, "Dry run: nothing was changed.")
	if len(w.actions()) != 0 {
		t.Fatalf("dry run called %q", argsOf(w.actions()))
	}
}

func TestPauseThenResumeRoundTripsThroughTheParkFile(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "busy")
	beta := w.bg("beta", "idle")
	gamma := w.bg("gamma", "idle")
	w.pin(gamma)

	r := w.ok("pause")

	assertContains(t, r.stdout, "Parked 2 session(s) in "+w.parkPath())
	assertArgsBySession(t, w.actions(), [][]string{{"stop", alpha.ID}}, [][]string{{"stop", beta.ID}})
	var parked struct {
		Version  int
		Sessions []struct {
			SessionID string `json:"session_id"`
			JobID     string `json:"job_id"`
			Cwd       string
			WasBusy   bool `json:"was_busy"`
		}
	}
	data, err := os.ReadFile(w.parkPath())
	if err != nil {
		t.Fatalf("no park file under XDG_STATE_HOME: %v", err)
	}
	if err := json.Unmarshal(data, &parked); err != nil || parked.Version != 1 || len(parked.Sessions) != 2 {
		t.Fatalf("park file %s, err %v", data, err)
	}
	if p := parked.Sessions[0]; p.SessionID != alpha.SessionID || p.JobID != alpha.ID || p.Cwd != alpha.Cwd || !p.WasBusy {
		t.Fatalf("alpha parked as %+v", p)
	}
	if p := parked.Sessions[1]; p.SessionID != beta.SessionID || p.WasBusy {
		t.Fatalf("beta parked as %+v", p)
	}
	st := w.state()
	if st["alpha"].PID != 0 || st["beta"].PID != 0 || st["gamma"].PID == 0 {
		t.Fatalf("after pause: %+v", st)
	}

	w.resetCalls()
	r = w.ok("resume", "--ping")

	assertContains(t, r.stdout, "resumed    alpha and pinged")
	assertContains(t, r.stdout, "resumed    beta")
	got := w.actions()
	assertArgsBySession(t, got,
		[][]string{{"--bg", "--resume", alpha.SessionID, restartPing}},
		[][]string{{"--bg", "--resume", beta.SessionID}},
	)
	assertIn(t, callOf(t, got, "--bg", "--resume", alpha.SessionID, restartPing), alpha.Cwd)
	assertIn(t, callOf(t, got, "--bg", "--resume", beta.SessionID), beta.Cwd)
	if _, err := os.Stat(w.parkPath()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("park file left after everything resumed: %v", err)
	}
	if st := w.state(); st["alpha"].PID == 0 || st["beta"].PID == 0 {
		t.Fatalf("after resume: %+v", st)
	}
	if r := w.ok("resume"); !strings.Contains(r.stdout, "Nothing is parked.") {
		t.Fatalf("second resume printed %q", r.stdout)
	}
}

func TestStopTakesTheJobIDAndRefusesWhatIsNotRunning(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "idle")
	w.finished("old", "stopped", time.Hour)

	r := w.ok("stop", alpha.SessionID)

	assertContains(t, r.stdout, "stopped    alpha")
	assertArgs(t, w.actions(), []string{"stop", alpha.ID})
	if s := w.state()["alpha"]; s.PID != 0 || s.State != "stopped" {
		t.Fatalf("alpha after stop: %+v", s)
	}

	w.resetCalls()
	for _, target := range []string{"alpha", "old"} {
		r := w.run("stop", target)
		if r.code != 4 || !strings.Contains(r.stderr, "is not running") {
			t.Fatalf("stop %s: exit %d, stderr %q", target, r.code, r.stderr)
		}
	}
	if r := w.run("stop", "nobody"); r.code != 2 {
		t.Fatalf("stop nobody: exit %d", r.code)
	}
	if len(w.actions()) != 0 {
		t.Fatalf("refused stops called %q", argsOf(w.actions()))
	}
}

func TestGCRemovesOnlyOldUnpinnedFinishedSessions(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "idle")
	old := w.finished("old", "done", 30*24*time.Hour)
	failed := w.finished("crashed", "failed", 10*24*time.Hour)
	kept := w.finished("kept", "done", 30*24*time.Hour)
	w.finished("fresh", "stopped", time.Hour)
	// Started long ago, but its state.json changed today.
	touched := w.finished("touched", "done", 30*24*time.Hour)
	w.jobVersion(touched, "2.1.325")
	w.pin(kept)

	r := w.ok("gc", "--dry-run")
	assertContains(t, r.stdout, "Removing 2 session(s):")
	assertContains(t, r.stdout, "Dry run: nothing was changed.")
	if len(w.actions()) != 0 {
		t.Fatalf("gc --dry-run called %q", argsOf(w.actions()))
	}

	r = w.ok("gc")
	assertArgs(t, w.actions(), []string{"rm", old.ID}, []string{"rm", failed.ID})
	st := w.state()
	for _, name := range []string{"old", "crashed"} {
		if _, ok := st[name]; ok {
			t.Fatalf("%s still listed after gc", name)
		}
	}
	for _, name := range []string{"alpha", "kept", "fresh", "touched"} {
		if _, ok := st[name]; !ok {
			t.Fatalf("gc removed %s", name)
		}
	}
	if r := w.ok("gc"); !strings.Contains(r.stdout, "Nothing to clean up.") {
		t.Fatalf("second gc printed %q", r.stdout)
	}
}

func TestPassThroughReturnsClaudesExitCode(t *testing.T) {
	w := newWorld(t)
	w.agentsExit = 3

	r := w.run("--some-agents-flag", "two words")

	if r.code != 3 {
		t.Fatalf("exit %d, want 3; stderr %q", r.code, r.stderr)
	}
	if r.stdout != "agents --some-agents-flag two words\n" {
		t.Fatalf("stdout %q", r.stdout)
	}
	assertArgs(t, w.calls(), []string{"agents", "--some-agents-flag", "two words"})

	w.resetCalls()
	w.run()
	assertArgs(t, w.calls(), []string{"agents"})
}

func TestClaudesOwnFlagsDoNotPassThrough(t *testing.T) {
	w := newWorld(t)
	if r := w.ok("--version"); !strings.HasPrefix(r.stdout, "claudes version ") {
		t.Fatalf("--version printed %q", r.stdout)
	}
	if r := w.ok("--help"); !strings.Contains(r.stdout, "Claudes closes gaps in Claude Code") {
		t.Fatalf("--help printed %q", r.stdout)
	}
	if len(w.calls()) != 0 {
		t.Fatalf("called claude: %q", argsOf(w.calls()))
	}
}

func TestClaudeRunsWithoutTheSessionsOwnVariables(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "busy")
	w.env = append(w.env, "CLAUDECODE=1", "CLAUDE_JOB_DIR="+filepath.Join(w.jobsDir(), "ff78d735"))

	w.ok("ls")
	w.ok("restart", "alpha", "--ping")
	w.run("--some-agents-flag")

	calls := w.calls()
	if len(calls) < 5 || calls[len(calls)-1].Args[0] != "agents" {
		t.Fatalf("calls %q", argsOf(calls))
	}
	for _, c := range calls {
		if c.ClaudeCode || c.ClaudeJobDir {
			t.Fatalf("%q ran with CLAUDECODE=%v CLAUDE_JOB_DIR=%v", c.Args, c.ClaudeCode, c.ClaudeJobDir)
		}
	}
}

func TestSkillPrintsAndInstalls(t *testing.T) {
	w := newWorld(t)
	want, err := os.ReadFile(filepath.Join("..", "..", "skills", "claudes", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}

	if r := w.ok("skill"); r.stdout != string(want) {
		t.Fatalf("claudes skill printed something other than skills/claudes/SKILL.md")
	}

	r := w.ok("skill", "--install")
	path := filepath.Join(w.claudeDir, "skills", "claudes", "SKILL.md")
	assertContains(t, r.stdout, "Installed the Claudes skill at "+path)
	if got, _ := os.ReadFile(path); string(got) != string(want) {
		t.Fatalf("installed skill differs")
	}

	dir := filepath.Join(w.root, "agents", "skills")
	w.writeFile(filepath.Join(dir, "claudes", "SKILL.md"), "an older copy")
	w.ok("skill", "--dir", dir)
	if got, _ := os.ReadFile(filepath.Join(dir, "claudes", "SKILL.md")); string(got) != string(want) {
		t.Fatalf("--dir did not replace the older copy")
	}
	if len(w.calls()) != 0 {
		t.Fatalf("skill called claude: %q", argsOf(w.calls()))
	}
}

func TestCompleteStopOffersOnlyRunningSessions(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "idle")
	w.tty("console")
	w.finished("old", "stopped", time.Hour)

	r := w.ok("__complete", "stop", "")

	var names []string
	for _, line := range strings.Split(strings.TrimSpace(r.stdout), "\n") {
		if strings.HasPrefix(line, ":") {
			continue
		}
		name, _, _ := strings.Cut(line, "\t")
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"alpha", "console"}) {
		t.Fatalf("completions %q from:\n%s", names, r.stdout)
	}
	if r.stderr != "" {
		t.Fatalf("completion wrote to stderr: %q", r.stderr)
	}
}

func TestAPromptThatLooksLikeAnOptionIsRefusedBeforeClaudeRuns(t *testing.T) {
	w := newWorld(t)
	w.bg("alpha", "busy")
	w.finished("old", "stopped", time.Hour)

	for _, args := range [][]string{
		{"restart", "alpha", "--ping-text=--dangerously-skip-permissions"},
		{"resume", "old", "--ping-text=-p"},
		{"ping", "old", "-m", "--help"},
	} {
		r := w.run(args...)
		if r.code != 1 || !strings.Contains(r.stderr, "claude would read it as an option") {
			t.Fatalf("%q: exit %d, stderr %q", args, r.code, r.stderr)
		}
	}
	if len(w.calls()) != 0 {
		t.Fatalf("claude ran: %q", argsOf(w.calls()))
	}
}

func TestPingResumesAStoppedSessionWithThePrompt(t *testing.T) {
	w := newWorld(t)
	old := w.finished("old", "stopped", time.Hour)

	r := w.ok("ping", "old")

	assertContains(t, r.stdout, "pinged     old")
	got := w.actions()
	assertArgs(t, got, []string{"--bg", "--resume", old.SessionID, "Pick up where you left off."})
	assertIn(t, got[0], old.Cwd)
}

func TestLogsHandsOffByJobID(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "idle")
	w.tty("console")

	r := w.ok("logs", "alpha")

	if r.stdout != "logs of alpha\n" {
		t.Fatalf("stdout %q", r.stdout)
	}
	assertArgs(t, w.actions(), []string{"logs", alpha.ID})
	if r := w.run("attach", "console"); r.code != 4 || !strings.Contains(r.stderr, "is an interactive session") {
		t.Fatalf("attach console: exit %d, stderr %q", r.code, r.stderr)
	}
}

func TestAFailureFromClaudeIsReportedWithWhatItPrinted(t *testing.T) {
	w := newWorld(t)
	alpha := w.bg("alpha", "idle")
	w.failures = map[string]string{"respawn": "the job is wedged"}

	r := w.run("restart", "alpha")

	if r.code != 3 {
		t.Fatalf("exit %d", r.code)
	}
	assertContains(t, r.stderr, "1 session(s) need attention:")
	assertContains(t, r.stderr, "alpha: claude respawn "+alpha.ID+" failed: the job is wedged")
}

func TestAFailedListIsAnError(t *testing.T) {
	w := newWorld(t)
	w.failures = map[string]string{"agents": "not logged in"}

	r := w.run("ls")

	if r.code != 1 || r.stderr != "claudes: claude agents --json failed: not logged in\n" {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
}

func TestARelativeConfigDirStopsEveryCommand(t *testing.T) {
	w := newWorld(t)
	w.env = append(w.env, "CLAUDE_CONFIG_DIR=relative")

	r := w.run("ls")

	if r.code != 1 || !strings.Contains(r.stderr, "CLAUDE_CONFIG_DIR must be an absolute path") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if len(w.calls()) != 0 {
		t.Fatalf("claude ran: %q", argsOf(w.calls()))
	}
}

func TestConfigSetChangesWhatPingSends(t *testing.T) {
	w := newWorld(t)
	old := w.finished("old", "stopped", time.Hour)

	w.ok("config", "set", "ping.text", "keep going")
	w.ok("ping", "old")

	if _, err := os.Stat(filepath.Join(w.configHome(), "claudes", "config.yaml")); err != nil {
		t.Fatalf("config.yaml is not under XDG_CONFIG_HOME: %v", err)
	}
	assertArgs(t, w.actions(), []string{"--bg", "--resume", old.SessionID, "keep going"})
}

func TestABrokenConfigStopsEveryCommandButConfig(t *testing.T) {
	w := newWorld(t)
	w.writeFile(filepath.Join(w.configHome(), "claudes", "config.yaml"), "wait:\n  timeout: soon\n")

	r := w.run("ls")

	if r.code != 1 || !strings.Contains(r.stderr, "claudes config edit") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	if len(w.calls()) != 0 {
		t.Fatalf("claude ran: %q", argsOf(w.calls()))
	}
	w.ok("config", "set", "wait.timeout", "10m")
	w.ok("ls")
}

func TestDoctorCLIOnlyChecksTheRealCommandLine(t *testing.T) {
	w := newWorld(t)

	r := w.ok("doctor", "--cli-only", "--strict")

	assertContains(t, r.stdout, "every command and flag Claudes looks for is there")
	if got := argsOf(w.calls()); len(got) != 3 {
		t.Fatalf("calls %q, want --version, --help, and agents --help", got)
	}
}

func TestSessionResumeHandsOffInTheSessionsFolder(t *testing.T) {
	w := newWorld(t)
	dir := w.folder("plan")
	id := "5b8eecd0-75b4-442d-ac37-89f634538cb7"
	w.transcript(dir, id,
		map[string]string{"type": "user", "sessionId": id, "cwd": dir},
		map[string]string{"type": "custom-title", "customTitle": "the plan", "sessionId": id},
	)

	r := w.ok("session", "where", "--one", "the plan")
	if strings.TrimSpace(r.stdout) != dir {
		t.Fatalf("where printed %q", r.stdout)
	}
	r = w.ok("session", "resume", "the plan", "keep going")

	assertContains(t, r.stdout, "resumed "+id+" here")
	got := w.actions()
	assertArgs(t, got, []string{"--resume", id, "keep going"})
	assertIn(t, got[0], dir)
}

func TestSessionMvCarriesAStoppedJobsOptionsToTheNewDirectory(t *testing.T) {
	w := newWorld(t)
	s := w.finished("plan", "stopped", time.Hour)
	w.writeFile(filepath.Join(w.jobsDir(), s.ID, "state.json"),
		`{"sessionId":"`+s.SessionID+`","respawnFlags":["--model","m","--permission-mode","plan"]}`)
	w.transcript(s.Cwd, s.SessionID,
		map[string]string{"type": "user", "sessionId": s.SessionID, "cwd": s.Cwd},
		map[string]string{"type": "custom-title", "customTitle": "plan", "sessionId": s.SessionID},
	)
	to := w.folder("new home")

	r := w.ok("session", "mv", "--rm", "plan", to)
	assertContains(t, r.stdout, "removed its stopped background job "+s.ID)
	assertArgs(t, w.actions(), []string{"rm", s.ID})
	if _, err := os.Stat(filepath.Join(w.jobsDir(), s.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the job's directory is still there: %v", err)
	}

	w.resetCalls()
	w.ok("session", "resume", "--bg", "plan")
	got := w.actions()
	assertArgs(t, got, []string{"--bg", "--name=plan", "--model", "m", "--permission-mode", "plan", "--resume", s.SessionID})
	assertIn(t, got[0], to)
	if job := w.state()["plan"]; job.ID != s.SessionID[:8] || job.PID == 0 {
		t.Fatalf("new job %+v", job)
	}

	// The new job saved --name with its options, and the next new job gets
	// it once.
	w.ok("stop", "plan")
	next := w.folder("next home")
	w.ok("session", "mv", "--rm", "plan", next)
	w.resetCalls()
	w.ok("session", "resume", "--bg", "plan")
	got = w.actions()
	assertArgs(t, got, []string{"--bg", "--name=plan", "--model", "m", "--permission-mode", "plan", "--resume", s.SessionID})
	assertIn(t, got[0], next)
}

func TestSessionExportAndImportCarryASessionToAnotherMachine(t *testing.T) {
	old := newWorld(t)
	dir := old.folder("api")
	id := "6c2f0b1e-8d4a-4f3e-9b7a-2e5d1c0f4a93"
	notes := filepath.Join(old.home, "notes.md")
	old.writeFile(filepath.Join(old.claudeDir, "projects", folderName(dir), id+".jsonl"), strings.Join([]string{
		`{"type":"user","sessionId":"` + id + `","cwd":` + quote(dir) + `}`,
		`{"type":"custom-title","customTitle":"api","sessionId":"` + id + `"}`,
		`{"type":"assistant","cwd":` + quote(dir) + `,"message":{"content":[{"type":"tool_use","name":"Read","input":{"file_path":` + quote(notes) + `}}]}}`,
	}, "\n")+"\n")
	archive := filepath.Join(old.root, "api.claudes.zip")

	r := old.ok("session", "export", "--handoff", "api", "-o", archive)
	assertContains(t, r.stderr, "secrets included")
	got := old.actions()
	if len(got) != 1 || !slices.Equal(got[0].Args[:5], []string{"--print", "--resume", id, "--fork-session", "--no-session-persistence"}) {
		t.Fatalf("calls %q", argsOf(got))
	}
	assertIn(t, got[0], dir)

	here := newWorld(t)
	to := here.folder("api here")
	here.ok("session", "import", "--resume", archive, "--to", to)
	got = here.actions()
	if len(got) != 1 || len(got[0].Args) != 3 || got[0].Args[0] != "--resume" || got[0].Args[1] != id {
		t.Fatalf("calls %q", argsOf(got))
	}
	assertIn(t, got[0], to)
	assertContains(t, got[0].Args[2], "Finish what "+id+" started.")
	real, err := filepath.EvalSymlinks(to)
	if err != nil {
		t.Fatal(err)
	}
	text := mustRead(t, filepath.Join(here.claudeDir, "projects", folderName(real), id+".jsonl"))
	assertContains(t, text, `"cwd":`+quote(real))
	assertContains(t, text, `"file_path":`+quote(filepath.Join(here.home, "notes.md")))
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// folderName is how Claude Code names a working directory's project directory.
func folderName(dir string) string {
	return strings.Map(func(r rune) rune {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return r
		}
		return '-'
	}, dir)
}

// writeTeam writes the team config Claude Code keeps for a lead, with its
// teammates, and a task list.
func (w *world) writeTeam(lead fake.Session, teammates ...string) (team, tasks string) {
	w.t.Helper()
	name := "session-" + lead.SessionID[:8]
	members := []map[string]string{{"name": "team-lead", "agentType": "team-lead", "cwd": lead.Cwd}}
	for _, m := range teammates {
		members = append(members, map[string]string{"name": m, "agentType": "general-purpose", "cwd": lead.Cwd})
	}
	config, err := json.Marshal(map[string]any{"name": name, "leadSessionId": lead.SessionID, "members": members})
	if err != nil {
		w.t.Fatal(err)
	}
	team = filepath.Join(w.claudeDir, "teams", name)
	tasks = filepath.Join(w.claudeDir, "tasks", name)
	for path, data := range map[string]string{
		filepath.Join(team, "config.json"): string(config),
		filepath.Join(tasks, "1.json"):     `{"id":"1","subject":"write tests","status":"in_progress","owner":"tester"}`,
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			w.t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			w.t.Fatal(err)
		}
	}
	return team, tasks
}

func TestTeamLsAndGCTeams(t *testing.T) {
	w := newWorld(t)
	lead := w.bg("lead", "busy")
	gone := w.finished("gone", "done", 30*24*time.Hour)
	w.writeTeam(lead, "tester")
	oldTeam, oldTasks := w.writeTeam(gone)
	month := time.Now().Add(-30 * 24 * time.Hour)
	for _, p := range []string{filepath.Join(oldTeam, "config.json"), oldTeam, filepath.Join(oldTasks, "1.json"), oldTasks} {
		if err := os.Chtimes(p, month, month); err != nil {
			t.Fatal(err)
		}
	}

	r := w.ok("team", "ls")
	assertContains(t, r.stdout, "tester")
	assertContains(t, r.stdout, "0/1 done, working: tester")
	if strings.Contains(r.stdout, "gone") {
		t.Fatalf("team ls listed a team whose lead no longer runs:\n%s", r.stdout)
	}

	r = w.ok("gc", "--teams", "--dry-run")
	assertContains(t, r.stdout, "Dry run: nothing was changed.")
	if _, err := os.Stat(oldTeam); err != nil {
		t.Fatalf("a dry run removed %s: %v", oldTeam, err)
	}
	w.ok("gc", "--teams")
	for _, p := range []string{oldTeam, oldTasks} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("gc --teams kept %s", p)
		}
	}
	if r := w.ok("team", "ls"); !strings.Contains(r.stdout, "tester") {
		t.Fatalf("gc --teams touched the running lead's team:\n%s", r.stdout)
	}
}

// A session of another account is reached only with that account's
// CLAUDE_CONFIG_DIR, and the one claudes runs as with its own.
func TestEachCallRunsWithTheSessionsAccount(t *testing.T) {
	w := newWorld(t)
	work := filepath.Join(w.root, "work-claude")
	if err := os.MkdirAll(filepath.Join(work, "jobs"), 0o755); err != nil {
		t.Fatal(err)
	}
	w.writeFile(filepath.Join(w.configHome(), "claudes", "config.yaml"), "accounts:\n  dirs:\n    work: '"+work+"'\n")
	alpha := w.bg("alpha", "idle")
	beta := w.bg("beta", "busy")
	w.sessions[1].ConfigDir = work

	r := w.ok("ls")
	assertContains(t, r.stdout, "ACCOUNT")
	w.resetCalls()
	w.ok("restart", "--ping")

	got := w.actions()
	assertArgsBySession(t, got,
		[][]string{{"respawn", alpha.ID}},
		[][]string{{"stop", beta.ID}, {"--bg", "--resume", beta.SessionID, restartPing}},
	)
	for _, c := range []struct {
		args []string
		dir  string
	}{
		{[]string{"respawn", alpha.ID}, w.claudeDir},
		{[]string{"stop", beta.ID}, work},
		{[]string{"--bg", "--resume", beta.SessionID, restartPing}, work},
	} {
		if got := callOf(t, got, c.args...); got.ConfigDir != c.dir {
			t.Errorf("%q ran with CLAUDE_CONFIG_DIR=%q, want %q", got.Args, got.ConfigDir, c.dir)
		}
	}
	for _, c := range w.calls() {
		if c.Args[0] == "agents" && c.ConfigDir != w.claudeDir && c.ConfigDir != work {
			t.Errorf("listed with CLAUDE_CONFIG_DIR=%q", c.ConfigDir)
		}
	}
}

// hop stops a session under its own account, starts a job for it under the
// new one with the old job's name and options and the setting that keeps it
// from asking about its new account, and removes the old job.
func TestHopMovesASessionToAnotherAccount(t *testing.T) {
	w := newWorld(t)
	work := filepath.Join(w.root, "work-claude")
	if err := os.MkdirAll(filepath.Join(work, "jobs"), 0o755); err != nil {
		t.Fatal(err)
	}
	w.writeFile(filepath.Join(w.configHome(), "claudes", "config.yaml"), "accounts:\n  dirs:\n    work: '"+work+"'\n")
	alpha := w.bg("alpha", "idle")
	w.pin(alpha)
	w.writeFile(filepath.Join(w.jobsDir(), alpha.ID, "state.json"),
		`{"sessionId":"`+alpha.SessionID+`","respawnFlags":["--model","m"]}`)
	w.writeFile(filepath.Join(work, "projects", folderName(alpha.Cwd), alpha.SessionID+".jsonl"),
		`{"type":"user","sessionId":"`+alpha.SessionID+`"}`+"\n")

	w.ok("hop", "alpha", "work")

	got := w.actions()
	resume := []string{"--bg", "--name=alpha", "--model", "m",
		"--settings", `{"env":{"CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"}}`, "--resume", alpha.SessionID}
	assertArgs(t, got, []string{"stop", alpha.ID}, resume, []string{"rm", alpha.ID})
	for _, c := range []struct {
		args []string
		dir  string
	}{
		{[]string{"stop", alpha.ID}, w.claudeDir},
		{resume, work},
		{[]string{"rm", alpha.ID}, w.claudeDir},
	} {
		if got := callOf(t, got, c.args...); got.ConfigDir != c.dir {
			t.Errorf("%q ran with CLAUDE_CONFIG_DIR=%q, want %q", got.Args, got.ConfigDir, c.dir)
		}
	}
	assertIn(t, callOf(t, got, resume...), alpha.Cwd)
	if job := w.state()["alpha"]; job.ID != alpha.SessionID[:8] || job.PID == 0 || job.ConfigDir != work {
		t.Fatalf("moved job %+v", job)
	}
	pins, err := os.ReadFile(filepath.Join(work, "jobs", "pins.json"))
	if err != nil || !strings.Contains(string(pins), alpha.SessionID[:8]) {
		t.Fatalf("pins under work %s, err %v", pins, err)
	}
	if _, err := os.Stat(filepath.Join(w.jobsDir(), alpha.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the old job's directory is still there: %v", err)
	}
}

// claudes lists every account at once, so the fake must take calls that
// overlap, as Claude Code does: each list sees a whole state file, and no stop
// is lost to another call's write.
func TestTheFakeTakesCallsAtOnce(t *testing.T) {
	w := newWorld(t)
	var ids []string
	for i := range 32 {
		ids = append(ids, w.bg(fmt.Sprintf("s%02d", i), "idle").ID)
	}
	w.start()
	var calls [][]string
	for _, id := range ids {
		calls = append(calls, []string{"stop", id}, []string{"agents", "--json", "--all"})
	}
	errs := make([]error, len(calls))
	var wg sync.WaitGroup
	for i, args := range calls {
		wg.Go(func() {
			cmd := exec.CommandContext(t.Context(), filepath.Join(binDir, "claude"+exe()), args...)
			cmd.Env = w.environ()
			if out, err := cmd.CombinedOutput(); err != nil {
				errs[i] = fmt.Errorf("claude %q: %w\n%s", args, err, out)
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	for name, s := range w.state() {
		if s.PID != 0 {
			t.Errorf("%s still runs after its stop", name)
		}
	}
	if got := len(w.calls()); got != len(calls) {
		t.Errorf("the log holds %d calls, want %d", got, len(calls))
	}
}
