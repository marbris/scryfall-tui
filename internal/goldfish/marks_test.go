package goldfish

import (
	"testing"

	"ttr/internal/deck"
)

// onField plays n cards named name from the hand (drawing until there are
// enough) and hands back their ids.
func onField(t *testing.T, g *Game, name string, n int) []int {
	t.Helper()
	var ids []int
	for len(ids) < n {
		found := false
		for _, id := range g.Cards(Hand) {
			if g.Card(id).Card.Card.Name == name {
				g.Move(id, Battlefield, false)
				ids = append(ids, id)
				found = true
				break
			}
		}
		if !found && len(g.Draw(1)) == 0 {
			t.Fatalf("no %s left to draw", name)
		}
	}
	return ids
}

func TestCountersAndNotesStayWithTheCardUntilItMoves(t *testing.T) {
	g := New(sample(), 1)
	elf := onField(t, g, "Llanowar Elves", 1)[0]
	if !g.AddCounters(elf, 2) || !g.AddCounters(elf, -1) || !g.SetNote(elf, "L4") {
		t.Fatal("counters or a note didn't go on a card on the battlefield")
	}
	if c := g.Card(elf); c.Counters != 1 || c.Note != "L4" {
		t.Errorf("counters %d, note %q", c.Counters, c.Note)
	}
	if g.SetNote(elf, "L4") {
		t.Error("writing the same note again counted as a change")
	}
	g.Move(elf, Exile, false)
	if c := g.Card(elf); c.Counters != 0 || c.Note != "" {
		t.Errorf("a card that moved kept counters %d, note %q", c.Counters, c.Note)
	}
	// In exile it takes them again (suspend's time counters).
	if !g.AddCounters(elf, 3) {
		t.Error("exile takes no counters")
	}
	var inHand int
	for _, id := range g.Cards(Hand) {
		inHand = id
		break
	}
	if g.AddCounters(inHand, 1) || g.SetNote(inHand, "x") {
		t.Error("a card in the hand took a counter or a note")
	}
	cmdr := g.Cards(Command)[0]
	if !g.SetNote(cmdr, "tax 2") || g.AddCounters(cmdr, 1) {
		t.Error("the commander in the command zone takes a note, not counters")
	}
}

func TestAttachingHangsCardsUnderOneAndMovingLetsThemFall(t *testing.T) {
	g := New(sample(), 1)
	elves := onField(t, g, "Llanowar Elves", 3)
	host, aura, sword := elves[0], elves[1], elves[2]
	if n := g.Attach([]int{aura, sword}, host); n != 2 {
		t.Fatalf("attached %d", n)
	}
	if got := g.Attached(host); len(got) != 2 {
		t.Errorf("attached to the host: %v", got)
	}
	// Attaching to an attached card goes under its host: one deep only.
	forest := onField(t, g, "Forest", 1)[0]
	g.Attach([]int{forest}, aura)
	if g.Card(forest).AttachedTo != host {
		t.Errorf("attached to an attached card, it hangs under %d, want the host %d", g.Card(forest).AttachedTo, host)
	}
	if !g.Detach(forest) || g.Card(forest).AttachedTo != -1 {
		t.Error("detach didn't take it off")
	}
	g.Move(host, Graveyard, false)
	if g.Card(aura).AttachedTo != -1 || g.Card(sword).AttachedTo != -1 {
		t.Error("what was attached to a card that left didn't fall off")
	}
	if g.Attach([]int{aura}, host) != 0 {
		t.Error("attached to a card in the graveyard")
	}
}

func TestATokenIsMadeOnTheBattlefieldAndGoneWhenItLeaves(t *testing.T) {
	g := New(sample(), 1)
	size := g.Size()
	tok := g.MakeToken(card("Treasure", "Token Artifact — Treasure", 1))
	if z, _ := g.ZoneOf(tok); z != Battlefield || !g.Card(tok).Token || g.TokenCount() != 1 {
		t.Fatalf("the token is in the %v", z)
	}
	g.Move(tok, Graveyard, false)
	if _, at := g.ZoneOf(tok); at >= 0 || g.Count(Graveyard) != 0 {
		t.Error("a token that left the battlefield is still somewhere")
	}
	g.Undo()
	if z, _ := g.ZoneOf(tok); z != Battlefield {
		t.Error("undo didn't bring the token back")
	}
	g.Restart()
	if g.Size() != size {
		t.Errorf("a new game has %d cards, want the deck's %d: tokens go", g.Size(), size)
	}
}

func TestTogetherIsOneUndo(t *testing.T) {
	g := New(sample(), 1)
	hand := append([]int(nil), g.Cards(Hand)...)
	g.Together(func() {
		for _, id := range hand[:3] {
			g.Move(id, Exile, false)
		}
	})
	if g.Count(Exile) != 3 {
		t.Fatalf("exile holds %d", g.Count(Exile))
	}
	g.Undo()
	if g.Count(Exile) != 0 || g.CanUndo() {
		t.Errorf("one undo left %d in exile, more to undo %v", g.Count(Exile), g.CanUndo())
	}
}

func TestCountersNotesTokensAndAttachmentsAreKept(t *testing.T) {
	g := New(sample(), 1)
	elves := onField(t, g, "Llanowar Elves", 2)
	g.AddCounters(elves[0], 2)
	g.SetNote(elves[0], "stun")
	tok := g.MakeToken(card("Soldier", "Token Creature — Soldier", 1))
	g.Attach([]int{elves[1]}, tok)
	saved := g.Save()
	if len(saved.Entries()) != g.Size()-1 || !saved.HasTokens() {
		t.Errorf("entries %d of %d cards, tokens %v", len(saved.Entries()), g.Size(), saved.HasTokens())
	}
	back := Load(saved, func(sc SavedCard) (deck.Card, bool) {
		return card(sc.Name, "", 1), true
	}, 2)
	bf := back.Cards(Battlefield)
	if len(bf) != 3 {
		t.Fatalf("battlefield %d", len(bf))
	}
	first, second, token := back.Card(bf[0]), back.Card(bf[1]), back.Card(bf[2])
	if first.Counters != 2 || first.Note != "stun" || first.AttachedTo != -1 {
		t.Errorf("first came back %+v", first)
	}
	if !token.Token || second.AttachedTo != bf[2] {
		t.Errorf("token %v, attached to %d", token.Token, second.AttachedTo)
	}
}
