package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/park"
	"github.com/uvw/claudes/internal/shell"
	"github.com/uvw/claudes/internal/transcripts"
)

// noDialog is the setting a move adds so the session does not stop to ask
// about its new account.
const noDialog = `--settings {"env":{"CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"}}`

// movable gives s what a move reads: its job's saved options under from, and
// its transcript in to's projects directory.
func (h *harness) movable(t *testing.T, s claude.Session, from, to *account, options ...string) {
	t.Helper()
	if s.JobID != "" {
		flags, _ := json.Marshal(append([]string{}, options...))
		writeFile(t, filepath.Join(from.Jobs.Dir, s.JobID, "state.json"),
			fmt.Sprintf(`{"sessionId":%q,"cwd":%q,"respawnFlags":%s}`, s.SessionID, s.Cwd, flags))
	}
	writeFile(t, filepath.Join(to.Dir, "projects", transcripts.Folder(s.Cwd), s.SessionID+".jsonl"),
		fmt.Sprintf(`{"type":"user","sessionId":%q,"cwd":%q}`+"\n", s.SessionID, s.Cwd))
}

func TestAMoveStopsHereResumesThereRepinsAndRemovesTheOldJobLast(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	alpha := h.bg("alpha", "busy")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	h.pin(t, alpha)
	h.movable(t, alpha, own, acct, "--model", "opus")
	newJob := claude.ShortID(alpha.SessionID)
	h.agents.beforeRemove = func(string) {
		if len(work.calls) != 1 {
			t.Error("the old job was removed before the session resumed under work")
		}
		if pins, _ := acct.Jobs.PinSet(); !pins[newJob] {
			t.Error("the old job was removed before the new one was pinned")
		}
	}

	h.ok(t, "restart", "alpha", "--to", "work", "--ping")

	assertCalls(t, h, "stop "+alpha.JobID, "rm "+alpha.JobID)
	assertOtherCalls(t, work, "resume "+alpha.SessionID+" in alpha prompt="+defaultPing+" name=alpha options=--model opus "+noDialog)
	assertContains(t, h.out.String(), "moved      alpha and pinged")
	if entries := parked(t, h); len(entries) != 0 {
		t.Fatalf("still parked: %+v", entries)
	}
}

func TestAMoveReportsAnOldJobClaudeRmKept(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, _ := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	h.movable(t, alpha, own, acct)
	h.agents.rmKeeps = map[string]string{alpha.JobID: "pass --discard-unpushed abc@w1"}

	h.fails(t, "restart", "alpha", "--to", "work")

	assertContains(t, h.out.String()+h.err.String(), "claude rm left it listed: pass --discard-unpushed abc@w1")
	if entries := parked(t, h); len(entries) != 1 || entries[0].Move == nil {
		t.Fatalf("the move is not kept for claudes resume: %+v", entries)
	}
}

func TestAMoveIntoClaudesOwnAccountRemovesTheJobUnderTheOther(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	beta := h.bg("beta", "idle")
	beta.ConfigDir = acct.ConfigDir
	work.snapshots = [][]claude.Session{{beta}}
	h.movable(t, beta, acct, h.app.Accounts[0])

	h.ok(t, "hop", "beta", "~/.claude")

	assertOtherCalls(t, work, "stop "+beta.JobID, "rm "+beta.JobID)
	assertCalls(t, h, "resume "+beta.SessionID+" in beta prompt= name=beta options="+noDialog)
}

func TestAFailedResumeLeavesTheSessionParkedAndItsOldJob(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	h.pin(t, alpha)
	h.movable(t, alpha, own, acct, "--model", "opus")
	resume := "resume " + alpha.SessionID + " in alpha prompt= name=alpha options=--model opus " + noDialog
	work.failures = map[string]string{resume: "boom"}

	h.fails(t, "hop", "alpha", "work")

	assertCalls(t, h, "stop "+alpha.JobID)
	assertContains(t, h.err.String(), "Still parked: run claudes resume "+alpha.JobID)
	entries := parked(t, h)
	if len(entries) != 1 {
		t.Fatalf("parked %+v", entries)
	}
	e := entries[0]
	if e.AccountDir != acct.Dir || e.JobID != alpha.JobID || e.Move == nil || e.Move.FromDir != h.root ||
		!slices.Equal(e.Move.Options, append([]string{"--model", "opus"}, strings.Fields(noDialog)...)) || !e.Move.Pinned {
		t.Fatalf("parked %+v, move %+v", e, e.Move)
	}

	// claudes resume finishes the move under work.
	work.failures, h.agents.calls, work.calls = nil, nil, nil
	h.ok(t, "resume")

	assertOtherCalls(t, work, resume)
	assertCalls(t, h, "rm "+alpha.JobID)
	if pins, _ := acct.Jobs.PinSet(); !pins[claude.ShortID(alpha.SessionID)] {
		t.Fatalf("not pinned under work: %v", pins)
	}
	if entries := parked(t, h); len(entries) != 0 {
		t.Fatalf("still parked: %+v", entries)
	}
}

