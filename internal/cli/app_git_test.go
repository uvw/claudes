package cli

import (
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/uvw/claudes/internal/paths"
)

func TestRemoteKeyMatchesTheFormsOfOneRepository(t *testing.T) {
	want := "github.com/you/api"
	for _, url := range []string{
		"git@github.com:you/api.git", "https://github.com/you/api", "https://github.com/You/API.git/",
		"ssh://git@github.com:22/you/api.git", "https://token@github.com/you/api",
	} {
		if got := remoteKey(url); got != want {
			t.Errorf("%s: %q", url, got)
		}
	}
	if remoteKey("git@github.com:you/api-v2.git") == want {
		t.Error("another repository matched")
	}
}

func TestCheckoutOfRefusesSeveralClonesOutsideThisDirectory(t *testing.T) {
	h := newHarness(t)
	one, two := h.folder("one"), h.folder("two")
	h.repos = map[string]fakeRepo{one: {remote: "git@github.com:you/api.git"}, two: {remote: "https://github.com/you/api"}}
	h.transcript(t, "a", one, time.Hour)
	h.transcript(t, "b", two, 2*time.Hour)

	if _, err := h.app.checkoutOf(t.Context(), "git@github.com:you/api.git"); err == nil {
		t.Fatal("picked one of two clones")
	}
	t.Chdir(two)
	if got, err := h.app.checkoutOf(t.Context(), "git@github.com:you/api.git"); err != nil || got != two {
		t.Fatalf("got %q, err %v, want the clone here", got, err)
	}
}

func TestGitAtReadsARealRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git:", err)
	}
	h := newHarness(t)
	h.app.Git = runGit
	dir := h.folder("api")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"remote", "add", "origin", "git@github.com:you/api.git"},
	} {
		if _, err := runGit(t.Context(), dir, args...); err != nil {
			t.Fatalf("git %q: %v", args, err)
		}
	}
	writeFile(t, filepath.Join(dir, "sub", "a.go"), "package a\n")

	r := h.app.gitAt(t.Context(), filepath.Join(dir, "sub"))
	if !paths.Same(r.top, dir) || r.remote != "git@github.com:you/api.git" || r.branch != "main" || !slices.Equal(r.status, []string{"?? sub/"}) {
		t.Fatalf("repo %+v", r)
	}
	if r := h.app.gitAt(t.Context(), h.folder("plain")); r.top != "" {
		t.Fatalf("a directory in no repository: %+v", r)
	}
}
