package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/sasmaq/incrmit/internal/config"
	"github.com/sasmaq/incrmit/internal/files"
	"github.com/sasmaq/incrmit/internal/history"
	"github.com/sasmaq/incrmit/internal/version"
)

// These tests check that a bump never leaves a project it cannot take back.
// A bump used to do so in three ways, each with exit 0. Two entries of one file
// could reach one version, which wrote a config that no command would load,
// `undo` included. A text key could hold a version another entry bumped, so
// that nothing found the key's version again. And a file that already held the
// version a bump wrote had that text reverted too, because undo went by version
// alone.

// entryBody renders one [[files]] entry, without a key when key is "".
func entryBody(path, version, key string) string {
	e := fmt.Sprintf("[[files]]\npath = %q\nversion = %q\n", path, version)
	if key != "" {
		e += "key = " + tomlString(key) + "\n"
	}
	return e
}

// tracked returns dir's config entries as "path version key".
func tracked(t *testing.T, dir string) []string {
	t.Helper()
	cfg, err := config.Load(filepath.Join(dir, config.DefaultPath))
	if err != nil {
		t.Fatalf("loading the config: %v", err)
	}
	var out []string
	for _, f := range cfg.Files {
		out = append(out, strings.TrimSpace(f.Path+" "+f.Token()+" "+f.KeyText()))
	}
	return out
}

// A bump that would leave two entries no later run could tell apart is refused
// while planning, by --dry-run too, with nothing written.
func TestBumpRefusesEntriesReachingOneVersion(t *testing.T) {
	tests := []struct {
		name, file, content, cfg string
		args                     []string
		want                     string
	}{
		{
			name: "major, no keys", file: "README.md",
			content: "Install 1.2.3.\nRequires Node 1.9.0 or newer.\n",
			cfg:     entryBody("README.md", "1.2.3", "") + entryBody("README.md", "1.9.0", ""),
			args:    []string{"--major"},
			want:    "a major bump takes files[0] (no key) and files[1] (no key) both to 2.0.0 in README.md",
		},
		{
			name: "minor, no keys", file: "V.txt",
			content: "app 1.2.3\nlib 1.2.4\n",
			cfg:     entryBody("V.txt", "1.2.3", "") + entryBody("V.txt", "1.2.4", ""),
			args:    []string{"--minor"},
			want:    "a minor bump takes files[0] (no key) and files[1] (no key) both to 1.3.0 in V.txt",
		},
		{
			name: "patch, a release and its prerelease", file: "V.txt",
			content: "now 1.2.3\nwas 1.2.3-rc.1\n",
			cfg:     entryBody("V.txt", "1.2.3", "") + entryBody("V.txt", "1.2.3-rc.1", ""),
			want:    "a patch bump takes files[0] (no key) and files[1] (no key) both to 1.2.4 in V.txt",
		},
		{
			// The config would load, but the next bump would find the entry
			// without a key claiming the keyed one's occurrence.
			name: "major, one key", file: "package.json",
			content: "{\"version\": \"1.2.3\", \"engines\": {\"node\": \"1.9.0\"}}\n",
			cfg:     entryBody("package.json", "1.9.0", "") + entryBody("package.json", "1.2.3", "version"),
			args:    []string{"--major"},
			want:    "a major bump takes files[0] (no key) and files[1] (key version) both to 2.0.0 in package.json",
		},
		{
			// "version " also comes before the occurrence "my version " names.
			name: "major, one text key inside the other", file: "V.txt",
			content: "my version 1.2.3\nversion 1.9.0\n",
			cfg:     entryBody("V.txt", "1.2.3", "my version ") + entryBody("V.txt", "1.9.0", "version "),
			args:    []string{"--major"},
			want:    "a major bump takes files[0] (key \"my version \") and files[1] (key \"version \") both to 2.0.0 in V.txt",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := project(t, tt.cfg, map[string]string{tt.file: tt.content})
			start := snapshotProject(t, dir)
			want := "incrmit: config: " + tt.want + ", where no later run could tell them apart; remove one, or give each a key that names its own occurrence\n"
			for _, args := range [][]string{append([]string{"--dry-run"}, tt.args...), tt.args} {
				code, stdout, stderr := runMain(t, dir, args...)
				if code != ExitError || stdout != "" || stderr != want {
					t.Errorf("%v: exit %d, stdout %q, stderr %q, want exit %d and %q", args, code, stdout, stderr, ExitError, want)
				}
				assertSnapshot(t, dir, start, "after the refused bump")
			}
		})
	}
}