// A move whose resume came up late finishes when resume finds the session
// running under the new account.
func TestResumeFinishesAMoveThatLandedLate(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.finished = []claude.Session{stopped(alpha)}
	landed := alpha
	landed.JobID = claude.ShortID(alpha.SessionID)
	work.snapshots = [][]claude.Session{{landed}}
	e := park.FromSession(alpha, false, "")
	e.Account, e.AccountDir = "work", acct.Dir
	e.Move = &park.Move{FromDir: h.root, Name: "alpha"}
	if err := h.app.Park.Save([]park.Entry{e}); err != nil {
		t.Fatal(err)
	}

	h.ok(t, "resume")

	assertCalls(t, h, "rm "+alpha.JobID)
	assertOtherCalls(t, work)
	assertContains(t, h.out.String(), "Already running under account work, so its move finishes now: alpha")
	if entries := parked(t, h); len(entries) != 0 {
		t.Fatalf("still parked: %+v", entries)
	}
}

// One resumed by hand under its old account has left the move, so its job
// there stays.
func TestResumeKeepsTheOldJobOfASessionBackInItsOldAccount(t *testing.T) {
	h := newHarness(t)
	acct, _ := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	e := park.FromSession(alpha, false, "")
	e.Account, e.AccountDir = "work", acct.Dir
	e.Move = &park.Move{FromDir: h.root}
	if err := h.app.Park.Save([]park.Entry{e}); err != nil {
		t.Fatal(err)
	}

	h.ok(t, "resume")

	assertCalls(t, h)
	if entries := parked(t, h); len(entries) != 0 {
		t.Fatalf("still parked: %+v", entries)
	}
}

func TestAMoveSkipsASessionAlreadyThere(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	alpha, beta := h.bg("alpha", "idle"), h.bg("beta", "idle")
	beta.ConfigDir = acct.ConfigDir
	h.agents.snapshots = [][]claude.Session{{alpha}}
	work.snapshots = [][]claude.Session{{beta}}
	h.movable(t, alpha, own, acct)

	h.ok(t, "hop", "alpha", "beta", "work")

	assertCalls(t, h, "stop "+alpha.JobID, "rm "+alpha.JobID)
	assertOtherCalls(t, work, "resume "+alpha.SessionID+" in alpha prompt= name=alpha options="+noDialog)
	assertContains(t, h.out.String(), "Already in account work, left as they are: beta")

	h.out.Reset()
	h.agents.calls, work.calls = nil, nil
	h.ok(t, "hop", "beta", "work")
	assertCalls(t, h)
	assertOtherCalls(t, work)
	assertContains(t, h.out.String(), "Already in account work")
}

func TestAMoveRefusesASessionTheNewAccountCannotResume(t *testing.T) {
	h := newHarness(t)
	h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}

	h.exits(t, exitRefused, "hop", "alpha", "work")

	assertContains(t, h.err.String(), "claude there would not find its transcript")
	assertCalls(t, h)
}

func TestAMoveRefusesAJobWithoutSavedOptionsUnlessForced(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	writeFile(t, filepath.Join(acct.Dir, "projects", transcripts.Folder(alpha.Cwd), alpha.SessionID+".jsonl"), "{}\n")

	h.exits(t, exitRefused, "hop", "alpha", "work")
	assertContains(t, h.err.String(), "its new job would start without them")
	assertCalls(t, h)

	h.ok(t, "hop", "alpha", "work", "--force")
	assertOtherCalls(t, work, "resume "+alpha.SessionID+" in alpha prompt= name=alpha options="+noDialog)
}

func TestTheHostMovesLastAndStaysParkedForResume(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	host, beta := h.bg("host", "busy"), h.bg("beta", "idle")
	h.agents.snapshots = [][]claude.Session{{host, beta}}
	h.host(host)
	h.movable(t, host, own, acct)
	h.movable(t, beta, own, acct)
	h.agents.beforeStop = func(id string) {
		if id == host.SessionID && len(work.calls) != 1 {
			t.Error("the host stopped before beta was resumed under work")
		}
	}

	h.ok(t, "hop", "host", "beta", "work", "--ping")

	assertCalls(t, h, "stop "+beta.JobID, "rm "+beta.JobID, "stop "+host.JobID)
	assertOtherCalls(t, work, "resume "+beta.SessionID+" in beta prompt= name=beta options="+noDialog)
	assertContains(t, h.out.String(), "this session: moved last")
	entries := parked(t, h)
	if len(entries) != 1 || entries[0].SessionID != host.SessionID || entries[0].AccountDir != acct.Dir || entries[0].Move == nil {
		t.Fatalf("parked %+v", entries)
	}
}

