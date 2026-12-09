package deck

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ttr/internal/paths"
)

// Following somebody's public decks in a git repository — one that Tutor
// publishes to (public.go), or any repository of .list files.
//
// A followed repository is a shallow clone in the data directory
// (remotes/), fetched again when the lists panel opens. Its decks are its
// directories that hold lists, each with whatever primer is beside them. A
// deck can be followed on its own, and then sits at the top of the remote
// folder; it is read from the same clone, so the clone stays while any deck
// in it is followed.

// Repo is a followed repository.
type Repo struct {
	URL string `json:"url"`
}

// RepoDeck is a deck followed out of a repository: the directory in it.
type RepoDeck struct {
	URL  string `json:"url"`
	Path string `json:"path"`
}

// AddRepo follows a repository, once.
func (b *Bookmarks) AddRepo(url string) {
	for _, r := range b.Repos {
		if r.URL == url {
			return
		}
	}
	b.Repos = append(b.Repos, Repo{URL: url})
}

// RemoveRepo stops following a repository.
func (b *Bookmarks) RemoveRepo(url string) {
	var out []Repo
	for _, r := range b.Repos {
		if r.URL != url {
			out = append(out, r)
		}
	}
	b.Repos = out
}

// FollowsRepoDeck reports whether a deck in a repository is followed.
func (b Bookmarks) FollowsRepoDeck(url, dir string) bool {
	for _, d := range b.RepoDecks {
		if d.URL == url && d.Path == dir {
			return true
		}
	}
	return false
}

// SetRepoDeck follows a deck in a repository, or stops.
func (b *Bookmarks) SetRepoDeck(url, dir string, follow bool) {
	var out []RepoDeck
	for _, d := range b.RepoDecks {
		if d.URL != url || d.Path != dir {
			out = append(out, d)
		}
	}
	if follow {
		out = append(out, RepoDeck{URL: url, Path: dir})
	}
	b.RepoDecks = out
}

// usesRepo reports whether anything followed reads from a repository.
func (b Bookmarks) usesRepo(url string) bool {
	for _, r := range b.Repos {
		if r.URL == url {
			return true
		}
	}
	for _, d := range b.RepoDecks {
		if d.URL == url {
			return true
		}
	}
	return false
}

// ForgetRepoIfUnused deletes a repository's clone once nothing followed
// reads from it.
func ForgetRepoIfUnused(url string) {
	if !LoadBookmarks().usesRepo(url) {
		os.RemoveAll(RepoDir(url))
	}
}

var (
	gitSSH   = regexp.MustCompile(`^[\w.-]+@[\w.-]+:[\w./~-]+$`)
	urlParts = regexp.MustCompile(`^(?:[a-z+]+://)?(?:[^@/]+@)?([^/:]+)[:/](.+?)(?:\.git)?/?$`)
)

// IsRepoURL reports whether text is a git repository to follow rather than
// a Moxfield deck or user: a git URL, any web address that isn't
// Moxfield's, or a repository on this machine.
func IsRepoURL(text string) bool {
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return false
	case strings.Contains(strings.ToLower(text), "moxfield.com"):
		return false
	case gitSSH.MatchString(text), strings.HasSuffix(text, ".git"):
		return true
	case strings.HasPrefix(text, "https://"), strings.HasPrefix(text, "http://"),
		strings.HasPrefix(text, "ssh://"), strings.HasPrefix(text, "git://"), strings.HasPrefix(text, "file://"):
		return true
	case filepath.IsAbs(text):
		_, err := os.Stat(text)
		return err == nil
	}
	return false
}

// RepoName is what to call a repository: owner/name, from its URL.
func RepoName(url string) string {
	url = strings.TrimSpace(url)
	if m := urlParts.FindStringSubmatch(url); m != nil && !filepath.IsAbs(url) {
		parts := strings.Split(strings.Trim(m[2], "/"), "/")
		if len(parts) >= 2 {
			return parts[len(parts)-2] + "/" + parts[len(parts)-1]
		}
		return parts[len(parts)-1]
	}
	parts := strings.Split(strings.Trim(filepath.ToSlash(strings.TrimSuffix(url, ".git")), "/"), "/")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "/" + parts[len(parts)-1]
	}
	return parts[len(parts)-1]
}