// A text key that holds a version the bump moves would match nothing after it,
// for the next bump and for undo alike, so the bump is refused. The same key
// without the version is fine.
func TestBumpRefusesToChangeAKeysText(t *testing.T) {
	const notes = "current 1.2.3\nupgrade 1.2.3 -> 1.3.0\n"
	body := func(key string) string {
		return entryBody("N.md", "1.2.3", "") + entryBody("N.md", "1.3.0", key)
	}
	dir := project(t, body("1.2.3 -> "), map[string]string{"N.md": notes})
	start := snapshotProject(t, dir)
	want := "incrmit: config: a patch bump changes the text files[1] (key \"1.2.3 -> \") finds its version by in N.md, so no later run could find it; give it a key that holds no version this bump moves\n"
	for _, args := range [][]string{{"--dry-run"}, nil} {
		code, stdout, stderr := runMain(t, dir, args...)
		if code != ExitError || stdout != "" || stderr != want {
			t.Errorf("%v: exit %d, stdout %q, stderr %q, want exit %d and %q", args, code, stdout, stderr, ExitError, want)
		}
		assertSnapshot(t, dir, start, "after the refused bump")
	}

	dir = project(t, body(" -> "), map[string]string{"N.md": notes})
	for _, args := range [][]string{nil, nil, {"undo"}, {"undo"}} {
		if code, _, stderr := runMain(t, dir, args...); code != ExitOK {
			t.Fatalf("%v: exit = %d, stderr = %q", args, code, stderr)
		}
	}
	if got := readFile(t, filepath.Join(dir, "N.md")); got != notes {
		t.Errorf("N.md after two bumps and two undos = %q, want %q", got, notes)
	}
}

// The way a user meets it, and the way out the message gives: discover lists
// both of a README's versions, the major bump is refused, and keys that name
// each occurrence let it through, to one version and back to two.
func TestKeysLetEntriesReachOneVersion(t *testing.T) {
	const readme = "Install 1.2.3.\nRequires Node 1.9.0 or newer.\n"
	dir := project(t, "", map[string]string{"README.md": readme})
	if code, _, stderr := runMain(t, dir, "discover"); code != ExitOK {
		t.Fatalf("discover exit = %d, stderr = %q", code, stderr)
	}
	if code, _, _ := runMain(t, dir, "--major"); code != ExitError {
		t.Fatalf("major bump exit = %d, want it refused with %d", code, ExitError)
	}

	cfg := entryBody("README.md", "1.2.3", "Install ") + entryBody("README.md", "1.9.0", "Requires Node ")
	if err := os.WriteFile(filepath.Join(dir, config.DefaultPath), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runMain(t, dir, "--major"); code != ExitOK {
		t.Fatalf("keyed major bump exit = %d, stderr = %q", code, stderr)
	}
	if got, want := readFile(t, filepath.Join(dir, "README.md")), "Install 2.0.0.\nRequires Node 2.0.0 or newer.\n"; got != want {
		t.Errorf("README.md = %q, want %q", got, want)
	}
	if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
		t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
	}
	if got := readFile(t, filepath.Join(dir, "README.md")); got != readme {
		t.Errorf("README.md after undo = %q, want %q", got, readme)
	}
	want := []string{"README.md 1.2.3 Install", "README.md 1.9.0 Requires Node"}
	if got := tracked(t, dir); !slices.Equal(got, want) {
		t.Errorf("config after undo lists %q, want %q", got, want)
	}
}

