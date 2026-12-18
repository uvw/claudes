package transcripts

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/uvw/claudes/internal/claude"
	"github.com/uvw/claudes/internal/files"
)

// FormatVersion is the archive format session export writes, and the only
// one OpenArchive reads.
const FormatVersion = 1

// The names inside an archive. Each is relative, with / between its parts.
const (
	manifestEntry   = "manifest.json"
	transcriptEntry = "transcript.jsonl"
	handoffEntry    = "handoff.md"
	sidecarEntry    = "sidecar/"
	historyEntry    = "file-history/"
)

// maxSmallEntry bounds what OpenArchive reads into memory: the manifest and
// the handoff note.
const maxSmallEntry = 4 << 20

// Manifest is an archive's manifest.json: what session export knew about the
// session and the machine it ran on.
type Manifest struct {
	Format    int    `json:"format"`
	SessionID string `json:"sessionId"`
	Name      string `json:"name,omitempty"`
	// Cwd is the directory the session ran in.
	Cwd string `json:"cwd"`
	// RepoDir is the top directory of the git repository Cwd is in, or ""
	// outside one.
	RepoDir string `json:"repoDir,omitempty"`
	Remote  string `json:"remote,omitempty"`
	Branch  string `json:"branch,omitempty"`
	// GitStatus is what git status --porcelain printed in Cwd, one line each.
	GitStatus []string `json:"gitStatus,omitempty"`
	Home      string   `json:"home"`
	// OS is runtime.GOOS on the machine the session came from.
	OS             string    `json:"os"`
	ClaudeVersion  string    `json:"claudeVersion,omitempty"`
	ClaudesVersion string    `json:"claudesVersion,omitempty"`
	ExportedAt     time.Time `json:"exportedAt"`
	// BackgroundJob and Pinned are whether agent view had a job for the
	// session, and whether it was pinned. Neither travels.
	BackgroundJob bool `json:"backgroundJob,omitempty"`
	Pinned        bool `json:"pinned,omitempty"`
}

// ErrArchive is an archive claudes will not import: not one session export
// wrote, of a format it does not know, or holding an entry that could land
// outside the directories import writes.
var ErrArchive = errors.New("cannot import it")

// Export writes s to path as an archive: m, the transcript, its sidecar
// directory, its file history, and handoff as handoff.md unless it is empty.
// The transcript stops at its last whole line, since a running session may be
// writing the next. With replace, an existing file at path is replaced;
// without it, Export fails with an error that matches fs.ErrExist.
func (st Store) Export(dest string, s Session, m Manifest, handoff []byte, replace bool) error {
	m.Format = FormatVersion
	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := st.writeArchive(tmp, s, m, handoff); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if replace {
		return os.Rename(tmp.Name(), dest)
	}
	return files.RenameNoReplace(tmp.Name(), dest)
}

func (st Store) writeArchive(w io.Writer, s Session, m Manifest, handoff []byte) error {
	zw := zip.NewWriter(w)
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := addBytes(zw, manifestEntry, append(manifest, '\n'), m.ExportedAt); err != nil {
		return err
	}
	if err := addTranscript(zw, s.Path); err != nil {
		return err
	}
	if err := addTree(zw, sidecarEntry, Sidecar(s)); err != nil {
		return err
	}
	for _, dir := range st.FileHistory(s.SessionID) {
		if isDir(dir) {
			if err := addTree(zw, historyEntry, dir); err != nil {
				return err
			}
			break
		}
	}
	if len(handoff) > 0 {
		if err := addBytes(zw, handoffEntry, handoff, m.ExportedAt); err != nil {
			return err
		}
	}
	return zw.Close()
}

func addBytes(zw *zip.Writer, name string, data []byte, modified time.Time) error {
	w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified})
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func addTranscript(zw *zip.Writer, transcript string) error {
	f, err := os.Open(transcript)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	size, err := wholeLines(f, info.Size())
	if err != nil {
		return err
	}
	w, err := zw.CreateHeader(&zip.FileHeader{Name: transcriptEntry, Method: zip.Deflate, Modified: info.ModTime()})
	if err != nil {
		return err
	}
	_, err = io.Copy(w, io.NewSectionReader(f, 0, size))
	return err
}

