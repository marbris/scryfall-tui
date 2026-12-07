package ui

import (
	"fmt"
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/mtg"
)

// sortedCards is n cards with mana values 0–6 and a type each, by name.
func sortedCards(n int, prefix string) []deck.Card {
	types := []string{"Creature — Elf", "Instant", "Artifact", "Sorcery"}
	var out []deck.Card
	for i := 0; i < n; i++ {
		out = append(out, deck.Card{Qty: 1, Card: mtg.Card{
			Name:     fmt.Sprintf("%s %03d", prefix, i),
			TypeLine: types[i%len(types)],
			CMC:      float64(i % 7),
		}})
	}
	return out
}

// twoLists is a 100-card list A and a 200-card list B, A focused and sorted
// by mana value then type, its cursor on its first one-drop creature.
func twoLists(t *testing.T) (Model, *cardList, *cardList) {
	t.Helper()
	m := withCards(sized(160, 30), "f", sortedCards(100, "A"), sortArrival)
	m = withCards(m, "f", sortedCards(200, "B"), sortArrival)
	m = focusOn(m, 0)
	a := m.ws.panels[0].cardsView()
	b := m.ws.panels[1].cardsView()
	a.order, a.desc1, a.order2, a.desc2 = sortMana, false, sortType, false
	a.refresh()
	for i, r := range a.rows {
		if r.Card.CMC == 1 && strings.HasPrefix(r.Card.TypeLine, "Creature") {
			a.cursor.at = i
			break
		}
	}
	return m, a, b
}

func TestSpaceDotSortsTheOtherListsTheSameWay(t *testing.T) {
	m, a, b := twoLists(t)
	a.desc2 = true
	a.refresh()
	b.setFilter("B")
	m = drive(m, "space", ".")

	if b.order != sortMana || b.order2 != sortType || b.desc1 || !b.desc2 {
		t.Errorf("B sorts by %v %v / %v %v", b.order, b.desc1, b.order2, b.desc2)
	}
	if b.filter != "B" {
		t.Errorf("B's filter became %q", b.filter)
	}
	if a.order != sortMana || a.order2 != sortType {
		t.Error("the focused list's own sorts changed")
	}
	if !strings.Contains(m.notice, "1 other list sorts by mana value") {
		t.Errorf("notice %q", m.notice)
	}
}

func TestSpaceDotTakesTheOtherListsToTheSamePlaceInTheSort(t *testing.T) {
	m, a, b := twoLists(t)
	on, _ := a.current()
	if on.Card.CMC != 1 || !strings.HasPrefix(on.Card.TypeLine, "Creature") {
		t.Fatalf("A is on %s", on.Card.Name)
	}
	m = drive(m, "space", ".")

	got, _ := b.current()
	if got.Card.CMC != 1 || !strings.HasPrefix(got.Card.TypeLine, "Creature") {
		t.Fatalf("B landed on %s (%v, %s)", got.Card.Name, got.Card.CMC, got.Card.TypeLine)
	}
	prev := b.rows[b.cursor.at-1].Card
	if prev.CMC == 1 && strings.HasPrefix(prev.TypeLine, "Creature") {
		t.Errorf("B is not at the top of the group: %s is above it", prev.Name)
	}
	// The group heads the view.
	view := stripANSI(m.View())
	if !strings.Contains(view, got.Card.Name) || strings.Contains(view, prev.Name) {
		t.Errorf("B shows %s: %v, the row above it %s: %v", got.Card.Name,
			strings.Contains(view, got.Card.Name), prev.Name, strings.Contains(view, prev.Name))
	}
	if b.cursor.offset != b.cursor.at {
		t.Errorf("B scrolled to %d, its cursor is on %d", b.cursor.offset, b.cursor.at)
	}
}

