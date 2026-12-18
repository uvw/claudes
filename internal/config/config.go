// Package config reads and writes claudes' config file, config.yaml, and opens
// it in the user's editor.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v4"

	"github.com/uvw/claudes/internal/files"
	"github.com/uvw/claudes/internal/paths"
	"github.com/uvw/claudes/internal/render"
)

// Config is everything config.yaml can set. A zero field means the built-in
// default.
type Config struct {
	Ping     Ping     `yaml:"ping"`
	Wait     Wait     `yaml:"wait"`
	Restart  Restart  `yaml:"restart"`
	Output   Output   `yaml:"output"`
	MCP      MCP      `yaml:"mcp"`
	Accounts Accounts `yaml:"accounts"`
	Ls       Ls       `yaml:"ls"`
	Logs     Logs     `yaml:"logs"`
	Session  Session  `yaml:"session"`
}

// Ls holds the defaults of ls -a and --wide.
type Ls struct {
	All  Switch `yaml:"all"`
	Wide Switch `yaml:"wide"`
}

// Logs holds the default of logs -t.
type Logs struct {
	Tail Count `yaml:"tail"`
}

// Session holds the defaults of the session commands.
type Session struct {
	Resume struct {
		Bg Switch `yaml:"bg"`
	} `yaml:"resume"`
	Ls struct {
		Wide  Switch `yaml:"wide"`
		Since Since  `yaml:"since"`
	} `yaml:"ls"`
	Gc struct {
		Kinds Kinds `yaml:"kinds"`
	} `yaml:"gc"`
}

// Accounts holds the Claude Code directories claudes manages beside its own.
type Accounts struct {
	// Cswap is whether claudes reads cswap's profiles as accounts: on unless
	// set to false.
	Cswap Switch `yaml:"cswap"`
	// Dirs maps a name to a Claude Code directory. A directory that is
	// already an account takes the name, and any other becomes one.
	Dirs map[string]string `yaml:"dirs"`
}

// Switch is a setting that is true or false, or not set.
type Switch struct {
	Set, On bool
}

// Off reports whether the setting is set to false.
func (s Switch) Off() bool { return s.Set && !s.On }

// UnmarshalYAML implements yaml.Unmarshaler. It takes true or false, quoted
// or not, since config set writes every value as a string.
func (s *Switch) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*s = Switch{}
		return nil
	}
	switch strings.ToLower(n.Value) {
	case "true":
		*s = Switch{Set: true, On: true}
	case "false":
		*s = Switch{Set: true}
	default:
		return fmt.Errorf("line %d: %q is not true or false", n.Line, n.Value)
	}
	return nil
}

// Ping holds the prompt that --ping and claudes ping send.
type Ping struct {
	Text string `yaml:"text"`
}

// Wait holds how long --wait waits by default.
type Wait struct {
	Timeout Duration `yaml:"timeout"`
}

// Restart holds how many sessions restart, pause, resume, and ping handle at
// a time, and whether restart, hop, and resume ping by default.
type Restart struct {
	Parallel Count  `yaml:"parallel"`
	Ping     Switch `yaml:"ping"`
}

// Count is a whole number, 1 or more; 0 means it is not set.
type Count int

// UnmarshalYAML takes a number, quoted or not, since config set writes every
// value as a string. Null means unset.
func (c *Count) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*c = 0
		return nil
	}
	v, err := strconv.Atoi(n.Value)
	if err != nil || v < 1 {
		return fmt.Errorf("line %d: %q is not a whole number, 1 or more", n.Line, n.Value)
	}
	*c = Count(v)
	return nil
}

// Output holds the default -o format of ls and where, and how text tables
// shorten a long directory.
type Output struct {
	Format string `yaml:"format"`
	Dirs   string `yaml:"dirs"`
}

// MCP holds the MCP server profiles that claudes mcp shows.
type MCP struct {
	// Profiles maps each profile's name to the servers that stay on in it.
	Profiles map[string]ServerNames `yaml:"profiles"`
}

// ServerNames is a list of MCP server names, each a YAML string.
type ServerNames []string

// UnmarshalYAML implements yaml.Unmarshaler. It refuses a number or a true,
// which YAML would otherwise turn into a name.
func (s *ServerNames) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*s = nil
		return nil
	}
	if n.Kind != yaml.SequenceNode {
		return fmt.Errorf("line %d: a profile is a list of server names", n.Line)
	}
	names := make(ServerNames, 0, len(n.Content))
	for _, item := range n.Content {
		if item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
			return fmt.Errorf("line %d: a server name is a string; quote it", item.Line)
		}
		names = append(names, item.Value)
	}
	*s = names
	return nil
}

// Since is how far back session ls looks, as --since takes it: 7d, 12h,
// today, yesterday, week, month, or all.
type Since string

var sinceWords = []string{"today", "yesterday", "week", "month", "all"}

