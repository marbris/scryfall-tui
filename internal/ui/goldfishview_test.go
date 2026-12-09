package ui

import (
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/goldfish"
	"ttr/internal/stats"
)

// narrowTo puts the game's statistics narrowing on one type.
func narrowTo(m Model, typ string) {
	l := m.statList()
	l.statFilter, _ = l.statFilter.Add(stats.And, stats.TypeRow("type:"+typ))
	l.refresh()
}

func TestTheStatisticsCountEverythingOutsideTheLibrary(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "s")
	if !m.stats.open || !m.statGame() {
		t.Fatal("s didn't open the statistics on the game")
	}
	l := m.statList()
	if l == nil || l.cardTotal() != 8 {
		t.Fatalf("counting %d cards, want the hand and the commander: 8", l.cardTotal())
	}
	if !strings.Contains(stripANSI(m.View()), "statistics · outside the library") {
		t.Errorf("the statistics don't say what they count:\n%s", stripANSI(m.View()))
	}
	// Playing moves a card between counted zones; drawing brings one in.
	cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter", "d")
	if n := m.statList().cardTotal(); n != 9 {
		t.Errorf("after a play and a draw: %d, want 9", n)
	}
	// Copies of a card are one row, counted.
	for _, c := range m.statList().all {
		if c.Card.Name == "Forest" && c.Qty < 1 {
			t.Errorf("Forest counted %d", c.Qty)
		}
	}
	// Undo is a change too.
	m = drive(m, "u")
	if n := m.statList().cardTotal(); n != 8 {
		t.Errorf("after undoing the draw: %d, want 8", n)
	}
}

func TestNarrowingByACategoryHidesTheGamesOtherCards(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "s")
	narrowTo(m, "Land")
	v := m.focusedFish()
	for _, id := range v.order() {
		if z, _ := v.game.ZoneOf(id); z != goldfish.Library && !isLand(v.game.Card(id)) {
			t.Errorf("%s is still shown", v.game.Card(id).Card.Card.Name)
		}
	}
	m = drive(m, "?")
	view := stripANSI(m.View())
	if !strings.Contains(view, "[Land]") && !strings.Contains(view, "[type:Land]") && !strings.Contains(view, "Land]") {
		t.Errorf("the game's subtitle doesn't name the narrowing:\n%s", view)
	}
	if !strings.Contains(view, "esc clear stats-filter") {
		t.Errorf("esc doesn't offer to clear it:\n%s", view)
	}
	m = drive(m, "esc")
	if len(m.statList().statFilter) != 0 || len(v.order()) != 8 {
		t.Errorf("esc left filter %v, %d cards shown", m.statList().statFilter, len(v.order()))
	}
	// space b clears it too.
	narrowTo(m, "Land")
	m = drive(m, "space", "b")
	if len(m.statList().statFilter) != 0 {
		t.Error("space b didn't clear the game's narrowing")
	}
}

func TestAGameOffersNoOpeningHandOdds(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "s", "?")
	if view := stripANSI(m.View()); strings.Contains(view, "ctrl+p odds") {
		t.Errorf("odds offered on a game:\n%s", view)
	}
	m.stats.odds = 2 // left on from a deck
	if strings.Contains(stripANSI(m.View()), "P(≥") || m.odds() != 0 {
		t.Error("a game draws opening-hand odds")
	}
}

func TestSpaceNOpensASecondViewOfTheSameGame(t *testing.T) {
	m := goldfished(t)
	first := m.focusedFish()
	m = drive(m, "space", "n")
	second := m.focusedFish()
	if second == nil || second == first || second.game != first.game {
		t.Fatalf("space n: %v", second)
	}
	land := cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter")
	if z, _ := first.game.ZoneOf(land); z != goldfish.Battlefield {
		t.Fatal("the play didn't happen")
	}
	if !strings.Contains(stripANSI(m.View()), "Battlefield 1") {
		t.Error("the view isn't drawn")
	}
	// Picks and narrowing are each view's own.
	m = drive(m, "v")
	if len(first.picks) != 0 {
		t.Error("a pick in one view shows in the other")
	}
}

func TestBothViewsOfAGameComeBackSharingIt(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	resolveFish = func([]deck.Entry) ([]deck.Card, error) { return nil, nil }
	t.Cleanup(func() { resolveFish = deck.Resolve })
	m := goldfished(t)
	m = drive(m, "space", "n", "s")
	narrowTo(m, "Land")
	m.saveSession()
	s := loadSession()
	games, same := 0, 0
	for _, ps := range s.Panels {
		if ps.Game != nil {
			games++
		}
		if ps.SameGame > 0 {
			same++
		}
	}
	if games != 1 || same != 1 {
		t.Fatalf("kept %d games and %d second views", games, same)
	}

	back := sized(170, 50)
	back = settle(back, back.restore())
	var views []*fishView
	for _, p := range back.ws.panels {
		if v, ok := p.top().(*fishView); ok {
			views = append(views, v)
		}
	}
	if len(views) != 2 || views[0].game != views[1].game {
		t.Fatalf("came back as %d views, sharing %v", len(views), len(views) == 2 && views[0].game == views[1].game)
	}
	if views[1].counted == nil || len(views[1].counted.statFilter) != 1 || (views[0].counted != nil && len(views[0].counted.statFilter) > 0) {
		t.Error("the second view's narrowing didn't come back on it alone")
	}
}

