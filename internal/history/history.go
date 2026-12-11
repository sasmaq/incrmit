// Package history records a journal of bumps so they can be reverted.
//
// A config-driven bump appends an entry capturing every file it rewrites (the
// old and new version tokens) and a timestamp to a state file kept next to the
// config (config.StateFileName). The `undo` command reads the most recent entry
// and reverts it, then pops the entry so repeated undos walk back through
// history rather than re-applying the same revert.
//
// The entry is saved before the bump writes anything, marked StatusPending, and
// marked StatusComplete once every write has landed. A bump that stops partway,
// whether it fails or the process dies, therefore leaves an entry `undo` can
// find, and the mark tells undo that some of the files may never have been
// written. An undo marks the entry pending again before its own first write,
// for the same reason. Journals written before the status existed recorded
// only finished bumps, so an entry without one loads as complete.
//
// Each change records the file's path as the config lists it, never a resolved
// location: undo resolves it against the directory of the config it is given,
// as a bump does, so the journal belongs to the project rather than to the
// directory the bump ran in, and a copied or moved project undoes its own
// files. Entries written before this carried the config's absolute path
// (`config`) and each file's (`fs`); both keys are ignored on read.
//
// The state file is local working state, not something meant to be committed:
// undo restores files in the working copy, so the journal belongs alongside
// them (git-ignore it). It is still not trusted the way the config is, since a
// repository can commit one, so undo reverts only changes whose path the
// config lists at the version the bump wrote.
//
// Only the most recent MaxEntries bumps are retained so the file cannot grow
// without bound, and fewer when that many would not fit under
// files.MaxOwnFileBytes, the cap the journal is read with; at minimum the last
// bump is always available to undo.
package history

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/sasmaq/incrmit/internal/config"
	"github.com/sasmaq/incrmit/internal/files"
)

// MaxEntries bounds how many bump entries the journal retains. The most recent
// entries are kept and older ones are discarded once the limit is exceeded, so
// the state file stays small while still supporting several successive undos.
const MaxEntries = 20

// Change is a single version-token rewrite within one file during a bump: the
// path exactly as the config lists it, the old and new version tokens, and
// the parser the bump read the file with (see files.Parser), which undo reads
// it with too. Entries written before the parser was recorded were written by
// the text scanner, so an empty Parser means text.
//
// Key is the entry's key as written, empty for an entry without one (an empty
// key is never valid). undo reverts exactly the occurrences it names, read
// with Parser, whatever the config says by then.
//
// Occurrences and Of say which occurrences of New the bump wrote, for a file
// that already held New somewhere the bump did not touch, where the version
// alone no longer tells the two apart. Of is how many of them undo would find
// in the file as the bump left it, and Occurrences the 1-based positions among
// those, in byte order, of the ones the bump wrote. They count occurrences
// rather than bytes so that an edit elsewhere in the file does not move them.
// Both are empty when the bump wrote every one, which is nearly always, and in
// entries from before they were recorded.
type Change struct {
	Path        string `toml:"path"`
	Old         string `toml:"old"`
	New         string `toml:"new"`
	Parser      string `toml:"parser,omitempty"`
	Key         string `toml:"key,omitempty"`
	Occurrences []int  `toml:"occurrences,omitempty"`
	Of          int    `toml:"of,omitzero"`
}

// The values Entry.Status takes.
const (
	// StatusPending marks an entry whose changes a run was writing when it
	// stopped, or is writing now: each file may hold either side of its
	// change.
	StatusPending = "pending"
	// StatusComplete marks a bump whose every change was written.
	StatusComplete = "complete"
)

// Entry is one recorded bump: when it happened, whether it finished, and every
// file change it applies. The config it belongs to is the one next to the
// state file.
type Entry struct {
	Timestamp time.Time `toml:"timestamp"`
	Status    string    `toml:"status,omitempty"`
	Changes   []Change  `toml:"changes"`
}

// Pending reports whether e is marked StatusPending.
func (e Entry) Pending() bool {
	return e.Status == StatusPending
}

// History is the on-disk journal: a stack of bump entries, oldest first, newest
// last.
type History struct {
	Entries []Entry `toml:"entries"`
}

// ResolvePath returns the state file path for a given config path. The state
// file lives in the same directory as the config so the two are always found
// together; an empty configPath resolves to the current directory.
func ResolvePath(configPath string) string {
	dir := "."
	if configPath != "" {
		dir = filepath.Dir(configPath)
	}
	return filepath.Join(dir, config.StateFileName)
}

