package goldfish

import (
	"testing"

	"ttr/internal/deck"
	"ttr/internal/mtg"
)

func card(name, typeLine string, qty int) deck.Card {
	return deck.Card{Qty: qty, Card: mtg.Card{Name: name, TypeLine: typeLine}}
}

// sample is a 60-card pile and a commander.
func sample() []deck.Card {
	cmdr := card("Ghen", "Legendary Creature — Human", 1)
	cmdr.Commander = true
	return []deck.Card{
		cmdr,
		card("Forest", "Basic Land — Forest", 30),
		card("Llanowar Elves", "Creature — Elf Druid", 20),
		card("Lightning Bolt", "Instant", 10),
	}
}

func TestANewGameDealsSevenAndPutsTheCommanderInTheCommandZone(t *testing.T) {
	g := New(sample(), 1)
	if g.Size() != 61 {
		t.Fatalf("%d cards in the game, want every copy: 61", g.Size())
	}
	if g.Count(Hand) != 7 || g.Count(Library) != 53 || g.Count(Command) != 1 {
		t.Errorf("hand %d, library %d, command %d; want 7, 53, 1", g.Count(Hand), g.Count(Library), g.Count(Command))
	}
	if c := g.Card(g.Cards(Command)[0]); c.Card.Card.Name != "Ghen" || c.Card.Qty != 1 {
		t.Errorf("command zone holds %+v", c.Card)
	}
	if g.Turn != 1 || g.CanUndo() {
		t.Errorf("turn %d, undo %v: a new game starts on turn 1 with nothing to undo", g.Turn, g.CanUndo())
	}
}

func TestTheSameSeedDealsTheSameGame(t *testing.T) {
	a, b := New(sample(), 7), New(sample(), 7)
	for i, id := range a.Cards(Library) {
		if b.Cards(Library)[i] != id {
			t.Fatal("two games from one seed differ")
		}
	}
}

func TestDrawTakesFromTheTopAndStopsAtAnEmptyLibrary(t *testing.T) {
	g := New(sample(), 1)
	top := g.Cards(Library)[0]
	if d := g.Draw(1); len(d) != 1 || d[0] != top {
		t.Fatalf("drew %v, want the top card %d", d, top)
	}
	g.Draw(100)
	if g.Count(Library) != 0 || g.Count(Hand) != 60 {
		t.Errorf("library %d, hand %d after drawing it all", g.Count(Library), g.Count(Hand))
	}
	undos := len(g.undo)
	if d := g.Draw(1); d != nil || len(g.undo) != undos {
		t.Error("drawing from an empty library did something")
	}
}

func TestNextTurnUntapsAndDraws(t *testing.T) {
	g := New(sample(), 1)
	land := g.Cards(Hand)[0]
	g.Move(land, Battlefield, false)
	g.Tap(land)
	if !g.Card(land).Tapped {
		t.Fatal("tap didn't tap")
	}
	hand := g.Count(Hand)
	g.NextTurn()
	if g.Turn != 2 || g.Card(land).Tapped || g.Count(Hand) != hand+1 {
		t.Errorf("turn %d, tapped %v, hand %d→%d", g.Turn, g.Card(land).Tapped, hand, g.Count(Hand))
	}
}

func TestMulliganShufflesTheHandBackAndDrawsSeven(t *testing.T) {
	g := New(sample(), 1)
	g.Move(g.Cards(Hand)[0], Library, true)
	g.Mulligan()
	if g.Count(Hand) != 7 || g.Count(Library) != 53 || g.Mulligans != 1 {
		t.Errorf("hand %d, library %d, mulligans %d", g.Count(Hand), g.Count(Library), g.Mulligans)
	}
}

func TestMoveUntapsWhatLeavesTheBattlefield(t *testing.T) {
	g := New(sample(), 1)
	id := g.Cards(Hand)[0]
	if !g.Move(id, Battlefield, false) || !g.Tap(id) {
		t.Fatal("couldn't play and tap")
	}
	g.Move(id, Graveyard, false)
	if z, _ := g.ZoneOf(id); z != Graveyard || g.Card(id).Tapped {
		t.Errorf("in %v, tapped %v", z, g.Card(id).Tapped)
	}
	if g.Move(id, Graveyard, false) {
		t.Error("moving a card to the zone it is in did something")
	}
	if g.Tap(id) {
		t.Error("a card in the graveyard tapped")
	}
}

