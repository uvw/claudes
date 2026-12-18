package claude

import (
	"errors"
	"slices"
	"testing"
)

const dialogOff = `{"env":{"CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"}}`

func TestAllowAccountSwitchMergesIntoTheSessionsSettings(t *testing.T) {
	for _, tc := range []struct {
		what    string
		options []string
		want    []string
	}{
		{"no settings", []string{"--model", "opus"}, []string{"--model", "opus", "--settings", dialogOff}},
		{"settings of its own", []string{"--settings", `{"model":"opus","env":{"A":"b"}}`, "--verbose"},
			[]string{"--verbose", "--settings", `{"env":{"A":"b","CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"},"model":"opus"}`}},
		{"settings with an equals sign", []string{"--settings={}"}, []string{"--settings", dialogOff}},
		{"already allowed", []string{"--settings", dialogOff}, []string{"--settings", dialogOff}},
	} {
		got, err := AllowAccountSwitch(tc.options)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, %v, want %q", tc.what, got, err, tc.want)
		}
	}
}

func TestAllowAccountSwitchLeavesASettingsFileAlone(t *testing.T) {
	options := []string{"--settings", "/tmp/settings.json"}
	if _, err := AllowAccountSwitch(options); !errors.Is(err, errSettingsFile) {
		t.Fatalf("err %v", err)
	}
	if got := DisallowAccountSwitch(options); !slices.Equal(got, options) {
		t.Fatalf("got %q", got)
	}
}

// A session going back to its own account loses only what a move added.
func TestDisallowAccountSwitchKeepsTheSessionsOwnSettings(t *testing.T) {
	for _, tc := range []struct {
		what    string
		options []string
		want    []string
	}{
		{"only the setting", []string{"--model", "opus", "--settings", dialogOff}, []string{"--model", "opus"}},
		{"settings of its own", []string{"--settings", `{"env":{"A":"b","CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG":"1"},"model":"opus"}`},
			[]string{"--settings", `{"env":{"A":"b"},"model":"opus"}`}},
		{"nothing to drop", []string{"--model", "opus"}, []string{"--model", "opus"}},
	} {
		if got := DisallowAccountSwitch(tc.options); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.what, got, tc.want)
		}
	}
}

func TestAccountUUIDIsTheSignedInAccount(t *testing.T) {
	f := newConfigFixture(t)
	f.write(f.path(), `{"oauthAccount":{"accountUuid":"u1","organizationUuid":"o1"}}`)
	if c, err := ReadConfig(f.path()); err != nil || c.AccountUUID() != "u1" {
		t.Fatalf("got %q, %v", c.AccountUUID(), err)
	}
	if (Config{}).AccountUUID() != "" {
		t.Fatal("an empty config names an account")
	}
}