// wholeLines is how many bytes of f, size bytes long, end at its last
// newline, or size when it ends with one.
func wholeLines(f io.ReaderAt, size int64) (int64, error) {
	buf := make([]byte, 64<<10)
	for end := size; end > 0; {
		start := max(0, end-int64(len(buf)))
		n, err := f.ReadAt(buf[:end-start], start)
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

// addTree adds every regular file under dir, by its path below prefix. Links
// are left out, as session mv leaves them out.
func addTree(zw *zip.Writer, prefix, dir string) error {
	if !isDir(dir) {
		return nil
	}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		w, err := zw.CreateHeader(&zip.FileHeader{Name: prefix + filepath.ToSlash(rel), Method: zip.Deflate, Modified: info.ModTime()})
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		return err
	})
}

// Archive is a session archive, opened and checked.
type Archive struct {
	Path     string
	Manifest Manifest
	// Handoff is handoff.md, or nil when the archive has none.
	Handoff    []byte
	zr         *zip.ReadCloser
	transcript *zip.File
	sidecar    []*zip.File
	history    []*zip.File
}

// OpenArchive opens a session archive. It refuses, with an error that matches
// ErrArchive, one of a format claudes does not know and one with an entry
// that is a link, an absolute path, a path that climbs out with .., or a name
// session export never writes.
func OpenArchive(name string) (*Archive, error) {
	zr, err := zip.OpenReader(name)
	if err != nil {
		return nil, fmt.Errorf("%s is not a session archive (%w): %w", name, err, ErrArchive)
	}
	a := &Archive{Path: name, zr: zr}
	if err := a.read(); err != nil {
		zr.Close()
		return nil, err
	}
	return a, nil
}

func (a *Archive) Close() error { return a.zr.Close() }

func (a *Archive) read() error {
	refuse := func(entry, why string) error {
		return fmt.Errorf("%s holds %q, %s, so claudes imports nothing from it: %w", a.Path, entry, why, ErrArchive)
	}
	seen := map[string]bool{}
	var manifest *zip.File
	for _, f := range a.zr.File {
		name := f.Name
		switch {
		case f.Mode()&fs.ModeSymlink != 0:
			return refuse(name, "which is a link")
		case !safeEntry(name):
			return refuse(name, "which could land outside the directories import writes")
		case seen[name]:
			return refuse(name, "twice")
		}
		seen[name] = true
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() {
			return refuse(name, "which is not a regular file")
		}
		switch {
		case name == manifestEntry:
			manifest = f
		case name == transcriptEntry:
			a.transcript = f
		case name == handoffEntry:
			data, err := readSmall(f)
			if err != nil {
				return err
			}
			a.Handoff = data
		case strings.HasPrefix(name, sidecarEntry):
			a.sidecar = append(a.sidecar, f)
		case strings.HasPrefix(name, historyEntry):
			a.history = append(a.history, f)
		default:
			return refuse(name, "which session export never writes")
		}
	}
	if manifest == nil || a.transcript == nil {
		return fmt.Errorf("%s has no %s or no %s, so it is not a session archive: %w", a.Path, manifestEntry, transcriptEntry, ErrArchive)
	}
	data, err := readSmall(manifest)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &a.Manifest); err != nil {
		return fmt.Errorf("%s has a %s claudes cannot read (%w): %w", a.Path, manifestEntry, err, ErrArchive)
	}
	m := a.Manifest
	switch {
	case m.Format > FormatVersion:
		return fmt.Errorf("%s has format %d, newer than the %d this claudes reads. Upgrade claudes to import it: %w", a.Path, m.Format, FormatVersion, ErrArchive)
	case m.Format != FormatVersion:
		return fmt.Errorf("%s has format %d, which no claudes writes: %w", a.Path, m.Format, ErrArchive)
	case !claude.ValidSessionID(m.SessionID):
		return fmt.Errorf("%s names session %q, which is not a session id: %w", a.Path, m.SessionID, ErrArchive)
	case m.Cwd == "":
		return fmt.Errorf("%s does not say which directory the session ran in: %w", a.Path, ErrArchive)
	}
	return nil
}

// safeEntry reports whether an entry's name is relative, with / between its
// parts and none of them empty, ".", "..", or holding a backslash or a colon,
// which Windows reads as a separator or a drive.
func safeEntry(name string) bool {
	name = strings.TrimSuffix(name, "/")
	if name == "" || path.IsAbs(name) || path.Clean(name) != name {
		return false
	}
	for part := range strings.SplitSeq(name, "/") {
		if part == ".." || strings.ContainsAny(part, `\:`) {
			return false
		}
	}
	return true
}

