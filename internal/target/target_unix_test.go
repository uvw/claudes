//go:build unix

package target

import "testing"

func TestABackslashOrADriveIsANameOffWindows(t *testing.T) {
	for _, token := range []string{`C:\src`, `\api`} {
		if IsPath(token) {
			t.Errorf("IsPath(%q) = true", token)
		}
	}
}
