package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/sasmaq/incrmit/internal/files"
	"github.com/sasmaq/incrmit/internal/history"
)

// A bump and its undo name an occurrence by its version and, where there is
// one, its key. That is enough to find what to bump, but not always to find it
// again afterward, since the bump changes the version. This file holds the two
// checks that keep a bump from losing track of what it wrote: planReversal
// runs while a bump is planned, and narrowReverts while its undo is.

// planReversal looks at each file as the bump will leave it and makes sure a
// later run can still tell what the bump wrote there. It runs once the bump is
// planned and before anything is written, --dry-run included. label names the
// bump for messages.
//
// Three things can go wrong. Two entries can reach one version, as a major bump
// takes 1.2.3 and 1.9.0 both to 2.0.0. Where nothing else tells them apart (see
// clash) the config would list one entry twice, or two entries claiming one
// occurrence. No command accepts either, undo included, so the bump is refused.
//
// A text key can hold a version another entry bumps, as "1.2.3 -> " does. The
// bump then changes the text the key is matched against, and neither the next
// bump nor undo would find the key's version, so that is refused too.
//
// Or the file can already hold the version an entry reaches, in text the entry
// does not own. That bump is an ordinary one and goes ahead, but undo could
// not tell its occurrences from the ones that were there first, so their
// positions are recorded for the journal.
func planReversal(groups []fileGroup, label string, stderr io.Writer) int {
	for i := range groups {
		g := &groups[i]
		if g.namedByPath() {
			continue
		}
		bumps := make([]files.Replacement, len(g.entries))
		for i, e := range g.entries {
			bumps[i] = e.replacement()
		}
		_, wrote := files.Places(g.data, g.cands, bumps)
		if i, ok := g.changedKey(wrote); ok {
			fprintf(stderr, "incrmit: config: a %s changes the text %s finds its version by in %s, so no later run could find it; give it a key that holds no version this bump moves\n",
				label, g.entries[i].name(), displayName(g.display))
			return ExitError
		}
		if !g.mayLoseTrack() {
			continue
		}
		loc, err := g.parser.Locate(g.updated)
		if err != nil {
			fprintf(stderr, "incrmit: %s: a %s would leave it unreadable: %v\n", displayName(g.display), label, err)
			return classify(err)
		}
		back := make([]files.Replacement, len(g.entries))
		for i, e := range g.entries {
			if back[i], err = claimed(loc, e.key, e.newVer, e.oldVer); err != nil {
				fprintf(stderr, "incrmit: %s: %v\n", displayName(g.display), err)
				return classify(err)
			}
		}
		if i, j, ok := clash(g.updated, loc.Candidates, back); ok {
			fprintf(stderr, "incrmit: config: a %s takes %s and %s both to %s in %s, where no later run could tell them apart; remove one, or give each a key that names its own occurrence\n",
				label, g.entries[i].name(), g.entries[j].name(), g.entries[i].newVer, displayName(g.display))
			return ExitError
		}
		found, _ := files.Places(g.updated, loc.Candidates, back)
		g.recordOccurrences(wrote, found)
	}
	return ExitOK
}

// namedByPath reports whether every one of g's entries has a key path, as each
// entry discover writes for a JSON, TOML, or YAML file does. Such entries cannot
// lose track of what they wrote: a path names one value, whatever version it
// holds, a bump never rewrites the keys it is made of, and two entries with one
// path were refused when the file was read (checkClaims).
func (g *fileGroup) namedByPath() bool {
	return g.parser != files.ParserText && !slices.ContainsFunc(g.entries, func(e entryPlan) bool { return e.key == nil })
}

// changedKey returns the index of the first of g's entries whose key no longer
// comes right before an occurrence the bump wrote for it. Only a text key can
// change, since it is matched against the file's bytes: a path names keys, which
// a bump never rewrites. wrote holds each entry's offsets in the bumped file.
func (g *fileGroup) changedKey(wrote [][]int) (int, bool) {
	if g.parser != files.ParserText {
		return 0, false
	}
	for i, e := range g.entries {
		if e.key == nil {
			continue
		}
		for _, start := range wrote[i] {
			if !bytes.HasSuffix(g.updated[:start], []byte(e.key.Raw())) {
				return i, true
			}
		}
	}
	return 0, false
}

