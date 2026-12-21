package upgrade

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var releaseTag = regexp.MustCompile(`^v?\d+\.\d+\.\d+$`)

// scoopApp matches where Scoop keeps claudes under any root the user picked:
// "current" is a junction to the version's directory.
var scoopApp = regexp.MustCompile(`/apps/claudes/(current|\d+\.\d+\.\d+)/claudes\.exe$`)

// wingetApp matches winget's package directory, named for the package and its
// source, under any root: each scope has its own, and settings can move both.
// It also matches winget's link to claudes, for when it does not resolve.
var wingetApp = regexp.MustCompile(`/uvw\.claudes_[^/]+/claudes\.exe$|/winget/links/claudes\.exe$`)

// Tag is the tag of the release a user names, such as v0.2.0 for 0.2.0, and
// whether it names one at all.
func Tag(release string) (string, bool) {
	if !releaseTag.MatchString(release) {
		return "", false
	}
	return "v" + strings.TrimPrefix(release, "v"), true
}

// ManagedBy is the package manager that installed exe and the command that
// upgrades it, or "" for a claudes the install script or a download put there.
func ManagedBy(exe string) string {
	// Backslashes too, so a Windows path reads the same on every platform.
	path := strings.ReplaceAll(strings.ToLower(exe), `\`, "/")
	switch {
	// Homebrew links its binaries from the Cellar, on macOS and Linux alike.
	case strings.Contains(path, "/cellar/"):
		return "Homebrew. Upgrade it with:\n  brew upgrade claudes"
	case wingetApp.MatchString(path):
		return "winget. Upgrade it with:\n  winget upgrade uvw.claudes"
	case scoopApp.MatchString(path):
		return "Scoop. Upgrade it with:\n  scoop update claudes"
	}
	return ""
}

// Provenance checks archive's build provenance with the GitHub CLI, when which
// finds it and it is signed in. It returns what it found to say; an archive
// the check rejects is an error. fromGitHub is false for a download from
// anywhere else, which has no provenance to check.
func Provenance(ctx context.Context, which func(string) (string, error), archive string, fromGitHub bool) (string, error) {
	if !fromGitHub {
		return "Build provenance not checked: the archive did not come from GitHub", nil
	}
	gh, err := which("gh")
	signedIn := err == nil && exec.CommandContext(ctx, gh, "auth", "status").Run() == nil
	if !signedIn {
		return "Build provenance not checked: it needs the GitHub CLI (gh), signed in", nil
	}
	out, err := exec.CommandContext(ctx, gh, "attestation", "verify", archive, "--repo", "uvw/claudes").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s has no valid build provenance from uvw/claudes: %s", filepath.Base(archive), strings.TrimSpace(string(out)))
	}
	return "Build provenance verified with gh", nil
}