// Key paths tell entries apart whatever version they hold, so entries that have
// them reach one version, or one the file holds already, with nothing to refuse
// and nothing extra to record, and undo puts each back.
func TestKeyPathsNeedNoOccurrences(t *testing.T) {
	const chart = "version: 1.2.3\nappVersion: 1.2.9\ndependencies:\n  - version: 1.3.0\n"
	cfg := entryBody("Chart.yaml", "1.2.3", "version") + entryBody("Chart.yaml", "1.2.9", "appVersion")
	dir := project(t, cfg, map[string]string{"Chart.yaml": chart})
	path := filepath.Join(dir, "Chart.yaml")
	if code, _, stderr := runMain(t, dir, "--minor"); code != ExitOK {
		t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
	}
	if got, want := readFile(t, path), "version: 1.3.0\nappVersion: 1.3.0\ndependencies:\n  - version: 1.3.0\n"; got != want {
		t.Errorf("Chart.yaml = %q, want %q", got, want)
	}
	for _, c := range latestEntry(t, dir).Changes {
		if c.Occurrences != nil || c.Of != 0 {
			t.Errorf("journal records occurrences %v of %d for key %s", c.Occurrences, c.Of, c.Key)
		}
	}
	if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
		t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
	}
	if got := readFile(t, path); got != chart {
		t.Errorf("Chart.yaml after undo = %q, want %q", got, chart)
	}
}

// heldAlready are files that hold the version a patch bump of their entry
// writes before it runs, in text the entry does not own.
var heldAlready = []struct {
	name, file, before, after, version, key string
	occurrences                             []int // what the journal records
	of                                      int
}{
	{
		name: "after the entry's", file: "V.txt", version: "1.2.3",
		before: "app 1.2.3\nneeds lib 1.2.4\n", after: "app 1.2.4\nneeds lib 1.2.4\n",
		occurrences: []int{1}, of: 2,
	},
	{
		name: "on both sides of the entry's", file: "V.txt", version: "1.2.3",
		before: "lib 1.2.4\napp 1.2.3, 1.2.3\nlib 1.2.4\n", after: "lib 1.2.4\napp 1.2.4, 1.2.4\nlib 1.2.4\n",
		occurrences: []int{2, 3}, of: 4,
	},
	{
		name: "after the entry's text key", file: "V.txt", version: "1.2.3", key: "app ",
		before: "app 1.2.4 is next\napp 1.2.3\n", after: "app 1.2.4 is next\napp 1.2.4\n",
		occurrences: []int{2}, of: 2,
	},
	{
		name: "in JSON", file: "package.json", version: "1.2.3",
		before:      "{\"version\": \"1.2.3\", \"dependencies\": {\"left-pad\": \"1.2.4\"}}\n",
		after:       "{\"version\": \"1.2.4\", \"dependencies\": {\"left-pad\": \"1.2.4\"}}\n",
		occurrences: []int{1}, of: 2,
	},
}

// undo reverts the occurrences the bump wrote and leaves the ones that held
// the new version already, which the journal tells apart by position.
func TestUndoKeepsWhatTheBumpDidNotWrite(t *testing.T) {
	for _, tt := range heldAlready {
		t.Run(tt.name, func(t *testing.T) {
			dir := project(t, entryBody(tt.file, tt.version, tt.key), map[string]string{tt.file: tt.before})
			path := filepath.Join(dir, tt.file)
			if code, _, stderr := runMain(t, dir); code != ExitOK {
				t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
			}
			if got := readFile(t, path); got != tt.after {
				t.Fatalf("%s after the bump = %q, want %q", tt.file, got, tt.after)
			}
			change := latestEntry(t, dir).Changes[0]
			if !slices.Equal(change.Occurrences, tt.occurrences) || change.Of != tt.of {
				t.Errorf("journal records occurrences %v of %d, want %v of %d", change.Occurrences, change.Of, tt.occurrences, tt.of)
			}
			if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
				t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
			}
			if got := readFile(t, path); got != tt.before {
				t.Errorf("%s after undo = %q, want %q", tt.file, got, tt.before)
			}
			if got, want := tracked(t, dir), []string{strings.TrimSpace(tt.file + " 1.2.3 " + tt.key)}; !slices.Equal(got, want) {
				t.Errorf("config after undo lists %q, want %q", got, want)
			}
		})
	}
}

