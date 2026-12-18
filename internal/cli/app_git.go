package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/uvw/claudes/internal/paths"
)

// gitRepo is what git says about a directory: none of it when the directory
// is in no repository, or git is not installed.
type gitRepo struct {
	top, remote, branch string
	status              []string
}

// runGit runs git in dir and returns what it printed, trimmed.
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	// git status would otherwise refresh the index, which a running git in the
	// same repository may hold.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// gitAt reads dir's repository: its top directory, the origin remote, the
// branch, and git status.
func (app *App) gitAt(ctx context.Context, dir string) gitRepo {
	top, err := app.Git(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil || top == "" {
		return gitRepo{}
	}
	r := gitRepo{top: filepath.Clean(filepath.FromSlash(top))}
	r.remote, _ = app.Git(ctx, dir, "config", "--get", "remote.origin.url")
	r.branch, _ = app.Git(ctx, dir, "branch", "--show-current")
	if status, err := app.Git(ctx, dir, "status", "--porcelain"); err == nil && status != "" {
		r.status = strings.Split(status, "\n")
	}
	return r
}

// checkoutOf finds the local clone of remote to import a session into: the
// current directory's, or the one a past session ran in. It refuses when it
// finds none, or several and the current directory is in none of them.
func (app *App) checkoutOf(ctx context.Context, remote string) (string, error) {
	here, _ := paths.Real("")
	dirs := []string{here}
	if list, err := app.Transcripts.List(); err == nil {
		for _, s := range list {
			dirs = append(dirs, s.Cwd)
		}
	}
	var found []string
	for _, dir := range dirs {
		if dir == "" || !paths.IsDir(dir) || slices.ContainsFunc(found, func(top string) bool { return paths.Within(dir, top) }) {
			continue
		}
		url, err := app.Git(ctx, dir, "config", "--get", "remote.origin.url")
		if err != nil || remoteKey(url) != remoteKey(remote) {
			continue
		}
		if top, err := app.Git(ctx, dir, "rev-parse", "--show-toplevel"); err == nil && top != "" {
			top = filepath.Clean(filepath.FromSlash(top))
			if !slices.Contains(found, top) {
				found = append(found, top)
			}
		}
	}
	switch {
	case len(found) == 1:
		return found[0], nil
	case len(found) == 0:
		return "", refusal(fmt.Errorf("found no clone of %s in this directory or where past sessions ran. Clone it, or pass --to DIR", remote))
	}
	for _, top := range found {
		if paths.Within(here, top) {
			return top, nil
		}
	}
	return "", refusal(fmt.Errorf("found clones of %s in %s. Pick one with --to DIR", remote, strings.Join(found, ", ")))
}

// remoteKey is a git remote's host and path in lower case, so the SSH and
// HTTPS forms of one repository match.
func remoteKey(url string) string {
	u := strings.ToLower(strings.TrimSpace(url))
	u = strings.TrimSuffix(strings.TrimSuffix(u, "/"), ".git")
	if _, rest, ok := strings.Cut(u, "://"); ok {
		host, path, _ := strings.Cut(rest, "/")
		if _, after, ok := strings.Cut(host, "@"); ok {
			host = after
		}
		host, _, _ = strings.Cut(host, ":")
		return host + "/" + path
	}
	if _, after, ok := strings.Cut(u, "@"); ok {
		u = after
	}
	if host, path, ok := strings.Cut(u, ":"); ok {
		return host + "/" + strings.TrimPrefix(path, "/")
	}
	return u
}