// RepoKey is a repository as one path segment, for its clone's directory
// and its folder in the lists panel.
func RepoKey(url string) string {
	key := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(url), ".git"))
	for _, p := range []string{"https://", "http://", "ssh://", "git://", "file://"} {
		key = strings.TrimPrefix(key, p)
	}
	if i := strings.Index(key, "@"); i >= 0 && i < strings.IndexAny(key+":/", ":/") {
		key = key[i+1:]
	}
	key = strings.NewReplacer("/", "-", ":", "-", "\\", "-", " ", "-").Replace(strings.Trim(key, "/"))
	return strings.Trim(key, "-.")
}

// RepoDir is where a repository's clone is.
func RepoDir(url string) string { return filepath.Join(paths.Data(), "remotes", RepoKey(url)) }

// FetchRepo clones a repository, or brings its clone up to date. Only the
// newest commit is kept: following needs the decks, not their history.
func FetchRepo(url string) error {
	if !GitAvailable() {
		return fmt.Errorf("git isn't installed")
	}
	dir := RepoDir(url)
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		os.RemoveAll(dir)
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return err
		}
		if out, err := gitAt(filepath.Dir(dir), "clone", "-q", "--depth", "1", url, dir); err != nil {
			os.RemoveAll(dir)
			return fmt.Errorf("couldn't clone %s: %s", url, firstLine(out))
		}
		return nil
	}
	if out, err := gitAt(dir, "fetch", "-q", "--depth", "1", RemoteName, "HEAD"); err != nil {
		return fmt.Errorf("couldn't fetch %s: %s", RepoName(url), firstLine(out))
	}
	_, err := gitAt(dir, "reset", "-q", "--hard", "FETCH_HEAD")
	return err
}

// RepoList is a list in a followed repository.
type RepoList struct {
	Path string // under the repository, with forward slashes and no .list
	Name string
}

// RepoDeckInfo is a deck in a followed repository: a directory holding
// lists.
type RepoDeckInfo struct {
	URL    string
	Path   string // the directory, under the repository; "" for the top
	Name   string // its main list's name
	Lists  []RepoList
	Primer string // its primer's path on disk, or ""
}