// Load reads the journal at path. A missing state file is not an error: it
// yields an empty history so a first `undo` has a well-defined "nothing to
// undo" result. The read goes through files.ReadOwnFile, so a state file that
// is not a regular file, or is over files.MaxOwnFileBytes, is an error rather
// than a hang or an unbounded read.
//
// An entry with no status loads as StatusComplete: before the status existed,
// a bump was recorded only once it had finished. An entry with a status this
// version does not know is an error rather than a guess, since what undo may
// assume about the files depends on it.
func Load(path string) (*History, error) {
	data, err := files.ReadOwnFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return &History{}, nil
		}
		return nil, fmt.Errorf("history: reading %q: %w", path, err)
	}
	var h History
	if err := toml.Unmarshal(data, &h); err != nil {
		return nil, fmt.Errorf("history: parsing %q: %w", path, err)
	}
	for i := range h.Entries {
		switch h.Entries[i].Status {
		case "":
			h.Entries[i].Status = StatusComplete
		case StatusPending, StatusComplete:
		default:
			return nil, fmt.Errorf("history: parsing %q: entry %d has unknown status %q", path, i+1, h.Entries[i].Status)
		}
	}
	return &h, nil
}

// Save writes the journal to path atomically, reusing the same write path as
// bumped files so a crash never leaves a half-written journal. A short header
// documents that the file is tool-maintained local state.
//
// The journal is kept under files.MaxOwnFileBytes, so incrmit never writes one
// that Load would refuse to read back: when the encoding is over the cap, the
// oldest entries are left out until it fits. A project with a few thousand
// targets keeps fewer than MaxEntries bumps this way instead of failing its
// next bump. A newest entry that does not fit on its own is an error.
func Save(path string, h *History) error {
	return saveWithin(path, h, files.MaxOwnFileBytes)
}

// saveWithin is Save with the cap as a parameter, so tests can reach it
// without writing tens of megabytes.
func saveWithin(path string, h *History, maxBytes int) error {
	entries := h.Entries
	data, err := encode(entries)
	for err == nil && len(data) > maxBytes && len(entries) > 1 {
		entries = entries[1:]
		data, err = encode(entries)
	}
	if err != nil {
		return err
	}
	if len(data) > maxBytes {
		return fmt.Errorf("history: the newest entry alone encodes to %d bytes, over the %d byte limit", len(data), maxBytes)
	}
	return files.WriteAtomic(path, data)
}

// encode renders entries as the journal's on-disk form, header included.
func encode(entries []Entry) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("# incrmit bump history (maintained by incrmit; safe to delete).\n")
	buf.WriteString("# Records recent bumps so `incrmit undo` can revert them. This is local\n")
	buf.WriteString("# working state, not meant to be committed — add it to .gitignore.\n\n")
	if err := toml.NewEncoder(&buf).Encode(History{Entries: entries}); err != nil {
		return nil, fmt.Errorf("history: encoding: %w", err)
	}
	return buf.Bytes(), nil
}

// Push appends e as the newest entry, trimming the journal to the most recent
// MaxEntries so the state file cannot grow without bound.
func (h *History) Push(e Entry) {
	h.Entries = append(h.Entries, e)
	if len(h.Entries) > MaxEntries {
		h.Entries = h.Entries[len(h.Entries)-MaxEntries:]
	}
}

// Latest returns the most recent entry and true, or a zero Entry and false when
// the journal is empty. It does not modify the journal.
func (h *History) Latest() (Entry, bool) {
	if len(h.Entries) == 0 {
		return Entry{}, false
	}
	return h.Entries[len(h.Entries)-1], true
}

// MarkLatest sets the status of the most recent entry. It does nothing when
// the journal is empty.
func (h *History) MarkLatest(status string) {
	if len(h.Entries) > 0 {
		h.Entries[len(h.Entries)-1].Status = status
	}
}

// Pop removes and returns the most recent entry. The second result is false
// when the journal is already empty.
func (h *History) Pop() (Entry, bool) {
	if len(h.Entries) == 0 {
		return Entry{}, false
	}
	last := h.Entries[len(h.Entries)-1]
	h.Entries = h.Entries[:len(h.Entries)-1]
	return last, true
}