// UnmarshalYAML implements yaml.Unmarshaler. A null value is no setting.
func (v *Since) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*v = ""
		return nil
	}
	ok := slices.Contains(sinceWords, strings.ToLower(n.Value))
	if days, cut := strings.CutSuffix(n.Value, "d"); cut {
		count, err := strconv.Atoi(days)
		ok = err == nil && count >= 0
	} else if d, err := time.ParseDuration(n.Value); err == nil {
		ok = d >= 0
	}
	if !ok {
		return fmt.Errorf("line %d: %q is not a span such as 7d, 12h, today, or all", n.Line, n.Value)
	}
	*v = Since(n.Value)
	return nil
}

// GcKinds are the kinds session.gc.kinds takes. gone is left out, since a
// disk that is not attached looks the same.
var GcKinds = []string{"empty", "copies", "leftovers", "trivial", "headless", "junk"}

// Kinds are the kinds of past session a bare session gc removes.
type Kinds []string

// UnmarshalYAML implements yaml.Unmarshaler. It takes a list, or one string
// of kinds split by commas, which is what config set writes.
func (k *Kinds) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*k = nil
		return nil
	}
	var words []string
	switch n.Kind {
	case yaml.ScalarNode:
		words = strings.Split(n.Value, ",")
	case yaml.SequenceNode:
		for _, item := range n.Content {
			words = append(words, item.Value)
		}
	default:
		return fmt.Errorf("line %d: kinds are a list, such as [empty, trivial]", n.Line)
	}
	out := Kinds{}
	for _, w := range words {
		w = strings.TrimSpace(w)
		switch {
		case w == "gone":
			return fmt.Errorf("line %d: gone also matches a directory on a disk that is not attached, so only --gone takes it", n.Line)
		case !slices.Contains(GcKinds, w):
			return fmt.Errorf("line %d: %q is not one of %s", n.Line, w, strings.Join(GcKinds, ", "))
		case !slices.Contains(out, w):
			out = append(out, w)
		}
	}
	*k = out
	return nil
}

// Duration is a time.Duration written as "30m" or "1h30m".
type Duration time.Duration

// UnmarshalYAML implements yaml.Unmarshaler. A null value is no setting.
func (d *Duration) UnmarshalYAML(n *yaml.Node) error {
	if isNull(n) {
		*d = 0
		return nil
	}
	parsed, err := time.ParseDuration(n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %q is not a duration such as 30m", n.Line, n.Value)
	}
	*d = Duration(parsed)
	return nil
}

// MarshalYAML implements yaml.Marshaler.
func (d Duration) MarshalYAML() (any, error) { return time.Duration(d).String(), nil }

// Key is one setting, as `claudes config get` and `set` name it.
type Key struct {
	Name, About string
	get         func(Config) string
	// editOnly marks a setting that is not one string, which config set
	// cannot write.
	editOnly bool
}

// Keys lists every setting.
var Keys = []Key{
	{"ping.text", "the prompt that --ping and claudes ping send", func(c Config) string { return c.Ping.Text }, false},
	{"wait.timeout", "how long --wait waits, such as 30m", func(c Config) string {
		if c.Wait.Timeout == 0 {
			return ""
		}
		return time.Duration(c.Wait.Timeout).String()
	}, false},
	{"restart.parallel", "how many sessions restart, pause, resume, and ping handle at a time: 4 unless set", func(c Config) string {
		return countValue(c.Restart.Parallel)
	}, false},
	{"restart.ping", "whether restart, hop, and resume ping as --ping does: true or false", func(c Config) string { return c.Restart.Ping.value() }, false},
	{"output.format", "the default -o of the commands that list or report: text, json, or yaml", func(c Config) string { return c.Output.Format }, false},
	{"output.dirs", "how text tables shorten a directory too long for its column: middle, fish, or full", func(c Config) string { return c.Output.Dirs }, false},
	{"mcp.profiles", "MCP server profiles: each name and the servers that stay on in it", profilesValue, true},
	{"accounts.cswap", "whether claudes reads cswap's profiles as accounts: true or false", func(c Config) string { return c.Accounts.Cswap.value() }, false},
	{"accounts.dirs", "more Claude Code directories: each account's name and its directory", dirsValue, true},
	{"ls.all", "whether ls lists finished sessions too, as -a does: true or false", func(c Config) string { return c.Ls.All.value() }, false},
	{"ls.wide", "whether ls adds the --wide columns: true or false", func(c Config) string { return c.Ls.Wide.value() }, false},
	{"logs.tail", "how many events logs -f starts with: 10 unless set", func(c Config) string { return countValue(c.Logs.Tail) }, false},
	{"session.resume.bg", "whether session resume resumes in the background, as --bg does: true or false", func(c Config) string { return c.Session.Resume.Bg.value() }, false},
	{"session.ls.wide", "whether session ls adds the BRANCH column: true or false", func(c Config) string { return c.Session.Ls.Wide.value() }, false},
	{"session.ls.since", "how far back session ls looks, as -l does, such as 7d or today", func(c Config) string { return string(c.Session.Ls.Since) }, false},
	{"session.gc.kinds", "what a bare session gc removes, from " + strings.Join(GcKinds, ", "), func(c Config) string { return strings.Join(c.Session.Gc.Kinds, ",") }, false},
}

