// Package state is the files Tutor keeps in the state directory: what it
// remembers between runs that is nobody's work (the decks are data, the
// settings config). Every file there is named below, so this is the one
// place to look for what the directory holds and what each file was called
// before.
//
// Each file is read leniently: one that is missing or can't be read is the
// same as an empty one, since all of it can be rebuilt by using Tutor. A
// file's fields are added to without a version number: an older ttr ignores
// a field it doesn't know, and a newer one reads a missing field as zero.
// When a file is renamed, its old name goes in Load's call and Save removes
// it once the new one is written.
package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"ttr/internal/paths"
)

// The files, by what reads them.
const (
	// Session is the panels, their lists and the statistics as you left
	// them (ui/session.go).
	Session = "session.json"
	// Queries is the search bar's history (ui/queryhistory.go).
	Queries = "queries.json"
	// Downloads is the bulk downloads turned off in the settings panel
	// (ui/downloads.go).
	Downloads = "downloads.json"
	// Printings is the printing chosen for each card with H and L
	// (ui/chosen.go).
	Printings = "printings.json"
	// GlobalTags is the lists pinned to the global tags (ui/globaltags.go).
	// It was TagLists until 8.0.0.
	GlobalTags = "globaltags.json"
	TagLists   = "taglists.json"
	// ComputedTags is the filters kept under a name with ctrl+t, shown with
	// the tags (ui/ctags.go). It was GlobalOtags, a list of Scryfall Tagger
	// tags, until 11.2.0; each of those is read as the filter otag:X.
	ComputedTags = "computedtags.json"
	GlobalOtags  = "globalotags.json"
	// ShareEditing is the link windows switch: there, it's on. Empty.
	ShareEditing = "share-editing"
	// Editing is the deck every linked ttr edits (ui/share.go).
	Editing = "editing.json"
	// Refresh is when each kind of cached file was last refreshed, so a
	// kept copy from before then is due (cache/due.go).
	Refresh = "refresh.json"
	// Launcher says the desktop launcher was made, and for which binary
	// (launcher). Plain text.
	Launcher = "launcher"
)

// Path is where a state file is, whether or not it is there.
func Path(name string) string { return filepath.Join(paths.State(), name) }

// Load reads a state file into v, or failing that the first of its older
// names that is there. It reports whether one was read: a file that is
// missing or isn't JSON leaves v as it was.
func Load(v any, name string, older ...string) bool {
	for _, n := range append([]string{name}, older...) {
		body, err := os.ReadFile(Path(n))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		return err == nil && json.Unmarshal(body, v) == nil
	}
	return false
}

// Save writes v to a state file, all at once: it goes to a file beside it
// and is renamed over it, so another ttr reading it, or a crash, never
// sees half of it. The older names given are removed once it's written.
func Save(v any, name string, older ...string) error {
	body, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := WriteFile(name, body); err != nil {
		return err
	}
	for _, n := range older {
		os.Remove(Path(n))
	}
	return nil
}

// WriteFile writes a state file's bytes all at once, as Save does.
func WriteFile(name string, body []byte) error {
	dir := paths.State()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, name+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), Path(name))
}

// Exists reports whether a state file is there.
func Exists(name string) bool {
	_, err := os.Stat(Path(name))
	return err == nil
}

// Remove deletes a state file. One that isn't there is no error.
func Remove(name string) error {
	if err := os.Remove(Path(name)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