func readSmall(f *zip.File) ([]byte, error) {
	if f.UncompressedSize64 > maxSmallEntry {
		return nil, fmt.Errorf("%s is %d bytes, more than claudes reads: %w", f.Name, f.UncompressedSize64, ErrArchive)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(io.LimitReader(rc, maxSmallEntry))
}

// Count runs m over every transcript in a without writing anything, so
// m.Counts says what an import would rewrite.
func (a *Archive) Count(m *Mapper) error {
	for _, f := range append([]*zip.File{a.transcript}, a.sidecar...) {
		if f != a.transcript && !rewritten(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = m.Rewrite(io.Discard, rc)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// rewritten reports whether import maps the paths in a sidecar entry: the
// subagent transcripts, but not the tool results, which are tool output.
func rewritten(name string) bool {
	return strings.HasPrefix(name, sidecarEntry+"subagents/") && strings.HasSuffix(name, ".jsonl")
}

// CheckNew fails when the store already holds a transcript of sessionID.
func (st Store) CheckNew(sessionID string) error {
	p, err := st.Find(sessionID, "")
	if err == nil {
		return fmt.Errorf("session %s is already here, at %s", sessionID, p)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Import unpacks a into the project directory for cwd in st.Dir, with the
// paths in its transcripts mapped by m, and its file history into st.Home.
// It writes everything into temporary directories first and renames them into
// place, so a failure leaves nothing behind. It records the copy in the moves
// file, as session mv does, and returns the transcript's path.
func (st Store) Import(a *Archive, cwd string, m *Mapper) (string, error) {
	id := a.Manifest.SessionID
	if err := st.CheckNew(id); err != nil {
		return "", err
	}
	name := Folder(cwd)
	if len(name) > maxFolder {
		return "", fmt.Errorf("%s is too long: Claude Code shortens the names of such directories in a way claudes cannot match, so it would not find the session", cwd)
	}
	dest := filepath.Join(st.Dir, name)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	history := ""
	if len(a.history) > 0 {
		if st.Home == "" {
			return "", errors.New("the store has no Claude Code directory for the session's file history")
		}
		history = filepath.Join(st.Home, "file-history", id)
		if err := placeTree(history, historyEntry, a.history, nil); err != nil {
			return "", fmt.Errorf("cannot unpack the file history: %w", err)
		}
	}
	undoHistory := func() {
		if history != "" {
			os.RemoveAll(history)
		}
	}
	target := filepath.Join(dest, id+".jsonl")
	sidecar := filepath.Join(dest, id)
	err := stageWith(target, sidecar, len(a.sidecar) > 0, func(stagedTranscript, stagedSidecar string) error {
		if err := unpack(a.transcript, stagedTranscript, m); err != nil {
			return err
		}
		if len(a.sidecar) == 0 {
			return nil
		}
		return unpackTree(stagedSidecar, sidecarEntry, a.sidecar, m)
	})
	if err != nil {
		undoHistory()
		return "", err
	}
	if err := st.recordMove(target, id, move{Dir: cwd}); err != nil {
		os.RemoveAll(sidecar)
		os.Remove(target)
		undoHistory()
		return "", fmt.Errorf("removed the session again, since claudes cannot record where it belongs: %w", err)
	}
	return target, nil
}

// placeTree unpacks entries, each under prefix, into a temporary directory
// beside dir, then renames it to dir, which must not exist.
func placeTree(dir, prefix string, entries []*zip.File, m *Mapper) error {
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".claudes-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, filepath.Base(dir))
	if err := unpackTree(staged, prefix, entries, m); err != nil {
		return err
	}
	return files.RenameNoReplace(staged, dir)
}

// unpackTree writes entries into dir by their names below prefix, mapping
// the paths in the subagent transcripts when m is not nil.
func unpackTree(dir, prefix string, entries []*zip.File, m *Mapper) error {
	for _, f := range entries {
		rel := filepath.FromSlash(strings.TrimPrefix(f.Name, prefix))
		target := filepath.Join(dir, rel)
		if !under(dir, target) {
			return fmt.Errorf("%s would land outside %s: %w", f.Name, dir, ErrArchive)
		}
		var mapper *Mapper
		if m != nil && rewritten(f.Name) {
			mapper = m
		}
		if err := unpack(f, target, mapper); err != nil {
			return err
		}
	}
	return nil
}

// unpack writes one entry to target, which must not exist, through m when m
// is not nil. It keeps the entry's modification time, which for a transcript
// is when the session was last active.
func unpack(f *zip.File, target string, m *Mapper) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if m != nil {
		err = m.Rewrite(out, rc)
	} else {
		_, err = io.Copy(out, rc)
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if !f.Modified.IsZero() {
		return os.Chtimes(target, f.Modified, f.Modified)
	}
	return nil
}
