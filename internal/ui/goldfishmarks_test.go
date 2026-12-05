package ui

import (
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/diskcache"
	"ttr/internal/goldfish"
	"ttr/internal/mtg"
	"ttr/internal/tokens"
)

// withTokens puts a small token list in use: Treasure, which the sample's
// Llanowar Elves make (for the test), and two Soldiers.
func withTokens(t *testing.T) []tokens.Token {
	t.Helper()
	ts := []tokens.Token{
		{Card: mtg.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure", Set: "tclb", CollectorNumber: "20"},
			MadeBy: []string{"Llanowar Elves"}},
		{Card: mtg.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: "1", Toughness: "1", Colors: []string{"W"}}},
		{Card: mtg.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: "2", Toughness: "2", Colors: []string{"W"}}},
	}
	before := tokens.Current()
	tokens.SetCurrent(tokens.New(ts))
	t.Cleanup(func() { tokens.SetCurrent(before) })
	return ts
}

// played puts the first card named name from the hand onto the
// battlefield, and the cursor on it.
func played(t *testing.T, m Model, name string) (Model, int) {
	t.Helper()
	id := cursorOn(t, m, name, goldfish.Hand)
	m = drive(m, "enter")
	cursorOnID(t, m, id)
	return m, id
}

func cursorOnID(t *testing.T, m Model, id int) {
	t.Helper()
	v := m.focusedFish()
	for i, other := range v.order() {
		if other == id {
			v.at = i
			return
		}
	}
	t.Fatalf("card %d isn't on screen", id)
}

func TestPlusAndMinusPutCountersOnACardAndSayWhatItIsNow(t *testing.T) {
	m := goldfished(t)
	m, elf := played(t, m, "Llanowar Elves")
	m = drive(m, "+", "=", "+", "-")
	g := m.focusedFish().game
	if g.Card(elf).Counters != 2 {
		t.Fatalf("%d counters after + = + -", g.Card(elf).Counters)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "+2/+2 → 3/3") {
		t.Errorf("the counters aren't shown under the card:\n%s", view)
	}
	// One undo takes back one counter.
	m = drive(m, "u")
	if g.Card(elf).Counters != 3 {
		t.Errorf("undo left %d counters, want 3", g.Card(elf).Counters)
	}
	// None in the hand.
	bolt := cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	m = drive(m, "+")
	if g.Card(bolt).Counters != 0 {
		t.Error("a card in the hand took a counter")
	}
}

func TestWWritesANoteAndEmptyRubsItOut(t *testing.T) {
	m := goldfished(t)
	m, elf := played(t, m, "Llanowar Elves")
	m = drive(m, "w")
	if p := m.ws.current(); p.asking != askFishNote {
		t.Fatal("w raised no prompt")
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "enter write it") || !strings.Contains(view, "esc leave") {
		t.Errorf("the note prompt doesn't say its keys:\n%s", view)
	}
	m = drive(m, "summoning sick", "enter")
	g := m.focusedFish().game
	if g.Card(elf).Note != "summoning sick" {
		t.Fatalf("note %q", g.Card(elf).Note)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "summoning sick") {
		t.Errorf("the note isn't shown:\n%s", view)
	}
	m = drive(m, "w")
	m.ws.current().askInput.SetValue("")
	m = drive(m, "enter")
	if g.Card(elf).Note != "" {
		t.Errorf("an empty note left %q", g.Card(elf).Note)
	}
	// Not in the hand.
	cursorOn(t, m, "Lightning Bolt", goldfish.Hand)
	m = drive(m, "w")
	if m.ws.current().asking != askNone || !strings.Contains(m.notice, "notes go on") {
		t.Errorf("w in the hand: notice %q", m.notice)
	}
}

func TestVPicksCardsAndTheKeysActOnThemAllAtOnce(t *testing.T) {
	m := goldfished(t)
	v := m.focusedFish()
	v.at = 0
	m = drive(m, "v", "v")
	if len(v.picks) != 2 || v.at != 2 {
		t.Fatalf("picks %v, cursor %d", v.picks, v.at)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "esc drop picks") && !strings.Contains(view, "▸") {
		t.Errorf("the picks aren't marked:\n%s", view)
	}
	m = drive(m, "m", "e")
	g := v.game
	if g.Count(goldfish.Exile) != 2 || len(v.picks) != 0 {
		t.Fatalf("exile %d, picks left %v", g.Count(goldfish.Exile), v.picks)
	}
	m = drive(m, "u")
	if g.Count(goldfish.Exile) != 0 || g.Count(goldfish.Hand) != 7 {
		t.Errorf("one undo left exile %d, hand %d", g.Count(goldfish.Exile), g.Count(goldfish.Hand))
	}
	// esc drops picks before anything else.
	v.at = 0
	m = drive(m, "v")
	m = drive(m, "esc")
	if len(v.picks) != 0 {
		t.Error("esc didn't drop the picks")
	}
}