// mayLoseTrack reports whether the bumped file has to be read again to check
// g: two of its entries reach one version, or g held the version one of them
// reaches before the bump. Without either, the only occurrences of an entry's
// new version are the ones the bump writes.
func (g *fileGroup) mayLoseTrack() bool {
	reached := make(map[string]bool, len(g.entries))
	for _, e := range g.entries {
		tok := e.newVer.String()
		if reached[tok] || bytes.Contains(g.data, []byte(tok)) {
			return true
		}
		reached[tok] = true
	}
	return false
}

// clash returns the first two of back, one file's entries at the versions a
// bump takes them to, that a later run could not tell apart: two without a key
// at one version, which the config would list twice, or two that would claim
// one occurrence of it where at least one has a key (files.Overlap), which a
// bump refuses. Two keys that name different occurrences are no clash. i < j.
func clash(data []byte, cands []files.Candidate, back []files.Replacement) (i, j int, ok bool) {
	bare := make(map[string]int, len(back))
	for j, r := range back {
		if r.Keyed {
			continue
		}
		v := r.Old.String()
		if i, dup := bare[v]; dup {
			return i, j, true
		}
		bare[v] = j
	}
	i, j, _, ok = files.Overlap(data, cands, back)
	return i, j, ok
}

// recordOccurrences sets what the journal records of which occurrences each of
// g's entries wrote: nothing when the ones undo would find are exactly the ones
// the bump wrote, for every entry, and otherwise each entry's positions among
// those it would find. wrote and found hold their offsets in the bumped file,
// per entry.
//
// The positions are recorded for all of the file's entries or none, because
// undo finds occurrences for all of them at once (files.Places): an entry left
// without positions could take an occurrence another one's positions leave out.
//
// An occurrence the bump wrote that undo would not find at all has no position.
// That takes a new token running on into the bytes after it, a limit of the
// rewrite documented in doc/DEVELOPMENT.md section 12.1, and undo refuses such a
// file as changed, so nothing is recorded.
func (g *fileGroup) recordOccurrences(wrote, found [][]int) {
	if slices.EqualFunc(wrote, found, slices.Equal[[]int]) {
		return
	}
	positions := make([][]int, len(wrote))
	for i := range wrote {
		for _, start := range wrote[i] {
			n, ok := slices.BinarySearch(found[i], start)
			if !ok {
				return
			}
			positions[i] = append(positions[i], n+1)
		}
	}
	for i := range g.entries {
		g.entries[i].occurrences, g.entries[i].of = positions[i], len(found[i])
	}
}

// narrowReverts limits back, the replacements that revert changes in the file
// data, to the occurrences the journal says the bump wrote, for the changes it
// records positions for (see history.Change). loc is what the file's parser
// found in data.
//
// The positions mean something only among as many occurrences as the bump left.
// Where the file holds another number of them, the replacement is made to
// rewrite nothing, which the caller reads as the version missing, and miscount
// says how many there are, unless there are none, which the caller already has
// words for. Positions that could name nothing in any file are an error, since
// the journal is not trusted input.
func narrowReverts(data []byte, loc *files.Located, changes []history.Change, back []files.Replacement) (miscount, err error) {
	if !slices.ContainsFunc(changes, func(c history.Change) bool { return c.Of != 0 || len(c.Occurrences) > 0 }) {
		return nil, nil
	}
	found, _ := files.Places(data, loc.Candidates, back)
	for i, c := range changes {
		if c.Of == 0 && len(c.Occurrences) == 0 {
			continue
		}
		if err := checkOccurrences(c); err != nil {
			return nil, err
		}
		r := &back[i]
		r.Keyed, r.At = true, nil
		if n := len(found[i]); n != c.Of {
			if miscount == nil && n > 0 {
				miscount = fmt.Errorf("holds %s in %d place(s), and the last bump left it in %d, so which of them it wrote cannot be told", c.New, n, c.Of)
			}
			continue
		}
		for _, pos := range c.Occurrences {
			r.At = append(r.At, found[i][pos-1])
		}
	}
	return miscount, nil
}

// checkOccurrences reports what is wrong with the positions c records: they
// must be there, in order, each once, and none past the last of c.Of.
func checkOccurrences(c history.Change) error {
	const bad = "the journal records occurrences it cannot use: "
	if len(c.Occurrences) == 0 {
		return errors.New(bad + "a total but no positions")
	}
	prev := 0
	for _, pos := range c.Occurrences {
		if pos <= prev || pos > c.Of {
			return fmt.Errorf(bad+"positions %v of %d", c.Occurrences, c.Of)
		}
		prev = pos
	}
	return nil
}