func (s Switch) value() string {
	if !s.Set {
		return ""
	}
	return strconv.FormatBool(s.On)
}

func countValue(n Count) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(int(n))
}

// dirsValue is accounts.dirs as one line of JSON, or "" when none is set.
func dirsValue(c Config) string {
	if len(c.Accounts.Dirs) == 0 {
		return ""
	}
	data, err := json.Marshal(c.Accounts.Dirs)
	if err != nil {
		return ""
	}
	return string(data)
}

// AccountDirs is accounts.dirs with each directory made absolute: a leading ~
// becomes home.
func (c Config) AccountDirs(home string) map[string]string {
	out := make(map[string]string, len(c.Accounts.Dirs))
	for name, dir := range c.Accounts.Dirs {
		if dir == "~" || strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
			dir = filepath.Join(home, dir[1:])
		}
		out[name] = dir
	}
	return out
}

// profilesValue is mcp.profiles as one line of JSON, which YAML reads too, or
// "" when no profile is set.
func profilesValue(c Config) string {
	if len(c.MCP.Profiles) == 0 {
		return ""
	}
	profiles := map[string]ServerNames{}
	for name, servers := range c.MCP.Profiles {
		profiles[name] = append(ServerNames{}, servers...)
	}
	data, err := json.Marshal(profiles)
	if err != nil {
		return ""
	}
	return string(data)
}

// profileName is a simple word, so it reads the same in a flag and a table.
var profileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// Path is $CLAUDES_CONFIG, or config.yaml in the directory paths.Config names.
func Path() (string, error) {
	if p := os.Getenv("CLAUDES_CONFIG"); p != "" {
		if !filepath.IsAbs(p) {
			return "", fmt.Errorf("CLAUDES_CONFIG must be an absolute path, not %q", p)
		}
		return p, nil
	}
	dir, err := paths.Config()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// Load reads path. A missing file is an empty config. An unknown key or a
// value claudes cannot use is an error, so a typo is not silently ignored.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	return parse(path, data)
}

func parse(path string, data []byte) (Config, error) {
	if err := oneDocument(path, data); err != nil {
		return Config{}, err
	}
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}

	if err := c.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func (c Config) validate() error {
	if c.Output.Format != "" && !slices.Contains(render.Formats, c.Output.Format) {
		return fmt.Errorf("output.format must be text, json, or yaml, not %q", c.Output.Format)
	}
	if c.Output.Dirs != "" && !slices.Contains(render.DirsValues, c.Output.Dirs) {
		return fmt.Errorf("output.dirs must be middle, fish, or full, not %q", c.Output.Dirs)
	}
	if strings.HasPrefix(c.Ping.Text, "-") {
		return fmt.Errorf("ping.text starts with -, so claude would read it as an option")
	}
	if c.Wait.Timeout < 0 {
		return errors.New("wait.timeout cannot be negative")
	}
	if err := c.Accounts.validate(); err != nil {
		return err
	}
	for name, servers := range c.MCP.Profiles {
		if !profileName.MatchString(name) {
			return fmt.Errorf("mcp.profiles: %q is not a profile name: use letters, digits, - and _", name)
		}
		for _, s := range servers {
			if s == "" || strings.ContainsFunc(s, unicode.IsControl) {
				return fmt.Errorf("mcp.profiles.%s: %q is not a server name", name, s)
			}
		}
	}
	return nil
}