func TestAnInteractiveSessionMovesByHandUnderTheNewAccount(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	term := h.tty("terminal", "idle")
	h.agents.snapshots = [][]claude.Session{{term}}
	h.movable(t, term, h.app.Accounts[0], acct)

	h.ok(t, "hop", "terminal", "work", "--interactive")

	if !slices.Equal(h.terminated, []int{term.PID}) {
		t.Fatalf("terminated %v", h.terminated)
	}
	assertOtherCalls(t, work)
	assertContains(t, h.out.String(), shell.ResumeCommandIn(acct.Dir, term.SessionID, term.Cwd, true))
	if entries := parked(t, h); len(entries) != 1 || entries[0].AccountDir != acct.Dir {
		t.Fatalf("parked %+v", entries)
	}
}

func TestMovesRunAtOnce(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	a, b := h.bg("alpha", "idle"), h.bg("beta", "idle")
	h.agents.snapshots = [][]claude.Session{{a, b}}
	h.movable(t, a, h.app.Accounts[0], acct)
	h.movable(t, b, h.app.Accounts[0], acct)

	h.ok(t, "hop", "alpha", "beta", "work", "--parallel", "2")

	assertCallsBySession(t, h,
		[]string{"stop " + a.JobID, "rm " + a.JobID},
		[]string{"stop " + b.JobID, "rm " + b.JobID},
	)
	if len(work.calls) != 2 {
		t.Fatalf("work's calls: %q", work.calls)
	}
}

func TestCtrlCDuringAMoveFinishesItAndLeavesTheRest(t *testing.T) {
	h := newHarness(t)
	acct, work := h.account("work")
	a, b := h.bg("alpha", "idle"), h.bg("beta", "idle")
	h.agents.snapshots = [][]claude.Session{{a, b}}
	h.movable(t, a, h.app.Accounts[0], acct)
	h.movable(t, b, h.app.Accounts[0], acct)
	h.agents.beforeStop = func(string) { h.interrupt() }

	h.exits(t, exitInterrupted, "hop", "alpha", "beta", "work", "--parallel", "1")

	assertCalls(t, h, "stop "+a.JobID, "rm "+a.JobID)
	assertOtherCalls(t, work, "resume "+a.SessionID+" in alpha prompt= name=alpha options="+noDialog)
	assertContains(t, h.err.String(), "Not reached after Ctrl-C, left as they were: beta")
}

// A session moving back to the account that started it drops the setting an
// earlier move added, and keeps its own.
func TestAMoveHomeTurnsTheAccountQuestionBackOn(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	h.movable(t, alpha, own, acct, "--model", "opus", "--settings", `{"env":{"A":"b","CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"}}`)
	writeFile(t, acct.ConfigFile, `{"oauthAccount":{"accountUuid":"u-work"}}`)
	writeFile(t, filepath.Join(acct.Dir, "projects", transcripts.Folder(alpha.Cwd), alpha.SessionID+".jsonl"),
		`{"type":"session-owner","accountUuid":"u-work","sessionId":"`+alpha.SessionID+`"}`+"\n")

	h.ok(t, "hop", "alpha", "work")

	assertOtherCalls(t, work, "resume "+alpha.SessionID+` in alpha prompt= name=alpha options=--model opus --settings {"env":{"A":"b"}}`)
	if strings.Contains(h.out.String(), "may ask") {
		t.Fatalf("says it may ask:\n%s", h.out.String())
	}
}

// claudes does not edit a settings file, so the plan says the session may stop
// to ask.
func TestAMoveSaysASessionWithASettingsFileMayAsk(t *testing.T) {
	h := newHarness(t)
	own := h.app.Accounts[0]
	acct, work := h.account("work")
	alpha := h.bg("alpha", "idle")
	h.agents.snapshots = [][]claude.Session{{alpha}}
	h.movable(t, alpha, own, acct, "--settings", "/tmp/settings.json")

	h.ok(t, "hop", "alpha", "work")

	assertContains(t, h.out.String(), "may ask to approve work: answer it in claudes attach")
	assertOtherCalls(t, work, "resume "+alpha.SessionID+" in alpha prompt= name=alpha options=--settings /tmp/settings.json")
}