// A later bump moves every occurrence of its version, the one that was there
// first included, as an entry without a key always does. Each undo still takes
// back exactly its own bump.
func TestUndoWalksBackPastAVersionAlreadyHeld(t *testing.T) {
	dir := project(t, entryBody("V.txt", "1.2.2", ""), map[string]string{"V.txt": "app 1.2.2\nlib 1.2.4\n"})
	var steps []map[string]string
	for _, want := range []string{"app 1.2.3\nlib 1.2.4\n", "app 1.2.4\nlib 1.2.4\n", "app 1.2.5\nlib 1.2.5\n"} {
		if code, _, stderr := runMain(t, dir); code != ExitOK {
			t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
		}
		if got := readFile(t, filepath.Join(dir, "V.txt")); got != want {
			t.Fatalf("V.txt = %q, want %q", got, want)
		}
		steps = append(steps, snapshotProject(t, dir))
	}
	for i := len(steps) - 2; i >= 0; i-- {
		if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
			t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
		}
		assertSnapshot(t, dir, steps[i], fmt.Sprintf("after undoing back to bump %d", i+1))
	}
}

// Positions are recorded only where they are needed, so an ordinary bump's
// journal reads as it always has. Two versions that follow each other are
// ordinary: the bump moves every 1.2.4 away as it writes new ones.
func TestJournalOmitsOccurrencesWhenNoneAreAmbiguous(t *testing.T) {
	cfg := entryBody("V.txt", "1.2.3", "") + entryBody("V.txt", "1.2.4", "")
	dir := project(t, cfg, map[string]string{"V.txt": "app 1.2.3\nlib 1.2.4\n"})
	if code, _, stderr := runMain(t, dir); code != ExitOK {
		t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
	}
	if journal := readFile(t, stateFile(dir)); strings.Contains(journal, "occurrences") || strings.Contains(journal, "of =") {
		t.Errorf("journal records occurrences no undo needs:\n%s", journal)
	}
	if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
		t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
	}
	if got, want := readFile(t, filepath.Join(dir, "V.txt")), "app 1.2.3\nlib 1.2.4\n"; got != want {
		t.Errorf("V.txt after undo = %q, want %q", got, want)
	}
}

// Positions count the occurrences the bump left, so a file that holds another
// number of them since is refused: which ones the bump wrote cannot be told.
func TestUndoRefusesWhenOccurrencesWereAddedOrRemoved(t *testing.T) {
	tests := []struct {
		name, key, edited, want string
	}{
		{"one added", "", "new 1.2.4\napp 1.2.4\nneeds lib 1.2.4\n",
			"incrmit: V.txt: holds 1.2.4 in 3 place(s), and the last bump left it in 2, so which of them it wrote cannot be told; the file was changed since (refusing to undo)\n"},
		{"one removed", "", "app 1.2.4\n",
			"incrmit: V.txt: holds 1.2.4 in 1 place(s), and the last bump left it in 2, so which of them it wrote cannot be told; the file was changed since (refusing to undo)\n"},
		{"all removed", "", "app 9.9.9\n",
			"incrmit: V.txt: expected version 1.2.4 from the last bump is no longer present; the file was changed since (refusing to undo)\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := project(t, entryBody("V.txt", "1.2.3", tt.key), map[string]string{"V.txt": "app 1.2.3\nneeds lib 1.2.4\n"})
			if code, _, stderr := runMain(t, dir); code != ExitOK {
				t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
			}
			if err := os.WriteFile(filepath.Join(dir, "V.txt"), []byte(tt.edited), 0o644); err != nil {
				t.Fatal(err)
			}
			start := snapshotProject(t, dir)
			for _, args := range [][]string{{"undo", "--dry-run"}, {"undo"}} {
				code, _, stderr := runMain(t, dir, args...)
				if code != ExitError || stderr != tt.want {
					t.Errorf("%v: exit %d, stderr %q, want exit %d and %q", args, code, stderr, ExitError, tt.want)
				}
				assertSnapshot(t, dir, start, "after the refused undo")
			}
		})
	}
}

