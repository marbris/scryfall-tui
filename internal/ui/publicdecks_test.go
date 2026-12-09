package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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
