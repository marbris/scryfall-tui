package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/moxfield"
)

// Phase 3 of plan 2026-12-09-public-decks-primer-and-small-items: the
// remote folder, C as a folder, publishing.

// moxServer answers every deck fetch with body.
func moxServer(t *testing.T, body string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(moxfield.ServeDecksFrom(srv.URL))
}

const moxProject = `{"name":"The Ur-Dragon","format":"commander","publicUrl":"https://moxfield.com/decks/UR",
"description":"# Dragons\n\nCast **big** dragons.",
"boards":{
 "commanders":{"cards":{"a":{"quantity":1,"card":{"name":"The Ur-Dragon"}}}},
 "mainboard":{"cards":{"b":{"quantity":1,"card":{"name":"Sol Ring"}}}},
 "maybeboard":{"cards":{"c":{"quantity":1,"card":{"name":"Shivan Dragon"}}}},
 "sideboard":{"cards":{"d":{"quantity":1,"card":{"name":"Dragon Tempest"}}}}}}`

func TestCCopiesAMoxfieldDeckAsAFolderWithItsListsAndPrimer(t *testing.T) {
	isolate(t)
	ownDecks(t)
	moxServer(t, moxProject)
	msg := copyEntryBoth(deckEntry{kind: entryRemote, id: "UR", name: "The Ur-Dragon"})().(noticeMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	if !strings.Contains(msg.text, "considering, sideboard, primer") || !strings.Contains(msg.text, "the-ur-dragon/") {
		t.Errorf("notice %q", msg.text)
	}
	for slug, want := range map[string]string{
		"the-ur-dragon/the-ur-dragon":             "Sol Ring",
		"the-ur-dragon/the-ur-dragon-considering": "Shivan Dragon",
		"the-ur-dragon/the-ur-dragon-sideboard":   "Dragon Tempest",
	} {
		d, err := deck.Read(slug)
		if err != nil {
			t.Errorf("%s: %v", slug, err)
			continue
		}
		if !strings.Contains(d.String(), want) {
			t.Errorf("%s lacks %s:\n%s", slug, want, d.String())
		}
	}
	if d, _ := deck.Read("the-ur-dragon/the-ur-dragon"); strings.Contains(d.String(), "Dragon Tempest") || strings.Contains(d.String(), "Shivan") {
		t.Errorf("the main list holds the other boards:\n%s", d.String())
	}
	body, err := os.ReadFile(deck.PrimerPath("the-ur-dragon/primer.md"))
	if err != nil || !strings.Contains(string(body), "Cast **big** dragons.") {
		t.Errorf("the primer is %q (%v)", body, err)
	}
	if deck.PrimerOf("the-ur-dragon/the-ur-dragon") != "the-ur-dragon/primer.md" {
		t.Error("the main list doesn't find the folder's primer")
	}
	if deck.HasUncommittedEdits("the-ur-dragon/the-ur-dragon") {
		t.Error("the copy isn't committed")
	}
}

func TestTheFollowedThingsAreUnderRemote(t *testing.T) {
	isolate(t)
	ownDecks(t)
	b := deck.LoadBookmarks()
	b.AddRemote(deck.Remote{Name: "Somebody's deck", ID: "X"})
	deck.SaveBookmarks(b)
	l := newDeckList()
	cursorOnSlug(t, l, entryFolder, "remote")
	if info := strings.Join(plainLines(l.info(50)), "\n"); !strings.Contains(info, "followed decks and people") {
		t.Errorf("the remote folder's information:\n%s", info)
	}
}

func TestPMakesAFolderPublicAndItShows(t *testing.T) {
	isolate(t)
	primedDecks(t)
	m := drive(sized(160, 40), "space", "d")
	l := m.ws.current().top().(*deckList)
	l.expanded["doran"] = true
	l.refresh()
	cursorOnSlug(t, l, entryLocal, "doran/doran-considering")
	if keys := fmt.Sprint(l.keys()); !strings.Contains(keys, "P make doran public") {
		t.Errorf("P isn't offered on a list in a folder: %s", keys)
	}
	m, cmd := press(m, "P")
	msg, _ := msgOf(cmd).(noticeMsg)
	if msg.err != nil || !strings.Contains(msg.text, "doran is public") {
		t.Fatalf("P said %+v", msg)
	}
	if !deck.IsPublic("doran") {
		t.Fatal("doran isn't public")
	}
	l.reload()
	cursorOnSlug(t, l, entryFolder, "doran")
	if row := stripANSI(renderEntry(l.rows[l.cursor.at], 60, false)); !strings.Contains(row, "public 2") {
		t.Errorf("the folder's row doesn't say it's public: %q", row)
	}
	if keys := fmt.Sprint(l.keys()); !strings.Contains(keys, "P make doran private") {
		t.Errorf("P doesn't offer to take it back: %s", keys)
	}
	// A top-level list is public on its own, and its letter says so.
	cursorOnSlug(t, l, entryLocal, "belakor")
	m, cmd = press(m, "P")
	msgOf(cmd)
	l.reload()
	cursorOnSlug(t, l, entryLocal, "belakor")
	if row := stripANSI(renderEntry(l.rows[l.cursor.at], 60, false)); !strings.Contains(row, " P") {
		t.Errorf("a public list's row: %q", row)
	}
	if info := strings.Join(plainLines(l.info(50)), "\n"); !strings.Contains(info, "public · 1 card") {
		t.Errorf("its information:\n%s", info)
	}
	// Nothing on the remote folder.
	if _, ok := (&deckList{rows: []deckEntry{{kind: entryFolder, slug: remoteFolder}}}).publicUnit(); ok {
		t.Error("P would publish the remote folder")
	}
}

// sourceRepo is somebody's public decks repository, as Tutor publishes
// one: a folder a deck, with its lists and primer.
func sourceRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "friend", "mtg-decks")
	files := map[string]string{
		"doran/doran.list":             "name: Doran\n\n[mainboard]\n1 Sol Ring\n",
		"doran/doran-considering.list": "name: Doran (considering)\n\n[mainboard]\n1 Llanowar Elves\n",
		"doran/primer.md":              "# How to play\n\nGrow **trees**.\n",
		"belakor/belakor.list":         "name: Belakor\n\n[mainboard]\n1 Sol Ring\n",
	}
	for rel, body := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0755)
		os.WriteFile(filepath.Join(dir, rel), []byte(body), 0644)
	}
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-m", "decks")
	return dir
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// rowOf puts the cursor on the first row of a kind named name.
func rowOf(t *testing.T, l *deckList, kind entryKind, name string) deckEntry {
	t.Helper()
	for i, r := range l.rows {
		if r.kind == kind && r.name == name {
			l.cursor.at = i
			return r
		}
	}
	t.Fatalf("no %q among %+v", name, l.rows)
	return deckEntry{}
}