// Text the file held already stays put when other lines change around it:
// positions count occurrences, not bytes.
func TestUndoFindsOccurrencesInAnEditedFile(t *testing.T) {
	dir := project(t, entryBody("V.txt", "1.2.3", ""), map[string]string{"V.txt": "needs lib 1.2.4\napp 1.2.3\n"})
	if code, _, stderr := runMain(t, dir); code != ExitOK {
		t.Fatalf("bump exit = %d, stderr = %q", code, stderr)
	}
	edited := "# A title added since the bump\n\nneeds lib 1.2.4\n\napp 1.2.4\n"
	if err := os.WriteFile(filepath.Join(dir, "V.txt"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
		t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
	}
	want := "# A title added since the bump\n\nneeds lib 1.2.4\n\napp 1.2.3\n"
	if got := readFile(t, filepath.Join(dir, "V.txt")); got != want {
		t.Errorf("V.txt after undo = %q, want %q", got, want)
	}
}

// A bump that dies at any of its writes is finished by undo when a target held
// the new version already. An untouched target then holds both versions, which
// undo used to refuse, leaving a project that could go neither way.
func TestUndoFinishesACrashedBumpOfAVersionAlreadyHeld(t *testing.T) {
	const a, b = "app 1.2.2\nlib 1.2.4\n", "lib 1.2.4\napp 1.2.2\n"
	for at := 1; at <= 3; at++ { // a, b, then the config
		t.Run(fmt.Sprintf("at write %d", at), func(t *testing.T) {
			cfg := entryBody("a", "1.2.2", "") + entryBody("b", "1.2.2", "")
			dir := project(t, cfg, map[string]string{"a": a, "b": b})
			if code, _, stderr := runMain(t, dir); code != ExitOK {
				t.Fatalf("setup bump exit = %d, stderr = %q", code, stderr)
			}
			start := snapshotProject(t, dir)

			heal := faultWrites(t, func(seq int, _ string) error {
				if seq == at {
					panic(crash{})
				}
				return nil
			})
			runCrashing(t, dir)
			heal()
			if e := latestEntry(t, dir); e.Status != history.StatusPending {
				t.Fatalf("newest entry status = %q, want %q", e.Status, history.StatusPending)
			}
			if code, _, stderr := runMain(t, dir, "undo"); code != ExitOK {
				t.Fatalf("undo exit = %d, stderr = %q", code, stderr)
			}
			assertSnapshot(t, dir, start, "after the undo")
		})
	}
}

// The journal is not trusted input, so positions that name nothing are refused
// rather than indexed with.
func TestUndoRefusesOccurrencesThatNameNothing(t *testing.T) {
	for _, rec := range []string{
		"occurrences = [0]\nof = 2",
		"occurrences = [-1]\nof = 2",
		"occurrences = [3]\nof = 2",
		"occurrences = [2, 1]\nof = 2",
		"occurrences = [1, 1]\nof = 2",
		"occurrences = [1]",
		"occurrences = [1]\nof = -2",
		"of = 2",
	} {
		t.Run(strings.ReplaceAll(rec, "\n", ", "), func(t *testing.T) {
			dir := project(t, entryBody("V.txt", "1.2.4", ""), map[string]string{"V.txt": "app 1.2.4\nlib 1.2.4\n"})
			writeJournal(t, dir, "[[entries]]\ntimestamp = 2026-10-17T00:00:00Z\nstatus = \"complete\"\n\n"+
				"[[entries.changes]]\npath = \"V.txt\"\nold = \"1.2.3\"\nnew = \"1.2.4\"\n"+rec+"\n")
			start := snapshotProject(t, dir)
			code, _, stderr := runMain(t, dir, "undo")
			if want := "incrmit: V.txt: the journal records occurrences it cannot use: "; code != ExitError || !strings.HasPrefix(stderr, want) {
				t.Errorf("exit %d, stderr %q, want exit %d and it to start %q", code, stderr, ExitError, want)
			}
			assertSnapshot(t, dir, start, "after the refused undo")
		})
	}
}

// FuzzBumpUndo checks what the cases above are examples of, over any text and
// any entries for the versions in it: a bump is refused, or it leaves a config
// the next run accepts and an undo that restores every byte. The first 16
// candidates get an entry each where entries has their bit, with the few bytes
// before them on their line as its key where keyed does.
//
// A token that runs on into the bytes after it once written is left out. It is
// the rewrite's documented limit (doc/DEVELOPMENT.md section 12.1), and no
// occurrence is there for a later run to find.
func FuzzBumpUndo(f *testing.F) {
	f.Add("app 1.2.3\nneeds lib 1.2.4\n", uint16(1), uint16(0), uint8(2))
	f.Add("app 1.2.3\nneeds lib 1.2.4\n", uint16(3), uint16(0), uint8(1))
	f.Add("app 1.2.3\nneeds lib 1.2.4\n", uint16(3), uint16(3), uint8(1))
	f.Add("app 1.2.4 is next\napp 1.2.3\n", uint16(2), uint16(2), uint8(2))
	f.Add("app-1.2.3-rc.1.zip 1.2.3-rc.1 1.2.4 v1.2.4\n", uint16(2), uint16(0), uint8(2))
	f.Add("1.2.3 1.2.4 1.2.3 1.2.5 1.2.4", uint16(3), uint16(0), uint8(2))
	f.Add("a 1.2.3-rc.1\nb 1.2.3\nc 1.2.4\n", uint16(3), uint16(1), uint8(2))

	f.Fuzz(func(t *testing.T, body string, entries, keyed uint16, part uint8) {
		dir := t.TempDir()
		write := func(name string, data []byte) {
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("V.txt", []byte(body))

		var cfg config.Config
		listed := make(map[string]bool)
		for i, c := range files.TextCandidates([]byte(body)) {
			if i >= 16 || entries>>i&1 == 0 {
				continue
			}
			e := config.EntryFor("V.txt", c.Version)
			if keyed>>i&1 == 1 {
				key := body[max(0, c.Start-4):c.Start]
				key = key[strings.LastIndexAny(key, "\r\n")+1:]
				if key != "" && utf8.ValidString(key) {
					e.Key = &key
				}
			}
			if id := e.Token() + "\x00" + e.KeyText(); !listed[id] {
				listed[id] = true
				cfg.Files = append(cfg.Files, e)
			}
		}
		if len(cfg.Files) == 0 {
			return
		}
		plan := func(data []byte) ([]fileGroup, int, string) {
			write(config.DefaultPath, data)
			var stderr bytes.Buffer
			targets, _, _, err := resolveTargets(filepath.Join(dir, config.DefaultPath), "", nil)
			if err != nil {
				return nil, ExitError, err.Error()
			}
			bump := []bumpFunc{version.Version.BumpMajor, version.Version.BumpMinor, version.Version.BumpPatch}[part%3]
			groups, code := planGroups(targets, bump, 0, &stderr)
			return groups, code, stderr.String()
		}
		data, err := config.Marshal(&cfg)
		if err != nil {
			t.Fatal(err)
		}
		groups, code, _ := plan(data)
		if code != ExitOK {
			return // a component at its ceiling, or entries that clash already
		}
		g := groups[0]

		var stderr bytes.Buffer
		if code := planReversal(groups, "bump", &stderr); code != ExitOK {
			if strings.Contains(stderr.String(), "changes the text") {
				return
			}
			reached := make(map[string]bool)
			for _, e := range g.entries {
				if reached[e.newVer.String()] {
					return
				}
				reached[e.newVer.String()] = true
			}
			t.Fatalf("refused a bump whose entries reach different versions: %s", stderr.String())
		}

		// Leave out a token that ran on into what follows it.
		bumps := make([]files.Replacement, len(g.entries))
		for i, e := range g.entries {
			bumps[i] = e.replacement()
		}
		_, wrote := files.Places(g.data, g.cands, bumps)
		for i, e := range g.entries {
			there, _ := files.Places(g.updated, files.TextCandidates(g.updated), []files.Replacement{{Old: e.newVer, New: e.oldVer}})
			for _, start := range wrote[i] {
				if !slices.Contains(there[0], start) {
					return
				}
			}
		}

		write("V.txt", g.updated)
		next, err := bumpedConfig(groups, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, code, msg := plan(next); code != ExitOK && !strings.Contains(msg, "cannot bump the") {
			t.Fatalf("the bump left a project the next one refuses: %s\nconfig:\n%s\nfile: %q", msg, next, g.updated)
		}
		back, code := planReverts(history.Entry{Changes: plannedChanges(groups)}, dir, &stderr)
		if code != ExitOK {
			t.Fatalf("undo refused what the bump wrote: %s\nconfig:\n%s\nfile: %q", stderr.String(), data, body)
		}
		if got := string(back[0].updated); got != body {
			t.Fatalf("undo gave %q\nwant %q\nafter a bump that wrote %q with config:\n%s", got, body, g.updated, data)
		}
	})
}
