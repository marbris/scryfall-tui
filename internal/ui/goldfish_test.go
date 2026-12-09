package ui

import (
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/goldfish"
	"ttr/internal/mtg"
)

// fishSample is a small deck: a commander, lands, creatures and instants.
func fishSample() []deck.Card {
	mk := func(name, typeLine, cost string, qty int) deck.Card {
		return deck.Card{Qty: qty, Card: mtg.Card{Name: name, TypeLine: typeLine, ManaCost: cost}}
	}
	cmdr := mk("Ghen", "Legendary Creature — Human", "{2}{R}{W}", 1)
	cmdr.Commander = true
	elves := mk("Llanowar Elves", "Creature — Elf Druid", "{G}", 10)
	elves.Card.Power, elves.Card.Toughness, elves.Card.CMC = "1", "1", 1
	bolt := mk("Lightning Bolt", "Instant", "{R}", 10)
	bolt.Card.CMC = 1
	cmdr.Card.CMC = 4
	return []deck.Card{
		cmdr,
		mk("Forest", "Basic Land — Forest", "", 15),
		elves,
		bolt,
	}
}

// goldfished is a game of fishSample, from space g on a list of it.
func goldfished(t *testing.T) Model {
	t.Helper()
	seed := fishSeed
	fishSeed = func() uint64 { return 42 }
	t.Cleanup(func() { fishSeed = seed })
	m := withCards(sized(170, 50), "f", fishSample(), sortArrival)
	m = drive(m, "space", "g")
	if m.focusedFish() == nil {
		t.Fatalf("space g opened no game; notice %q", m.notice)
	}
	return m
}

// cursorOn puts the cursor on the first card named name in zone z.
func cursorOn(t *testing.T, m Model, name string, z goldfish.Zone) int {
	t.Helper()
	v := m.focusedFish()
	for i, id := range v.order() {
		if zz, _ := v.game.ZoneOf(id); zz == z && v.game.Card(id).Card.Card.Name == name {
			v.at = i
			return id
		}
	}
	t.Fatalf("no %s in the %v", name, z)
	return -1
}

func zoneOf(m Model, id int) goldfish.Zone {
	z, _ := m.focusedFish().game.ZoneOf(id)
	return z
}

func TestSpaceGDealsAGameOfTheFocusedList(t *testing.T) {
	m := goldfished(t)
	v := m.focusedFish()
	if v.game.Count(goldfish.Hand) != 7 || v.game.Count(goldfish.Command) != 1 || v.game.Size() != 36 {
		t.Errorf("hand %d, command %d, cards %d", v.game.Count(goldfish.Hand), v.game.Count(goldfish.Command), v.game.Size())
	}
	if m.ws.count() != 2 || m.ws.current().kind != KindGoldfish {
		t.Error("the game isn't a panel of its own beside the list")
	}
	view := stripANSI(m.View())
	for _, want := range []string{"goldfish: query", "turn 1", "Hand 7", "Battlefield 0", "Command 1", "Library 28"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q missing:\n%s", want, view)
		}
	}
}

func TestSpaceGWithNoListSaysWhy(t *testing.T) {
	m := drive(sized(120, 40), "space", "d")
	m = drive(m, "space", "g")
	if m.focusedFish() != nil || !strings.Contains(m.notice, "open one first") {
		t.Errorf("notice %q", m.notice)
	}
}

func TestEnterPlaysALandAndCastsAnInstantIntoTheGraveyard(t *testing.T) {
	m := goldfished(t)
	land := cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter")
	if zoneOf(m, land) != goldfish.Battlefield {
		t.Errorf("the Forest went to the %v", zoneOf(m, land))
	}
	bolt := cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	m = drive(m, "enter")
	if zoneOf(m, bolt) != goldfish.Graveyard {
		t.Errorf("the Bolt went to the %v", zoneOf(m, bolt))
	}
	if !strings.Contains(stripANSI(m.View()), "Graveyard 1") {
		t.Error("the graveyard isn't shown once it has a card")
	}
}

func TestTTapsNUntapsAndDrawsUUndoes(t *testing.T) {
	m := goldfished(t)
	land := cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter")
	cursorOn(t, m, "Forest", goldfish.Battlefield)
	m = drive(m, "t")
	g := m.focusedFish().game
	if !g.Card(land).Tapped {
		t.Fatal("t didn't tap the land")
	}
	if !strings.Contains(stripANSI(m.View()), "1 tapped") {
		t.Error("the battlefield doesn't say a card is tapped")
	}
	m = drive(m, "n")
	if g.Turn != 2 || g.Card(land).Tapped || g.Count(goldfish.Hand) != 7 {
		t.Errorf("after n: turn %d, tapped %v, hand %d", g.Turn, g.Card(land).Tapped, g.Count(goldfish.Hand))
	}
	if !strings.Contains(m.notice, "turn 2") || !strings.Contains(m.notice, "drew") {
		t.Errorf("notice %q", m.notice)
	}
	m = drive(m, "u", "u", "u")
	if zoneOf(m, land) != goldfish.Hand || g.Turn != 1 {
		t.Errorf("three undos left the land in the %v on turn %d", zoneOf(m, land), g.Turn)
	}
}