func TestFollowingAGitRepositoryOfDecks(t *testing.T) {
	if !deck.GitAvailable() {
		t.Skip("no git")
	}
	isolate(t)
	ownDecks(t)
	withStore(t)
	src := sourceRepo(t)

	msg := follow(src)().(noticeMsg)
	if msg.err != nil || !strings.Contains(msg.text, "following friend/mtg-decks: 2 decks") {
		t.Fatalf("following said %+v", msg)
	}
	m := drive(sized(170, 40), "space", "d")
	l := m.ws.current().top().(*deckList)
	l.reload()
	for _, f := range []string{remoteFolder, repoFolder(src)} {
		l.expanded[f] = true
	}
	l.refresh()
	repo := rowOf(t, l, entryRepo, "friend/mtg-decks")
	if repo.count != 2 {
		t.Errorf("the repository counts %d decks", repo.count)
	}
	doran := rowOf(t, l, entryRepoDeck, "Doran")
	if info := strings.Join(plainLines(l.info(50)), "\n"); !strings.Contains(info, "from friend/mtg-decks · 2 lists") || !strings.Contains(info, "Grow trees.") {
		t.Errorf("the deck's information:\n%s", info)
	}
	if keys := fmt.Sprint(l.keys()); !strings.Contains(keys, "f follow the deck") || !strings.Contains(keys, "c C copy") {
		t.Errorf("the deck's keys: %s", keys)
	}
	l.expanded[doran.slug] = true
	l.refresh()
	rowOf(t, l, entryRepoList, "Doran (considering)")
	m, cmd := press(m, "enter")
	opened := msgOf(cmd).(deckOpenedMsg)
	if opened.err != nil || opened.info.Local() || len(opened.cards) != 1 || opened.cards[0].Card.Name != "Llanowar Elves" {
		t.Fatalf("enter opened %+v", opened)
	}

	// f follows the deck: it moves to the top of remote.
	rowOf(t, l, entryRepoDeck, "Doran")
	m, cmd = press(m, "f")
	if msg := msgOf(cmd).(noticeMsg); !strings.Contains(msg.text, "following Doran") {
		t.Fatalf("f said %+v", msg)
	}
	l.reload()
	var followed deckEntry
	for _, r := range l.all {
		if r.kind == entryRepoDeck && r.name == "Doran" {
			if followed.name != "" {
				t.Error("Doran is listed twice")
			}
			followed = r
		}
	}
	if !followed.followed || folderOf(followed.slug) != remoteFolder {
		t.Errorf("the followed deck is %+v", followed)
	}

	// The source changes; the next fetch brings it in.
	os.WriteFile(filepath.Join(src, "doran", "doran.list"), []byte("name: Doran\n\n[mainboard]\n1 Sol Ring\n1 Dwynen, Gilt-Leaf Daen\n"), 0644)
	gitIn(t, src, "-c", "user.email=a@b", "-c", "user.name=a", "commit", "-q", "-am", "more")
	if err := deck.FetchRepo(src); err != nil {
		t.Fatal(err)
	}
	if f, _ := deck.ReadRepoList(src, "doran/doran"); !strings.Contains(f.String(), "Dwynen") {
		t.Errorf("the followed deck didn't follow its source:\n%s", f.String())
	}

	// C takes the whole deck as a folder of yours.
	if msg := copyEntryBoth(followed)().(noticeMsg); msg.err != nil || !strings.Contains(msg.text, "doran/") {
		t.Fatalf("C said %+v", msg)
	}
	for _, slug := range []string{"doran/doran", "doran/doran-considering"} {
		if !deck.Exists(slug) {
			t.Errorf("%s wasn't copied", slug)
		}
	}
	if deck.PrimerOf("doran/doran") != "doran/primer.md" {
		t.Error("the primer wasn't copied")
	}

	// d unfollows the deck, then the repository, and the clone goes.
	deleteEntry := (&m).deleteEntry
	deleteEntry(l, followed)()
	if deck.LoadBookmarks().FollowsRepoDeck(src, "doran") {
		t.Error("d didn't unfollow the deck")
	}
	l.reload()
	deleteEntry(l, repo)()
	if _, err := os.Stat(deck.RepoDir(src)); !os.IsNotExist(err) {
		t.Error("the clone is still there")
	}
}

func TestWhatCountsAsARepository(t *testing.T) {
	for in, want := range map[string]bool{
		"https://github.com/friend/mtg-decks":        true,
		"git@codeberg.org:friend/decks.git":          true,
		"https://moxfield.com/decks/abc":             false,
		"WizardsOfTheCoast":                          false,
		"https://gitea.example.org/friend/decks.git": true,
	} {
		if got := deck.IsRepoURL(in); got != want {
			t.Errorf("%q: %v", in, got)
		}
	}
	if got := deck.RepoName("git@codeberg.org:friend/decks.git"); got != "friend/decks" {
		t.Errorf("name %q", got)
	}
	if got := deck.RepoKey("https://github.com/Friend/Decks.git"); got != "github.com-friend-decks" {
		t.Errorf("key %q", got)
	}
}