func (a Accounts) validate() error {
	byDir := map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(a.Dirs)) {
		dir := a.Dirs[name]
		switch {
		case !profileName.MatchString(name):
			return fmt.Errorf("accounts.dirs: %q is not an account name: use letters, digits, - and _", name)
		case strings.Trim(name, "0123456789") == "":
			return fmt.Errorf("accounts.dirs: %q would read as a cswap account number: give it a letter", name)
		case dir != "~" && !strings.HasPrefix(dir, "~/") && !strings.HasPrefix(dir, `~\`) && !filepath.IsAbs(dir):
			return fmt.Errorf("accounts.dirs.%s: %q is not an absolute path", name, dir)
		}
		if other, ok := byDir[filepath.Clean(dir)]; ok {
			return fmt.Errorf("accounts.dirs: %s and %s name the same directory", other, name)
		}
		byDir[filepath.Clean(dir)] = name
	}
	return nil
}

// Get returns a setting's value in c, or "" when it is not set.
func Get(c Config, name string) (string, error) {
	k, err := find(name)
	if err != nil {
		return "", err
	}
	return k.get(c), nil
}

// Set writes one setting into the file at path, keeping everything else in
// it, comments included. It checks the result before it writes.
func Set(path, name, value string) error {
	k, err := find(name)
	if err != nil {
		return err
	}
	if k.editOnly {
		return fmt.Errorf("%s is not one value; change it with claudes config edit", name)
	}
	// Write through a link, such as one into a dotfiles repository, rather
	// than replacing the link with a file.
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := oneDocument(path, data); err != nil {
		return err
	}
	var doc yaml.Node
	if len(bytes.TrimSpace(data)) > 0 {
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	var out bytes.Buffer
	switch {
	case doc.Kind == 0 || isNull(doc.Content[0]):
		// No settings yet. Keep the comments, such as the template's, and
		// add the setting after them.
		for line := range strings.Lines(string(data)) {
			if t := strings.TrimSpace(line); t == "" || strings.HasPrefix(t, "#") {
				out.WriteString(strings.TrimRight(line, "\r\n") + "\n")
			}
		}
		if out.Len() > 0 {
			out.WriteString("\n")
		}
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	case doc.Content[0].Kind != yaml.MappingNode:
		return fmt.Errorf("%s holds no list of settings, so claudes cannot add one", path)
	}
	setPath(doc.Content[0], strings.Split(name, "."), value)
	d, err := yaml.NewDumper(&out, yaml.WithV3Defaults(), yaml.WithIndent(2), yaml.WithLineWidth(-1))
	if err != nil {
		return err
	}
	if err := d.Dump(&doc); err != nil {
		return err
	}
	if err := d.Close(); err != nil {
		return err
	}
	if _, err := parse(path, out.Bytes()); err != nil {
		return err
	}
	return files.WriteFileAll(path, out.Bytes(), 0o600)
}

// Create writes Template to path when no file is there yet.
func Create(path string) error {
	if Exists(path) {
		return nil
	}
	return files.WriteFileAll(path, Template(), 0o600)
}

// Exists reports whether there is a file at path, so the built-in defaults are
// not all that applies.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// Template is what `claudes config edit` starts a new file with.
func Template() []byte {
	var b strings.Builder
	b.WriteString("# claudes settings. Flags always win over these.\n")
	b.WriteString("# Every key is optional; remove the # to set one.\n\n")
	var last []string
	for _, k := range Keys {
		parts := strings.Split(k.Name, ".")
		path, leaf := parts[:len(parts)-1], parts[len(parts)-1]
		same := true
		for i, p := range path {
			if same = same && i < len(last) && last[i] == p; !same {
				fmt.Fprintf(&b, "# %s%s:\n", strings.Repeat("  ", i), p)
			}
		}
		fmt.Fprintf(&b, "# %s%s: ...   # %s\n", strings.Repeat("  ", len(path)), leaf, k.About)
		last = path
	}
	return []byte(b.String())
}

func find(name string) (Key, error) {
	if i := slices.IndexFunc(Keys, func(k Key) bool { return k.Name == name }); i >= 0 {
		return Keys[i], nil
	}
	names := make([]string, 0, len(Keys))
	for _, k := range Keys {
		names = append(names, k.Name)
	}
	return Key{}, fmt.Errorf("no setting %q. Settings: %s", name, strings.Join(names, ", "))
}

// isNull reports whether n is a document that is empty in YAML's sense: ~,
// null, or nothing after ---.
func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

// setPath sets keys[0].keys[1]... to value inside a mapping node, adding the
// mappings it needs. Every setting is a string, so a value such as null or 30
// is quoted when it would read as something else.
func setPath(m *yaml.Node, keys []string, value string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != keys[0] {
			continue
		}
		if len(keys) == 1 {
			m.Content[i+1] = str(value)
			return
		}
		if m.Content[i+1].Kind != yaml.MappingNode {
			m.Content[i+1] = &yaml.Node{Kind: yaml.MappingNode}
		}
		setPath(m.Content[i+1], keys[1:], value)
		return
	}
	key := &yaml.Node{Kind: yaml.ScalarNode, Value: keys[0]}
	if len(keys) == 1 {
		m.Content = append(m.Content, key, str(value))
		return
	}
	child := &yaml.Node{Kind: yaml.MappingNode}
	m.Content = append(m.Content, key, child)
	setPath(child, keys[1:], value)
}

// oneDocument refuses a file of several YAML documents: claudes would read
// only the first, and config set would drop the rest.
func oneDocument(path string, data []byte) error {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for i := 0; ; i++ {
		var n yaml.Node
		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if i > 0 {
			return fmt.Errorf("%s holds more than one YAML document; keep the settings in one", path)
		}
	}
}

func str(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}