func TestMMovesTheCardToTheZoneNamed(t *testing.T) {
	m := goldfished(t)
	elf := cursorOn(t, m, "Llanowar Elves", goldfish.Hand)
	m = drive(m, "m")
	if !m.fishMove {
		t.Fatal("m didn't wait for a zone")
	}
	top := stripANSI(strings.Join(m.topLines(), "\n"))
	for _, want := range []string{"battlefield", "graveyard", "exile", "library bottom", "esc cancel"} {
		if !strings.Contains(top, want) {
			t.Errorf("m's menu lacks %q: %s", want, top)
		}
	}
	if strings.Contains(top, " hand") {
		t.Errorf("m offers the hand the card is in: %s", top)
	}
	m = drive(m, "e")
	if zoneOf(m, elf) != goldfish.Exile {
		t.Errorf("m e put it in the %v", zoneOf(m, elf))
	}
	// A key that names no zone cancels.
	before := m.focusedFish().game.Count(goldfish.Hand)
	m = drive(m, "m", "esc")
	if m.fishMove || m.focusedFish().game.Count(goldfish.Hand) != before {
		t.Error("esc after m did something")
	}
	// The bottom of the library, and the top: looked at, so it shows.
	bolt := cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	m = drive(m, "m", "t")
	if g := m.focusedFish().game; g.Cards(goldfish.Library)[0] != bolt || g.Known() != 1 {
		t.Error("m t didn't put the card face up on top of the library")
	}
	if !strings.Contains(stripANSI(m.View()), "top 1 face up") {
		t.Error("the library doesn't show the card on top")
	}
}

func TestMulliganDrawsANewSevenAndSaysWhatToBottom(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "M")
	g := m.focusedFish().game
	if g.Mulligans != 1 || g.Count(goldfish.Hand) != 7 {
		t.Errorf("mulligans %d, hand %d", g.Mulligans, g.Count(goldfish.Hand))
	}
	if !strings.Contains(m.notice, "put 1 on the bottom with m B") {
		t.Errorf("notice %q", m.notice)
	}
}

func TestRLooksAtTheNextCard(t *testing.T) {
	m := goldfished(t)
	m = drive(m, "r", "r")
	if g := m.focusedFish().game; g.Known() != 2 {
		t.Errorf("%d face up after r r", g.Known())
	}
	if !strings.Contains(stripANSI(m.View()), "top 2 face up") {
		t.Error("the library doesn't say what's face up")
	}
}

// The game's keys are offered where they work, and only there.
func TestAGamesKeysAreOfferedWhereTheyWork(t *testing.T) {
	m := goldfished(t)
	cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "?")
	// The leader's menu along the top has space u, "undo close".
	shown := func(m Model) string {
		view := strings.ReplaceAll(stripANSI(m.View()), "u undo close", "")
		return strings.ReplaceAll(view, "/ filter · b clear all", "")
	}
	view := shown(m)
	for _, want := range []string{"enter play", "m move to…", "d draw", "n next turn", "r look at", "M mulligan", "R start over", "K J half page"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q not offered in the hand:\n%s", want, view)
		}
	}
	for _, gone := range []string{"t tap", "U untap all", "u undo", "i search", "/ filter"} {
		if strings.Contains(view, gone) {
			t.Errorf("%q offered in the hand, where it does nothing:\n%s", gone, view)
		}
	}
	cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	if view := stripANSI(m.View()); !strings.Contains(view, "enter cast (→ graveyard)") {
		t.Errorf("enter on an instant doesn't say where it goes:\n%s", view)
	}
	cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter")
	cursorOn(t, m, "Forest", goldfish.Battlefield)
	view = shown(m)
	if !strings.Contains(view, "t tap") || !strings.Contains(view, "u undo") || strings.Contains(view, "enter play") {
		t.Errorf("on the battlefield, t and u should be offered and enter not:\n%s", view)
	}
	m = drive(m, "t")
	if view := stripANSI(m.View()); !strings.Contains(view, "t untap") || !strings.Contains(view, "U untap all") {
		t.Errorf("a tapped card doesn't offer untap:\n%s", view)
	}
	// While m waits, only its menu is offered, with ? on or off.
	m = drive(m, "m")
	view = stripANSI(m.View())
	if !strings.Contains(view, "graveyard") || strings.Contains(view, "next turn") {
		t.Errorf("while m waits the game's keys are still offered:\n%s", view)
	}
	m = drive(m, "esc", "?", "m")
	if view := stripANSI(m.View()); !strings.Contains(view, "esc cancel") {
		t.Errorf("without ?, m doesn't say how to leave:\n%s", view)
	}
}

func TestTheLeaderMenuOffersGoldfish(t *testing.T) {
	m := drive(sized(170, 40), "space", "d", "space")
	if view := stripANSI(m.View()); !strings.Contains(view, "g goldfish") {
		t.Errorf("space doesn't offer g goldfish:\n%s", view)
	}
}

func TestAGameComesBackAfterQuitting(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	resolveFish = func([]deck.Entry) ([]deck.Card, error) { return nil, nil }
	t.Cleanup(func() { resolveFish = deck.Resolve })
	m := goldfished(t)
	land := cursorOn(t, m, "Forest", goldfish.Hand)
	m = drive(m, "enter")
	cursorOn(t, m, "Forest", goldfish.Battlefield)
	m = drive(m, "t", "n")
	before := m.focusedFish().game.Save()
	_ = land
	m.saveSession()

	back := sized(170, 50)
	back = settle(back, back.restore())
	v := back.focusedFish()
	if v == nil {
		t.Fatal("the game didn't come back")
	}
	if v.name != "query" || v.game.Turn != 2 {
		t.Errorf("came back as %q on turn %d", v.name, v.game.Turn)
	}
	after := v.game.Save()
	for z, cards := range before.Zones {
		if len(after.Zones[z]) != len(cards) {
			t.Fatalf("%s holds %d, want %d", z, len(after.Zones[z]), len(cards))
		}
		for i := range cards {
			if after.Zones[z][i].Name != cards[i].Name || after.Zones[z][i].Tapped != cards[i].Tapped {
				t.Fatalf("%s[%d] is %+v, want %+v", z, i, after.Zones[z][i], cards[i])
			}
		}
	}
}