// RepoDecks is every deck in a repository's clone, by path.
func RepoDecks(url string) []RepoDeckInfo {
	root := RepoDir(url)
	byDir := map[string][]RepoList{}
	filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() && e.Name() == ".git" {
			return filepath.SkipDir
		}
		if e.IsDir() || !strings.HasSuffix(p, FileExt) {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = strings.TrimSuffix(filepath.ToSlash(rel), FileExt)
		name := path.Base(rel)
		if f, err := readFileAt(p); err == nil && f.Name != "" {
			name = f.Name
		}
		dir := ""
		if d := path.Dir(rel); d != "." {
			dir = d
		}
		byDir[dir] = append(byDir[dir], RepoList{Path: rel, Name: name})
		return nil
	})
	var out []RepoDeckInfo
	for dir, lists := range byDir {
		sort.Slice(lists, func(i, j int) bool { return lists[i].Path < lists[j].Path })
		if dir == "" {
			// Lists at the top of a repository are decks of their own.
			for _, l := range lists {
				out = append(out, RepoDeckInfo{URL: url, Path: l.Path, Name: l.Name, Lists: []RepoList{l},
					Primer: existing(filepath.Join(root, filepath.FromSlash(l.Path)+PrimerExt))})
			}
			continue
		}
		d := RepoDeckInfo{URL: url, Path: dir, Lists: lists}
		d.Name = mainOf(dir, lists).Name
		d.Primer = existing(filepath.Join(root, filepath.FromSlash(dir), FolderPrimer))
		if d.Primer == "" {
			var mds []string
			entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), PrimerExt) {
					mds = append(mds, filepath.Join(root, filepath.FromSlash(dir), e.Name()))
				}
			}
			if len(mds) == 1 {
				d.Primer = mds[0]
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// FindRepoDeck is one deck of a repository's clone.
func FindRepoDeck(url, dir string) (RepoDeckInfo, bool) {
	for _, d := range RepoDecks(url) {
		if d.Path == dir {
			return d, true
		}
	}
	return RepoDeckInfo{}, false
}

// Main is a repository deck's main list.
func (d RepoDeckInfo) Main() RepoList { return mainOf(d.Path, d.Lists) }

// mainOf is the main list among a directory's: the one named after the
// directory, or else the shortest name, as MainList.
func mainOf(dir string, lists []RepoList) RepoList {
	best := RepoList{}
	for _, l := range lists {
		base := path.Base(l.Path)
		if base == path.Base(dir) {
			return l
		}
		if best.Path == "" || len(base) < len(path.Base(best.Path)) {
			best = l
		}
	}
	return best
}

func existing(p string) string {
	if info, err := os.Stat(p); err == nil && !info.IsDir() {
		return p
	}
	return ""
}

func readFileAt(p string) (*File, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseFile(f)
}

// ReadRepoList is a list in a repository's clone.
func ReadRepoList(url, rel string) (*File, error) {
	return readFileAt(filepath.Join(RepoDir(url), filepath.FromSlash(rel)+FileExt))
}

// OpenRepoList reads a list in a repository and resolves its cards, as Open
// does a deck of yours — but it isn't yours, so it has no slug to write to.
func OpenRepoList(url, rel string) (Info, []Card, error) {
	d, err := ReadRepoList(url, rel)
	if err != nil {
		return Info{}, nil, err
	}
	cards, resolveErr := Resolve(d.MainEntries())
	if len(cards) == 0 && len(d.MainEntries()) > 0 {
		return Info{}, nil, resolveErr
	}
	total, unique := d.Counts()
	name := d.Name
	if name == "" {
		name = path.Base(rel)
	}
	return Info{Name: name, Author: RepoName(url), Format: d.Format, URL: url, Total: total, Unique: unique}, cards, resolveErr
}

// CopyRepoList takes a list of a repository as a deck of yours, at slug.
func CopyRepoList(url, rel, slug string) (subject string, err error) {
	d, err := ReadRepoList(url, rel)
	if err != nil {
		return "", err
	}
	if d.Source == "" {
		d.Source = url
	}
	subject, _, err = SaveVersioned(slug, d)
	return subject, err
}

// CopyRepoDeck takes a whole deck of a repository — its lists and its .md
// files — as a folder of yours, and commits it. It returns the folder.
func CopyRepoDeck(d RepoDeckInfo) (string, error) {
	folder := Slugify(path.Base(d.Path))
	if len(d.Lists) == 1 && d.Path == d.Lists[0].Path {
		folder = Slugify(d.Name)
	}
	for _, l := range d.Lists {
		slug := folder + "/" + path.Base(l.Path)
		if _, err := CopyRepoList(d.URL, l.Path, slug); err != nil {
			return "", err
		}
	}
	src := filepath.Join(RepoDir(d.URL), filepath.FromSlash(d.Path))
	var mds []string
	if len(d.Lists) == 1 && d.Path == d.Lists[0].Path {
		if d.Primer != "" {
			mds = []string{d.Primer}
		}
	} else if entries, err := os.ReadDir(src); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), PrimerExt) {
				mds = append(mds, filepath.Join(src, e.Name()))
			}
		}
	}
	for _, md := range mds {
		name := filepath.Base(md)
		if len(d.Lists) == 1 && d.Path == d.Lists[0].Path {
			name = FolderPrimer
		}
		rel := folder + "/" + name
		if err := copyFile(md, PrimerPath(rel)); err != nil {
			return "", err
		}
		if err := RecordPrimer(rel, "Primer for "+d.Name+", from "+RepoName(d.URL)); err != nil {
			return "", err
		}
	}
	return folder, nil
}
