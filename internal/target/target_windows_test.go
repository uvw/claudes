package target

import "testing"

func TestAWindowsPathIsAPath(t *testing.T) {
	for _, token := range []string{`C:\src\api`, `C:/src/api`, `C:`, `\src\api`, `\\server\share\api`, `.\api`, `~\api`} {
		if !IsPath(token) {
			t.Errorf("IsPath(%q) = false", token)
		}
	}
}
