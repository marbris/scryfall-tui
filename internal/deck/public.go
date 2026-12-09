package deck

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"ttr/internal/config"
	"ttr/internal/paths"
)

// Public decks: lists anyone can read, in a public git repository of their
// own beside the private one your whole library syncs to.
//
// A folder is a public deck — every list and .md file in it, the primer
// among them — and a list at the top level is one on its own. Which ones are
// public is kept in the decks repository (public.json), so it travels with
// the decks to another machine. Publishing mirrors them into a clone of the
// public remote in the data directory (public/), one directory each, and
// commits and pushes: the public repository is Tutor's to write, and holds
// nothing but the public decks and an index of them in its README.

// PublicFile is the list of public decks, in the decks directory.
const PublicFile = "public.json"

type publicList struct {
	// Public is folder paths and top-level list slugs.
	Public []string `json:"public"`
}

// PublicDecks is the folders and top-level lists marked public.
func PublicDecks() []string {
	body, err := os.ReadFile(filepath.Join(Dir(), PublicFile))
	if err != nil {
		return nil
	}
	var p publicList
	if json.Unmarshal(body, &p) != nil {
		return nil
	}
	return p.Public
}

// IsPublic reports whether a folder or top-level list is public.
func IsPublic(what string) bool {
	for _, p := range PublicDecks() {
		if p == what {
			return true
		}
	}
	return false
}

// PublicUnit is what making a deck public publishes: the folder it's in,
// or the list itself at the top level.
func PublicUnit(slug string) string {
	if dir := slugDir(slug); dir != "" {
		return dir
	}
	return slug
}

// SetPublic marks a folder or top-level list public or not, and commits
// the mark.
func SetPublic(what string, public bool) error {
	list := PublicDecks()
	var out []string
	for _, p := range list {
		if p != what {
			out = append(out, p)
		}
	}
	if public {
		out = append(out, what)
	}
	sort.Strings(out)
	body, err := json.MarshalIndent(publicList{Public: out}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(Dir(), PublicFile), append(body, '\n'), 0644); err != nil {
		return err
	}
	verb := "Make " + what + " public"
	if !public {
		verb = "Make " + what + " private"
	}
	return RecordPrimer(PublicFile, verb)
}

// RenamePublic follows a folder or list that moved, so it stays public.
func RenamePublic(from, to string) error {
	if !IsPublic(from) {
		return nil
	}
	if err := SetPublic(from, false); err != nil {
		return err
	}
	return SetPublic(to, true)
}

// PublicRemote is the public repository's URL, if one is set.
func PublicRemote() (string, bool) {
	url := strings.TrimSpace(config.Load().Public)
	return url, url != ""
}

// ConnectPublic records the public remote. Nothing is pushed until the
// next sync.
func ConnectPublic(url string) error {
	url = strings.TrimSpace(url)
	c := config.Load()
	c.Public = url
	if err := config.Save(c); err != nil {
		return err
	}
	// A clone of another remote is no use: start again on the next publish.
	if have, err := gitAt(PublicDir(), "remote", "get-url", RemoteName); err == nil && strings.TrimSpace(have) != url {
		os.RemoveAll(PublicDir())
	}
	return nil
}

// PublicDir is the clone of the public repository.
func PublicDir() string { return filepath.Join(paths.Data(), "public") }

// PublishResult is what one publish did.
type PublishResult struct {
	Decks   int  // public decks in the repository
	Changed bool // whether anything was committed and pushed
}

// Summary is the publish in a few words.
func (r PublishResult) Summary() string {
	if !r.Changed {
		return fmt.Sprintf("public decks up to date (%d)", r.Decks)
	}
	return fmt.Sprintf("published %d public %s", r.Decks, plural("deck", r.Decks))
}

// readmeMark is in every README Tutor writes, so it knows the file is its
// own to write again.
const readmeMark = "<!-- written by Tutor (ttr): it lists the decks here, and rewrites this file when they change -->"

// Publish mirrors the public decks into the public repository and pushes it.
func Publish() (PublishResult, error) {
	var res PublishResult
	url, ok := PublicRemote()
	if !ok {
		return res, fmt.Errorf("no public repository — run `ttr sync public <url>`")
	}
	if !GitAvailable() {
		return res, fmt.Errorf("git isn't installed")
	}
	dir := PublicDir()
	if err := preparePublic(dir, url); err != nil {
		return res, err
	}

	// Everything but git's own files and a README of somebody else's goes,
	// and the public decks are copied in afresh: git sees only what changed.
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() == ".git" || (e.Name() == "README.md" && !ownReadme(dir)) {
			continue
		}
		os.RemoveAll(filepath.Join(dir, e.Name()))
	}
	type published struct{ name, dir string }
	var decks []published
	for _, unit := range PublicDecks() {
		files, name := publicFiles(unit)
		if len(files) == 0 {
			continue
		}
		for _, rel := range files {
			dest := filepath.Join(dir, filepath.FromSlash(unit), filepath.FromSlash(strings.TrimPrefix(rel, unitPrefix(unit))))
			if err := copyFile(filepath.Join(Dir(), filepath.FromSlash(rel)), dest); err != nil {
				return res, err
			}
		}
		decks = append(decks, published{name, unit})
	}
	res.Decks = len(decks)
	if ownReadme(dir) {
		var b strings.Builder
		b.WriteString(readmeMark + "\n\n# Decks\n\n")
		if len(decks) == 0 {
			b.WriteString("None yet.\n")
		}
		for _, d := range decks {
			fmt.Fprintf(&b, "- [%s](%s/)\n", d.name, d.dir)
		}
		b.WriteString("\nKept with [Tutor](https://github.com/marbris/tutor). In Tutor, paste this repository's URL into the lists panel's bar to follow these decks.\n")
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(b.String()), 0644); err != nil {
			return res, err
		}
	}

	if _, err := gitAt(dir, "add", "-A"); err != nil {
		return res, err
	}
	if _, err := gitAt(dir, "diff", "--cached", "--quiet"); err != nil {
		if _, err := gitAt(dir, "commit", "-q", "-m", "Update the public decks"); err != nil {
			return res, err
		}
		res.Changed = true
	}
	// Push whenever the remote is behind, a commit made by an earlier
	// publish that couldn't push included.
	if _, err := gitAt(dir, "rev-parse", "--verify", "HEAD"); err != nil {
		return res, nil
	}
	if ahead, _ := gitAt(dir, "rev-list", "--count", RemoteName+"/"+DefaultBranch+"..HEAD"); strings.TrimSpace(ahead) != "0" {
		if _, err := gitAt(dir, "push", "-u", RemoteName, "HEAD:"+DefaultBranch); err != nil {
			return res, err
		}
		res.Changed = true
	}
	return res, nil
}

