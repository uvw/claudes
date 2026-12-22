package claude

import (
	"encoding/json"
	"errors"
	"strings"
)

// noAccountDialog turns off the question Claude Code asks before a session
// started under one account runs under another. A background session reads it
// only from its settings, not from the environment of the command that starts
// it.
const noAccountDialog = "CLAUDE_CODE_DISABLE_ACCOUNT_DIALOG"

// AccountUUID is the account ~/.claude.json is signed in as, or "".
func (c Config) AccountUUID() string {
	var a struct {
		UUID string `json:"accountUuid"`
	}
	if json.Unmarshal(c.Key("oauthAccount"), &a) != nil {
		return ""
	}
	return a.UUID
}

// AllowAccountSwitch is options with the account question turned off, merged
// into their --settings when they have one.
func AllowAccountSwitch(options []string) ([]string, error) {
	return editSettings(options, func(env map[string]json.RawMessage) { env[noAccountDialog] = json.RawMessage(`"1"`) })
}

// DisallowAccountSwitch is options without what AllowAccountSwitch added. A
// --settings left with nothing else in it goes too.
func DisallowAccountSwitch(options []string) []string {
	out, err := editSettings(options, func(env map[string]json.RawMessage) { delete(env, noAccountDialog) })
	if err != nil {
		return options
	}
	return out
}

// errSettingsFile is a --settings that names a file, which claudes does not
// edit.
var errSettingsFile = errors.New("its --settings names a file, so Claudes cannot add the setting there")

func editSettings(options []string, edit func(env map[string]json.RawMessage)) ([]string, error) {
	at, value, inline := -1, "", false
	for i := 0; i < len(options); i++ {
		switch o := options[i]; {
		case o == "--settings" && i+1 < len(options):
			at, value, inline = i, options[i+1], false
			i++
		case strings.HasPrefix(o, "--settings="):
			at, value, inline = i, strings.TrimPrefix(o, "--settings="), true
		}
	}
	top := map[string]json.RawMessage{}
	if at >= 0 {
		if !strings.HasPrefix(strings.TrimSpace(value), "{") {
			return nil, errSettingsFile
		}
		if err := json.Unmarshal([]byte(value), &top); err != nil {
			return nil, err
		}
	}
	env := map[string]json.RawMessage{}
	if raw, ok := top["env"]; ok {
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, err
		}
	}
	edit(env)
	if len(env) > 0 {
		top["env"], _ = json.Marshal(env)
	} else {
		delete(top, "env")
	}
	out := append([]string{}, options...)
	if at >= 0 {
		width := 2
		if inline {
			width = 1
		}
		out = append(out[:at], out[at+width:]...)
	}
	if len(top) == 0 {
		return out, nil
	}
	data, _ := json.Marshal(top)
	return append(out, "--settings", string(data)), nil
}