func TestSpaceDotGoesToWhatWouldFollowAGroupTheOtherListLacks(t *testing.T) {
	m, a, b := twoLists(t)
	// B has no mana value 1 creatures: they would sit before its first
	// mana value 1 instant.
	var kept []deck.Card
	for _, c := range b.all {
		if !(c.Card.CMC == 1 && strings.HasPrefix(c.Card.TypeLine, "Creature")) {
			kept = append(kept, c)
		}
	}
	b.all = kept
	b.refresh()
	m = drive(m, "space", ".")
	got, _ := b.current()
	if got.Card.CMC != 1 || b.rows[b.cursor.at-1].Card.CMC == 1 {
		t.Errorf("B landed on %s (%v, %s), want its first 1-drop, since its 1-drops come after the creatures",
			got.Card.Name, got.Card.CMC, got.Card.TypeLine)
	}

	// Past the end of B: its last row, scrolled as far as it goes.
	for i, r := range a.rows {
		if r.Card.CMC == 6 {
			a.cursor.at = i
		}
	}
	b.all = sortedCards(20, "B") // up to mana value 6 but fewer of them
	var low []deck.Card
	for _, c := range b.all {
		if c.Card.CMC < 3 {
			low = append(low, c)
		}
	}
	b.all = low
	b.refresh()
	m = drive(m, "space", ".")
	if b.cursor.at != len(b.rows)-1 {
		t.Errorf("past B's end the cursor is on %d of %d", b.cursor.at, len(b.rows))
	}
	_ = m.View()
	if b.cursor.offset < 0 || b.cursor.offset > b.cursor.at {
		t.Errorf("offset %d", b.cursor.offset)
	}
}

func TestSpaceDotByNameAndByArrival(t *testing.T) {
	m, a, b := twoLists(t)
	a.order, a.order2 = sortName, sortArrival
	a.refresh()
	a.selectByName("A 050")
	m = drive(m, "space", ".")
	if got, _ := b.current(); got.Card.Name != "B 000" {
		// Every B name sorts after "A 050", so the top.
		t.Errorf("by name B landed on %s", got.Card.Name)
	}

	// Arrival: the same card, when the other list has it.
	b.all = append(b.all, deck.Card{Qty: 1, Card: mtg.Card{Name: "A 050"}})
	a.order = sortArrival
	a.refresh()
	a.selectByName("A 050")
	m = drive(m, "space", ".")
	if got, _ := b.current(); got.Card.Name != "A 050" {
		t.Errorf("by arrival B landed on %s", got.Card.Name)
	}
}

func TestSpaceDotSortsAGameButNotByInclusion(t *testing.T) {
	m := goldfished(t)
	m = focusOn(m, 0)
	l := m.ws.panels[0].cardsView()
	l.order, l.desc1, l.order2, l.desc2 = sortColor, false, sortMana, true
	l.refresh()
	m = drive(m, "space", ".")
	v := m.ws.panels[1].top().(*fishView)
	if v.sort1 != sortColor || v.sort2 != sortMana || !v.desc2 {
		t.Errorf("the game sorts by %v / %v", v.sort1, v.sort2)
	}

	l.order2 = sortInclusion
	m = drive(m, "space", ".")
	if v.sort1 != sortColor || v.sort2 != sortArrival {
		t.Errorf("with inclusion second the game sorts by %v / %v", v.sort1, v.sort2)
	}
	l.order = sortInclusion
	m = drive(m, "space", ".")
	if v.sort1 != sortColor {
		t.Errorf("with inclusion first the game sorts by %v", v.sort1)
	}
}

func TestSpaceDotIsOfferedAndExplainsItselfWhereItCant(t *testing.T) {
	m := withCards(sized(160, 30), "f", sample(), sortArrival)
	m = drive(m, "space")
	if bar := stripANSI(strings.Join(m.leaderBarLines(), " ")); !strings.Contains(bar, ". sort all") {
		t.Errorf("the menu doesn't offer it:\n%s", bar)
	}
	m = drive(m, ".")
	if m.notice != "no other list to sort" {
		t.Errorf("alone, notice %q", m.notice)
	}

	m = drive(m, "space", "r")
	m = drive(m, "space", ".")
	if !strings.Contains(m.notice, "only a list") {
		t.Errorf("on the rules, notice %q", m.notice)
	}
}