// preparePublic makes dir a clone of url, up to date with it. Tutor is
// the only writer, so the remote's state simply wins.
func preparePublic(dir, url string) error {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		os.RemoveAll(dir)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if _, err := gitAt(dir, "init", "-q"); err != nil {
			return err
		}
		if _, err := gitAt(dir, "remote", "add", RemoteName, url); err != nil {
			return err
		}
		gitAt(dir, "symbolic-ref", "HEAD", "refs/heads/"+DefaultBranch)
	}
	if out, err := gitAt(dir, "config", "user.email"); err != nil || strings.TrimSpace(out) == "" {
		gitAt(dir, "config", "user.email", "ttr@localhost")
		gitAt(dir, "config", "user.name", "ttr")
	}
	// An empty remote has nothing to fetch: that is a first publish.
	if _, err := gitAt(dir, "fetch", "-q", RemoteName); err != nil {
		return fmt.Errorf("the public repository: %w", err)
	}
	ref := RemoteName + "/" + DefaultBranch
	if _, err := gitAt(dir, "rev-parse", "--verify", ref); err == nil {
		if _, err := gitAt(dir, "reset", "-q", "--hard", ref); err != nil {
			return err
		}
	}
	return nil
}

// ownReadme reports whether the README in dir is Tutor's, or missing.
func ownReadme(dir string) bool {
	body, err := os.ReadFile(filepath.Join(dir, "README.md"))
	return err != nil || strings.Contains(string(body), readmeMark)
}

// unitPrefix is what to strip from a file's path to get its place in the
// published deck: the folder for a folder, nothing for a top-level list.
func unitPrefix(unit string) string {
	if isFolder(unit) {
		return unit + "/"
	}
	return ""
}

func isFolder(unit string) bool {
	info, err := os.Stat(filepath.Join(Dir(), filepath.FromSlash(unit)))
	return err == nil && info.IsDir()
}

// publicFiles is the files a public deck publishes, under the decks
// directory, and the name to list it by: a folder's lists and .md files at
// any depth, named after its main list; a top-level list and its primer.
func publicFiles(unit string) (files []string, name string) {
	if !isFolder(unit) {
		if !Exists(unit) {
			return nil, ""
		}
		files = []string{unit + FileExt}
		if fileExists(unit + PrimerExt) {
			files = append(files, unit+PrimerExt)
		}
		d, err := Read(unit)
		if err != nil {
			return files, path.Base(unit)
		}
		return files, d.Name
	}
	root := filepath.Join(Dir(), filepath.FromSlash(unit))
	filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if strings.HasSuffix(p, FileExt) || strings.HasSuffix(p, PrimerExt) {
			rel, _ := filepath.Rel(Dir(), p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(files)
	return files, MainListName(unit)
}

// MainListName is what to call a folder's deck: its main list's name — the
// list named after the folder, or else the one with the shortest name.
func MainListName(folder string) string {
	slug := MainList(folder)
	if slug == "" {
		return path.Base(folder)
	}
	if d, err := Read(slug); err == nil && d.Name != "" {
		return d.Name
	}
	return path.Base(slug)
}

// MainList is a folder's main list: the one named after the folder, or
// else the one with the shortest name, which is the one the others add to
// (doran beside doran-considering). "" for a folder without lists.
func MainList(folder string) string {
	entries, err := os.ReadDir(filepath.Join(Dir(), filepath.FromSlash(folder)))
	if err != nil {
		return ""
	}
	best := ""
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), FileExt) {
			continue
		}
		base := strings.TrimSuffix(e.Name(), FileExt)
		if base == path.Base(folder) {
			return path.Join(folder, base)
		}
		if best == "" || len(base) < len(best) || (len(base) == len(best) && base < best) {
			best = base
		}
	}
	if best == "" {
		return ""
	}
	return path.Join(folder, best)
}

func copyFile(from, to string) error {
	body, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0755); err != nil {
		return err
	}
	return os.WriteFile(to, body, 0644)
}