func TestGxAndGvWorkOnTheGamesCard(t *testing.T) {
	m := goldfished(t)
	id := cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	if c := m.focusedCard(); c == nil || c.Name != m.focusedFish().game.Card(id).Card.Card.Name {
		t.Fatalf("the focused card is %v", c)
	}
	m.info.mode = infoImage
	if m.info.shows(m.ws.current()) != infoImage {
		t.Error("the printing view gives way to the card on a game")
	}
	m.info.mode = infoCard
	m = drive(m, "?")
	view := stripANSI(m.View())
	for _, want := range []string{"gx printing", "gv card history", "K J half page"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q not offered on a game's card:\n%s", want, view)
		}
	}
	if strings.Contains(view, "gX") {
		t.Errorf("gX offered on a game:\n%s", view)
	}
}

// In a game the game's keys come first: with the statistics up, enter
// plays the card, and is offered by the game, not by the statistics.
func TestTheGamesKeysComeBeforeTheStatistics(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "s", "?")
	// The highlight on a heading, where enter would open the group.
	if heading, _ := m.onHeading(); !heading {
		t.Fatal("the statistics' highlight isn't on a heading")
	}
	land := cursorOn(t, m, "Forest", goldfish.Hand)
	view := stripANSI(m.View())
	if !strings.Contains(view, "enter play") {
		t.Errorf("the game doesn't offer enter while the statistics are up:\n%s", view)
	}
	if strings.Contains(view, "enter open the group") || strings.Contains(view, "enter fold the group") {
		t.Errorf("the statistics offer enter on a game:\n%s", view)
	}
	open := len(m.stats.openGroups)
	m = drive(m, "enter")
	if z, _ := m.focusedFish().game.ZoneOf(land); z != goldfish.Battlefield {
		t.Errorf("enter didn't play the card: it's in the %v", z)
	}
	if len(m.stats.openGroups) != open {
		t.Error("enter opened a statistics group")
	}
	// The statistics keep the keys the game doesn't have.
	m = drive(m, "ctrl+j")
	if !m.stats.open {
		t.Error("the statistics closed")
	}
}

func TestTheGameIsSortedAndTheHeaderSaysHow(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	resolveFish = func([]deck.Entry) ([]deck.Card, error) { return nil, nil }
	t.Cleanup(func() { resolveFish = deck.Resolve })
	m := goldfished(t)
	v := m.focusedFish()
	if !strings.Contains(stripANSI(m.View()), "as played ↑") {
		t.Errorf("the header doesn't name the order:\n%s", stripANSI(m.View()))
	}
	libraryBefore := append([]int(nil), v.game.Cards(goldfish.Library)...)
	bolt := cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	m = drive(m, ".") // mana value
	if v.sort1 != sortMana {
		t.Fatalf("sorted by %v", v.sort1)
	}
	if id, _ := v.current(); id != bolt {
		t.Error("the cursor left its card when the game was sorted")
	}
	// The hand by mana value: the lands (0) first, then the one-drops.
	last := -1.0
	for _, id := range v.shown(goldfish.Hand) {
		cmc := v.game.Card(id).Card.Card.CMC
		if cmc < last {
			t.Errorf("the hand isn't by mana value: %v after %v", cmc, last)
		}
		last = cmc
	}
	if hand := v.shown(goldfish.Hand); v.game.Card(hand[0]).Card.Card.Name != "Forest" && v.game.Card(hand[len(hand)-1]).Card.Card.CMC != 1 {
		t.Error("the lands aren't first by mana value")
	}
	m = drive(m, "alt+.")
	if !v.desc1 || !strings.Contains(stripANSI(m.View()), "mana value ↓") {
		t.Errorf("alt+. didn't turn the order round:\n%s", stripANSI(m.View()))
	}
	m = drive(m, ",")
	if v.sort2 == sortArrival {
		t.Error(", set no second order")
	}
	for i, id := range v.game.Cards(goldfish.Library) {
		if libraryBefore[i] != id {
			t.Fatal("sorting the game reordered the library")
		}
	}
	m = drive(m, "?")
	if view := stripANSI(m.View()); !strings.Contains(view, "sort 1 & 2") || !strings.Contains(view, "flip sort 1/2") {
		t.Errorf("the sorts aren't offered:\n%s", view)
	}
	// Kept.
	m.saveSession()
	back := sized(170, 50)
	back = settle(back, back.restore())
	if bv := back.focusedFish(); bv == nil || bv.sort1 != sortMana || !bv.desc1 || bv.sort2 != v.sort2 {
		t.Errorf("the sorts didn't come back: %+v", bv)
	}
}