func TestAAttachesThePicksUnderTheCardAndAgainDetaches(t *testing.T) {
	m := goldfished(t)
	m, first := played(t, m, "Llanowar Elves")
	m, second := played(t, m, "Llanowar Elves")
	m = drive(m, "v")
	cursorOnID(t, m, first)
	m = drive(m, "a")
	g := m.focusedFish().game
	if g.Card(second).AttachedTo != first {
		t.Fatalf("attached to %d, want %d; notice %q", g.Card(second).AttachedTo, first, m.notice)
	}
	if !strings.Contains(m.notice, "1 attached to Llanowar Elves") {
		t.Errorf("notice %q", m.notice)
	}
	// Drawn under its host, indented.
	order := m.focusedFish().order()
	for i, id := range order {
		if id == first && (i+1 >= len(order) || order[i+1] != second) {
			t.Errorf("the attached card isn't under its host: %v", order)
		}
	}
	found := false
	for _, line := range strings.Split(stripANSI(m.View()), "\n") {
		if strings.Contains(line, "    Llanowar Elves") || strings.Contains(line, "  ▸ Llanowar Elves") || strings.Contains(line, "    Llanowar") {
			found = true
		}
	}
	if !found {
		t.Errorf("no indented row:\n%s", stripANSI(m.View()))
	}
	cursorOnID(t, m, second)
	m = drive(m, "?")
	if view := stripANSI(m.View()); !strings.Contains(view, "a detach") {
		t.Errorf("an attached card doesn't offer detach:\n%s", view)
	}
	m = drive(m, "a")
	if g.Card(second).AttachedTo != -1 {
		t.Error("a on an attached card didn't detach it")
	}
}

func TestIMakesATokenByNameWithTabCompletion(t *testing.T) {
	withTokens(t)
	m := goldfished(t)
	m = drive(m, "i")
	p := m.ws.current()
	if p.asking != askFishToken {
		t.Fatal("i raised no token prompt")
	}
	if !strings.Contains(m.notice, "this deck makes") || !strings.Contains(m.notice, "Treasure") {
		t.Errorf("the prompt doesn't say what the deck makes: %q", m.notice)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "tab shift+tab the deck's own tokens") || !strings.Contains(view, "esc leave") {
		t.Errorf("the token prompt's keys:\n%s", view)
	}
	// tab on nothing is the deck's own token.
	m = drive(m, "tab")
	if got := p.askInput.Value(); got != "Treasure" {
		t.Errorf("tab on nothing gave %q", got)
	}
	p.askInput.SetValue("3 sol")
	m = drive(m, "tab")
	if got := p.askInput.Value(); got != "3 Soldier " && got != "3 Soldier" {
		t.Errorf("tab on 3 sol gave %q", got)
	}
	if !strings.Contains(m.notice, "Soldier 1/1") || !strings.Contains(m.notice, "Soldier 2/2") {
		t.Errorf("the Soldiers aren't listed: %q", m.notice)
	}
	m = drive(m, "tab")
	if got := p.askInput.Value(); got != "3 Soldier 1/1" {
		t.Errorf("tab again gave %q", got)
	}
	m = drive(m, "enter")
	g := m.focusedFish().game
	if g.TokenCount() != 3 {
		t.Fatalf("%d tokens; notice %q", g.TokenCount(), m.notice)
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "3 tokens") {
		t.Errorf("the battlefield doesn't count the tokens:\n%s", view)
	}
	// i enter makes another of the last.
	m = drive(m, "i")
	if p.askInput.Value() != "Soldier 1/1" {
		t.Errorf("i starts with %q", p.askInput.Value())
	}
	m = drive(m, "enter")
	if g.TokenCount() != 4 {
		t.Errorf("i enter made none: %d", g.TokenCount())
	}
	// One undo takes back the three made at once... after the fourth.
	m = drive(m, "u", "u")
	if g.TokenCount() != 0 {
		t.Errorf("two undos left %d tokens", g.TokenCount())
	}
	// An ambiguous name asks again.
	m = drive(m, "i")
	p.askInput.SetValue("soldier")
	m = drive(m, "enter")
	if p.asking != askFishToken || !strings.Contains(m.notice, "2 tokens fit") {
		t.Errorf("an ambiguous name: asking %v, notice %q", p.asking, m.notice)
	}
}

