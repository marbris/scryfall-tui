package deck

import (
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// A deck's primer: how to play it, in Markdown, beside its lists.
//
// A folder is a deck project — the list, the cards being considered, a
// development copy — so the primer belongs to the folder, as primer.md. A
// list at the top level has no folder of its own, and keeps its primer
// beside it under its own name. A list in a folder may still have one of
// its own (<name>.md), which then wins.

// PrimerExt is a primer's extension.
const PrimerExt = ".md"

// FolderPrimer is the primer of a folder.
const FolderPrimer = "primer" + PrimerExt

// PrimerOf is the primer a deck shows, as a path under the decks
// directory with forward slashes, or "" when it has none.
func PrimerOf(slug string) string {
	if own := slug + PrimerExt; fileExists(own) {
		return own
	}
	if dir := slugDir(slug); dir != "" {
		return FolderPrimerOf(dir)
	}
	return ""
}

// FolderPrimerOf is a folder's primer: its primer.md, or else the one .md
// file in it when there is just one. "" when it has none.
func FolderPrimerOf(folder string) string {
	if p := path.Join(folder, FolderPrimer); fileExists(p) {
		return p
	}
	if md := MarkdownIn(folder); len(md) == 1 {
		return md[0]
	}
	return ""
}

// MarkdownIn is the .md files directly in a folder, by name.
func MarkdownIn(folder string) []string {
	entries, err := os.ReadDir(filepath.Join(Dir(), filepath.FromSlash(folder)))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), PrimerExt) {
			out = append(out, path.Join(folder, e.Name()))
		}
	}
	sort.Strings(out)
	return out
}

// PrimerTarget is where writing a deck's primer goes: the one it shows,
// or else its folder's primer.md, or beside a top-level list.
func PrimerTarget(slug string) string {
	if p := PrimerOf(slug); p != "" {
		return p
	}
	if dir := slugDir(slug); dir != "" {
		return path.Join(dir, FolderPrimer)
	}
	return slug + PrimerExt
}

// FolderPrimerTarget is where writing a folder's primer goes.
func FolderPrimerTarget(folder string) string {
	if p := FolderPrimerOf(folder); p != "" {
		return p
	}
	return path.Join(folder, FolderPrimer)
}

// ReadPrimer is a primer's text.
func ReadPrimer(rel string) (string, error) {
	body, err := os.ReadFile(PrimerPath(rel))
	return string(body), err
}

// PrimerPath is where a primer is on disk.
func PrimerPath(rel string) string { return filepath.Join(Dir(), filepath.FromSlash(rel)) }

// RecordPrimer commits a primer after it was written: an empty one is
// removed, since nobody wrote anything.
func RecordPrimer(rel, message string) error {
	if body, err := os.ReadFile(PrimerPath(rel)); err == nil && strings.TrimSpace(string(body)) == "" {
		os.Remove(PrimerPath(rel))
	}
	if err := ensureRepo(); err != nil {
		return err
	}
	if _, err := git("add", "-A", "--", rel); err != nil {
		return err
	}
	if _, err := git("diff", "--cached", "--quiet", "--", rel); err == nil {
		return nil
	}
	_, err := git("commit", "-q", "-m", message, "--", rel)
	return err
}

func fileExists(rel string) bool {
	info, err := os.Stat(PrimerPath(rel))
	return err == nil && !info.IsDir()
}