func TestLookingAndPuttingBackKeepTrackOfTheFaceUpCards(t *testing.T) {
	g := New(sample(), 1)
	if !g.Look() || !g.Look() || g.Known() != 2 {
		t.Fatalf("two looks: %d known", g.Known())
	}
	first := g.Cards(Library)[0]
	second := g.Cards(Library)[1]
	// Scry: the first to the bottom, the second stays on top.
	g.Move(first, Library, true)
	if g.Known() != 1 || g.Cards(Library)[0] != second || g.Cards(Library)[g.Count(Library)-1] != first {
		t.Errorf("after bottoming the top card: known %d", g.Known())
	}
	// A card from the hand on top is one you know.
	h := g.Cards(Hand)[0]
	g.Move(h, Library, false)
	if g.Known() != 2 || g.Cards(Library)[0] != h {
		t.Errorf("after putting a card from hand on top: known %d", g.Known())
	}
	g.Draw(2)
	if g.Known() != 0 {
		t.Errorf("drawing the face-up cards left %d known", g.Known())
	}
	// Looking stops at the end of the library.
	g.Draw(100)
	if g.Look() {
		t.Error("looked at an empty library")
	}
}

func TestUndoTakesBackEachActionInTurn(t *testing.T) {
	g := New(sample(), 1)
	hand := append([]int(nil), g.Cards(Hand)...)
	id := hand[0]
	g.Move(id, Battlefield, false)
	g.Tap(id)
	g.NextTurn()
	g.Undo()
	if g.Turn != 1 || !g.Card(id).Tapped {
		t.Error("undo didn't take back the turn")
	}
	g.Undo()
	g.Undo()
	if z, _ := g.ZoneOf(id); z != Hand {
		t.Errorf("after three undos the card is in %v", z)
	}
	for i, h := range g.Cards(Hand) {
		if hand[i] != h {
			t.Fatal("the hand isn't back as it was")
		}
	}
	if g.Undo() {
		t.Error("undid past the deal")
	}
}

func TestRestartDealsAgainAndCanBeUndone(t *testing.T) {
	g := New(sample(), 1)
	g.Move(g.Cards(Command)[0], Battlefield, false)
	g.NextTurn()
	g.Restart()
	if g.Turn != 1 || g.Count(Command) != 1 || g.Count(Hand) != 7 {
		t.Errorf("turn %d, command %d, hand %d", g.Turn, g.Count(Command), g.Count(Hand))
	}
	g.Undo()
	if g.Turn != 2 {
		t.Error("restart couldn't be undone")
	}
}

func TestPlayZone(t *testing.T) {
	for typeLine, want := range map[string]Zone{
		"Instant":               Graveyard,
		"Sorcery":               Graveyard,
		"Kindred Instant — Elf": Graveyard,
		"Basic Land — Forest":   Battlefield,
		"Creature — Elf // Sorcery — Adventure": Battlefield,
		"Sorcery // Creature — Human":           Graveyard,
		"Legendary Enchantment Creature — God":  Battlefield,
		"":                                      Battlefield,
	} {
		if got := PlayZone(card("x", typeLine, 1)); got != want {
			t.Errorf("%q plays to %v, want %v", typeLine, got, want)
		}
	}
}

func TestASavedGameComesBackAsItWas(t *testing.T) {
	g := New(sample(), 1)
	id := g.Cards(Hand)[0]
	g.Move(id, Battlefield, false)
	g.Tap(id)
	g.Look()
	g.NextTurn()
	s := g.Save()
	if len(s.Entries()) != 61 {
		t.Fatalf("%d entries kept", len(s.Entries()))
	}
	back := Load(s, func(sc SavedCard) (deck.Card, bool) {
		c := card(sc.Name, "", 1)
		c.Commander = sc.Commander
		return c, true
	}, 2)
	if back.Turn != g.Turn || back.Known() != g.Known() {
		t.Errorf("turn %d known %d, want %d %d", back.Turn, back.Known(), g.Turn, g.Known())
	}
	for z := range zoneCount {
		if back.Count(z) != g.Count(z) {
			t.Fatalf("%v holds %d, want %d", z, back.Count(z), g.Count(z))
		}
		for i, bid := range back.Cards(z) {
			a, b := g.Card(g.Cards(z)[i]), back.Card(bid)
			if a.Card.Card.Name != b.Card.Card.Name {
				t.Fatalf("%v[%d] is %s, want %s", z, i, b.Card.Card.Name, a.Card.Card.Name)
			}
		}
	}
	if back.Count(Command) != 1 || !back.Card(back.Cards(Command)[0]).Card.Commander {
		t.Error("the commander lost its place")
	}
	// A card that can't be found still comes back, by name.
	lost := Load(s, func(SavedCard) (deck.Card, bool) { return deck.Card{}, false }, 2)
	if lost.Size() != 61 || lost.Card(0).Card.Card.Name == "" {
		t.Error("unfound cards were dropped")
	}
}