func TestATokenThatLeavesTheBattlefieldIsGone(t *testing.T) {
	withTokens(t)
	m := goldfished(t)
	m = drive(m, "i")
	m.ws.current().askInput.SetValue("treasure")
	m = drive(m, "enter")
	g := m.focusedFish().game
	if g.TokenCount() != 1 {
		t.Fatal("no Treasure")
	}
	m = drive(m, "m", "g")
	if g.TokenCount() != 0 || g.Count(goldfish.Graveyard) != 0 {
		t.Errorf("tokens %d, graveyard %d", g.TokenCount(), g.Count(goldfish.Graveyard))
	}
}

// The keys of phase 2 are offered where they work, and only there.
func TestCounterNoteAttachAndTokenKeysAreOfferedWhereTheyWork(t *testing.T) {
	withTokens(t)
	m := goldfished(t)
	cursorOn(t, m, "Llanowar Elves", goldfish.Hand)
	m = drive(m, "?")
	shown := func(m Model) string { return strings.ReplaceAll(stripANSI(m.View()), "u undo close", "") }
	view := shown(m)
	for _, want := range []string{"v pick", "i make a token"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q not offered in the hand:\n%s", want, view)
		}
	}
	for _, gone := range []string{"+1/+1 counter", "w note", "a attach", "a detach"} {
		if strings.Contains(view, gone) {
			t.Errorf("%q offered in the hand:\n%s", gone, view)
		}
	}
	m, _ = played(t, m, "Llanowar Elves")
	view = shown(m)
	for _, want := range []string{"+ - +1/+1 counter", "w note", "v pick"} {
		if !strings.Contains(view, want) {
			t.Errorf("%q not offered on the battlefield:\n%s", want, view)
		}
	}
	if strings.Contains(view, "a attach") {
		t.Errorf("attach offered with nothing picked:\n%s", view)
	}
	m, _ = played(t, m, "Llanowar Elves")
	m = drive(m, "v")
	cursorOn(t, m, "Llanowar Elves", goldfish.Battlefield)
	if view := shown(m); !strings.Contains(view, "a attach the picks here") || !strings.Contains(view, "esc drop picks") {
		t.Errorf("with picks, attach and esc aren't offered:\n%s", view)
	}
	// The token prompt says how to leave with ? off too.
	m = drive(m, "esc", "?", "i")
	if view := stripANSI(m.View()); !strings.Contains(view, "esc leave") || !strings.Contains(view, "enter make it") {
		t.Errorf("without ?, the token prompt doesn't say its keys:\n%s", view)
	}
}

func TestCountersNotesTokensAndAttachmentsComeBackAfterQuitting(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	ts := withTokens(t)
	diskcache.Save("tokens.json", ts)
	resolveFish = func([]deck.Entry) ([]deck.Card, error) { return nil, nil }
	t.Cleanup(func() { resolveFish = deck.Resolve })

	m := goldfished(t)
	m, elf := played(t, m, "Llanowar Elves")
	m = drive(m, "+", "w", "L4", "enter")
	_ = elf
	m = drive(m, "i")
	m.ws.current().askInput.SetValue("Treasure")
	m = drive(m, "enter")
	m, other := played(t, m, "Llanowar Elves")
	m = drive(m, "v")
	cursorOn(t, m, "Treasure", goldfish.Battlefield)
	m = drive(m, "a")
	if m.focusedFish().game.Card(other).AttachedTo < 0 {
		t.Fatal("nothing attached")
	}
	m.saveSession()

	back := sized(170, 50)
	back = settle(back, back.restore())
	v := back.focusedFish()
	if v == nil {
		t.Fatal("the game didn't come back")
	}
	g := v.game
	var counted, treasure, attached bool
	for _, id := range g.Cards(goldfish.Battlefield) {
		c := g.Card(id)
		if c.Counters == 1 && c.Note == "L4" {
			counted = true
		}
		if c.Token && c.Card.Card.Name == "Treasure" && c.Card.Card.TypeLine != "" {
			treasure = true
		}
		if c.AttachedTo >= 0 && g.Card(c.AttachedTo).Token {
			attached = true
		}
	}
	if !counted || !treasure || !attached {
		t.Errorf("came back: counters and note %v, Treasure found %v, attached %v", counted, treasure, attached)
	}
}
