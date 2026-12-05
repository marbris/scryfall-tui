package ui

import (
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/mtg"
)

// The panels on one deck of yours hold one deckState (audit T6): no copying
// between them, and nothing for one to write over the other's.

func shownCards(l *cardList) string { return joinedNames(l.rows) }

func TestSpaceNOnADeckSharesItsCardsAndRefreshesBothPanels(t *testing.T) {
	m := editingDeckModel()
	m = drive(m, "space", "n")
	orig, cp := m.ws.panels[0].cardsView(), m.ws.panels[1].cardsView()
	if orig.deckState != cp.deckState {
		t.Fatal("the copy of a deck of yours has cards of its own")
	}

	// x on the copy panel takes the card out of the editing deck (panel 0),
	// and the copy's rows, sorted and narrowed on their own, follow at once.
	m = focusOn(m, 1)
	first := cp.rows[0].Card.Name
	m = drive(m, "x")
	if strings.Contains(shownCards(orig), first) || strings.Contains(shownCards(cp), first) {
		t.Fatalf("after x: deck rows %s, copy rows %s", shownCards(orig), shownCards(cp))
	}
	// u in either takes back the same edit.
	m = focusOn(m, 0)
	m = drive(m, "u")
	if !strings.Contains(shownCards(cp), first) {
		t.Errorf("after u the copy shows %s", shownCards(cp))
	}
}

func TestACopiedSearchKeepsCardsOfItsOwn(t *testing.T) {
	m := withCards(sized(200, 30), "f", sample(), sortArrival)
	m = drive(m, "space", "n")
	orig, cp := m.ws.panels[0].cardsView(), m.ws.panels[1].cardsView()
	if orig.deckState == cp.deckState {
		t.Fatal("a search and its copy share their cards")
	}
	cp.all = cp.all[:1]
	if len(orig.all) != len(sample()) {
		t.Errorf("the original search has %d cards", len(orig.all))
	}
}

// Opening a deck that's already open in another panel shows that deck,
// edits included, rather than reading a second copy of the file.
func TestOpeningADeckAlreadyOpenSharesIt(t *testing.T) {
	withStore(t)
	seedDeck(t, "open-twice", "name: Twice\nformat: commander\n[mainboard]\n1 Sol Ring\n")

	m, a := openFromDisk(t, "open-twice")
	m.add([]deck.Card{{Card: mtg.Card{Name: "Llanowar Elves", TypeLine: "Creature"}}})
	// Not settled: the write is still on its way when the second opens.
	m.autosave()

	p := m.ws.open(KindDecks)
	m = settle(m, openLocalDeck(p.id, true, "open-twice"))
	b := m.ws.byID(p.id).cardsView()
	if b == nil || b.deckState != a.deckState {
		t.Fatalf("the second panel has cards of its own: %v", b)
	}
	if !strings.Contains(shownCards(b), "Llanowar Elves") {
		t.Errorf("the second panel shows %s", shownCards(b))
	}

	// An edit from the second panel shows in the first.
	m.ws.editing = m.ws.indexOf(m.ws.byID(p.id))
	m.remove([]deck.Card{{Card: mtg.Card{Name: "Sol Ring"}}})
	m = settle(m, m.autosave())
	if strings.Contains(shownCards(a), "Sol Ring") {
		t.Errorf("the first panel still shows %s", shownCards(a))
	}
	if body := mustRead(t, "open-twice").String(); strings.Contains(body, "Sol Ring") || !strings.Contains(body, "Llanowar") {
		t.Errorf("the file:\n%s", body)
	}
}

// Another ttr's change is merged into the deck once, and every panel on it
// shows the result.
func TestAnotherTtrsChangeReachesEveryPanelOnTheDeck(t *testing.T) {
	withStore(t)
	seedDeck(t, "merged-once", "name: Once\nformat: commander\n[mainboard]\n1 Sol Ring\n")

	a, la := openFromDisk(t, "merged-once")
	a = focusOn(a, a.ws.indexOf(a.ws.panels[len(a.ws.panels)-1]))
	a = drive(a, "space", "n")
	lc := a.ws.current().cardsView()
	if lc.deckState != la.deckState {
		t.Fatal("the copy doesn't share the deck")
	}
	// An edit of a's own first, so there is an undo step to rebase.
	a.add([]deck.Card{{Card: mtg.Card{Name: "Arcane Signet", TypeLine: "Artifact"}}})
	a = settle(a, a.autosave())

	b, _ := openFromDisk(t, "merged-once")
	b.add([]deck.Card{{Card: mtg.Card{Name: "Llanowar Elves", TypeLine: "Creature"}}})
	b = settle(b, b.autosave())

	a = settle(a, a.checkFiles())
	for _, l := range []*cardList{la, lc} {
		got := shownCards(l)
		if strings.Count(got, "Llanowar Elves") != 1 || !strings.Contains(got, "Arcane Signet") {
			t.Errorf("a panel shows %s", got)
		}
	}
	// a's u takes back a's add and keeps b's.
	a.undo()
	a = settle(a, a.autosave())
	if got := shownCards(lc); strings.Contains(got, "Arcane Signet") || !strings.Contains(got, "Llanowar Elves") {
		t.Errorf("after u the copy shows %s", got)
	}
}
