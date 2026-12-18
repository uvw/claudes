package transcripts

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// PathRule maps the paths under Old, as the machine a session came from wrote
// them, to the same paths under New on this one.
type PathRule struct {
	// Name says where the rule came from, such as "repository", "home", or
	// "--map".
	Name     string
	Old, New string
	old      []string
	// newPath is New with its separators as the OS it maps to writes them.
	newPath string
}

// Mapper rewrites the paths in a session's records from the form one OS
// writes to the form another reads: the rule with the longest matching Old
// wins, and a tie goes to the rule listed first.
type Mapper struct {
	from, to string
	Rules    []PathRule
	// Counts is how many paths each rule rewrote, by the index of its rule.
	Counts []int
}

// NewMapper checks each rule's Old is an absolute path on fromOS and its New
// one on toOS, as runtime.GOOS names them.
func NewMapper(fromOS, toOS string, rules []PathRule) (*Mapper, error) {
	m := &Mapper{from: fromOS, to: toOS, Counts: make([]int, len(rules))}
	for _, r := range rules {
		old, ok := split(r.Old, fromOS)
		if !ok {
			return nil, fmt.Errorf("%s: %s is not an absolute path on %s, where the session came from", r.Name, r.Old, fromOS)
		}
		if _, ok := split(r.New, toOS); !ok {
			return nil, fmt.Errorf("%s: %s is not an absolute path on %s", r.Name, r.New, toOS)
		}
		r.old = old
		r.newPath = strings.TrimRight(r.New, `/\`)
		if toOS == "windows" {
			r.newPath = strings.ReplaceAll(r.newPath, "/", `\`)
		}
		m.Rules = append(m.Rules, r)
	}
	return m, nil
}

// Path is p on this machine, and whether a rule matched. It counts nothing.
func (m *Mapper) Path(p string) (string, bool) {
	out, i := m.match(p)
	return out, i >= 0
}

// count is Path, counting the rule that matched.
func (m *Mapper) count(p string) (string, bool) {
	out, i := m.match(p)
	if i < 0 {
		return p, false
	}
	m.Counts[i]++
	return out, true
}

func (m *Mapper) match(p string) (string, int) {
	parts, ok := split(p, m.from)
	if !ok {
		return p, -1
	}
	best := -1
	for i, r := range m.Rules {
		if hasPrefix(parts, r.old, m.from == "windows" || m.from == "darwin") && (best < 0 || len(r.old) > len(m.Rules[best].old)) {
			best = i
		}
	}
	if best < 0 {
		return p, -1
	}
	return join(m.Rules[best].newPath, parts[len(m.Rules[best].old):], m.to), best
}

// split is an absolute path's parts on goos: its root, then each name, with
// "." and ".." resolved. Windows takes either separator and a drive letter in
// either case, and macOS's /private/var, /private/tmp, and /private/etc are
// the paths their links name.
func split(p, goos string) ([]string, bool) {
	var parts []string
	var names []string
	if goos == "windows" {
		if len(p) < 2 || p[1] != ':' || !isLetter(p[0]) || len(p) > 2 && p[2] != '\\' && p[2] != '/' {
			return nil, false
		}
		parts = []string{strings.ToUpper(p[:1]) + ":"}
		names = strings.FieldsFunc(p[2:], func(r rune) bool { return r == '\\' || r == '/' })
	} else {
		if !strings.HasPrefix(p, "/") {
			return nil, false
		}
		parts = []string{"/"}
		names = strings.Split(p[1:], "/")
	}
	for _, n := range names {
		switch n {
		case "", ".":
		case "..":
			if len(parts) > 1 {
				parts = parts[:len(parts)-1]
			}
		default:
			parts = append(parts, n)
		}
	}
	if goos == "darwin" && len(parts) > 2 && strings.EqualFold(parts[1], "private") {
		switch strings.ToLower(parts[2]) {
		case "var", "tmp", "etc":
			parts = append(parts[:1], parts[2:]...)
		}
	}
	return parts, true
}

func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

func hasPrefix(parts, prefix []string, fold bool) bool {
	if len(prefix) > len(parts) {
		return false
	}
	for i, p := range prefix {
		if p != parts[i] && !(fold && strings.EqualFold(p, parts[i])) {
			return false
		}
	}
	return true
}

// join puts names under base, a path on goos without a trailing separator.
func join(base string, names []string, goos string) string {
	sep := "/"
	if goos == "windows" {
		sep = `\`
	}
	if len(names) > 0 {
		return base + sep + strings.Join(names, sep)
	}
	if base == "" || goos == "windows" && len(base) == 2 && base[1] == ':' {
		return base + sep
	}
	return base
}

// inputPaths are the keys of a tool call's input that hold a path.
var inputPaths = []string{"file_path", "path", "notebook_path"}

// recordPaths are the keys of a record that hold its working directory.
var recordPaths = []string{"cwd", "relocatedCwd"}

// pathHints are what a line holds when it may hold a path Rewrite maps.
var pathHints = [][]byte{[]byte(`"cwd"`), []byte(`"relocatedCwd"`), []byte(`"tool_use"`), []byte(`"trackedFileBackups"`)}

// Rewrite copies a transcript from r to w, line by line, with the paths each
// record holds mapped: its working directory, the paths in its tool calls'
// input, and the files its file-history snapshot tracks. Message text and
// tool output stay as written. A line that is not a JSON object, or that holds
// no path a rule maps, is copied byte for byte.
func (m *Mapper) Rewrite(w io.Writer, r io.Reader) error {
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		line, err := br.ReadBytes('\n')
		if len(line) > 0 {
			body := bytes.TrimRight(line, "\r\n")
			if _, werr := w.Write(m.rewriteLine(body)); werr != nil {
				return werr
			}
			if _, werr := w.Write(line[len(body):]); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (m *Mapper) rewriteLine(line []byte) []byte {
	hinted := false
	for _, h := range pathHints {
		if bytes.Contains(line, h) {
			hinted = true
			break
		}
	}
	if !hinted {
		return line
	}
	var rec map[string]json.RawMessage
	if json.Unmarshal(line, &rec) != nil {
		return line
	}
	changed := false
	for _, k := range recordPaths {
		changed = m.mapField(rec, k) || changed
	}
	changed = m.editObject(rec, "message", m.rewriteMessage) || changed
	changed = m.editObject(rec, "snapshot", m.rewriteBackups) || changed
	if !changed {
		return line
	}
	out, err := encode(rec)
	if err != nil {
		return line
	}
	return out
}

// mapField maps obj[key] when it is a string path a rule matches.
func (m *Mapper) mapField(obj map[string]json.RawMessage, key string) bool {
	raw, ok := obj[key]
	if !ok {
		return false
	}
	var p string
	if json.Unmarshal(raw, &p) != nil {
		return false
	}
	mapped, ok := m.count(p)
	if !ok {
		return false
	}
	out, err := encode(mapped)
	if err != nil {
		return false
	}
	obj[key] = out
	return true
}

// editObject runs edit on obj[key] when it is a JSON object, and stores the
// result when edit changed it.
func (m *Mapper) editObject(obj map[string]json.RawMessage, key string, edit func(map[string]json.RawMessage) bool) bool {
	raw, ok := obj[key]
	if !ok {
		return false
	}
	var inner map[string]json.RawMessage
	if json.Unmarshal(raw, &inner) != nil || inner == nil || !edit(inner) {
		return false
	}
	out, err := encode(inner)
	if err != nil {
		return false
	}
	obj[key] = out
	return true
}

// rewriteMessage maps the input paths of each tool call in a message.
func (m *Mapper) rewriteMessage(msg map[string]json.RawMessage) bool {
	var content []json.RawMessage
	if raw, ok := msg["content"]; !ok || json.Unmarshal(raw, &content) != nil {
		return false
	}
	changed := false
	for i, raw := range content {
		var block map[string]json.RawMessage
		var kind string
		if json.Unmarshal(raw, &block) != nil || json.Unmarshal(block["type"], &kind) != nil || kind != "tool_use" {
			continue
		}
		edited := m.editObject(block, "input", func(input map[string]json.RawMessage) bool {
			mapped := false
			for _, k := range inputPaths {
				mapped = m.mapField(input, k) || mapped
			}
			return mapped
		})
		if !edited {
			continue
		}
		out, err := encode(block)
		if err != nil {
			continue
		}
		content[i], changed = out, true
	}
	if !changed {
		return false
	}
	out, err := encode(content)
	if err != nil {
		return false
	}
	msg["content"] = out
	return true
}

// rewriteBackups maps the paths a file-history snapshot tracks, which are its
// keys, so /rewind finds each file's backups.
func (m *Mapper) rewriteBackups(snapshot map[string]json.RawMessage) bool {
	var tracked map[string]json.RawMessage
	if raw, ok := snapshot["trackedFileBackups"]; !ok || json.Unmarshal(raw, &tracked) != nil {
		return false
	}
	out := make(map[string]json.RawMessage, len(tracked))
	changed := false
	for p, v := range tracked {
		if mapped, ok := m.count(p); ok {
			p, changed = mapped, true
		}
		out[p] = v
	}
	if !changed {
		return false
	}
	data, err := encode(out)
	if err != nil {
		return false
	}
	snapshot["trackedFileBackups"] = data
	return true
}

// encode is json.Marshal without HTML escaping, as Claude Code writes JSON.
func encode(v any) (json.RawMessage, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte{'\n'}), nil
}
