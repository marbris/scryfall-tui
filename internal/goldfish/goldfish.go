// Package goldfish is a game of solitaire Magic with one deck: the zones, the
// cards in them and the few things a player does to them in the first turns.
// It is not a rules engine. Nothing here knows what a card does; it only
// knows where each card is, whether it is tapped, and what the game looked
// like before each action, so a misclick can be taken back.
//
// The UI is in internal/ui (goldfish.go). This package has none, so the game
// can be tested without a screen.
package goldfish

import (
	"math/rand/v2"
	"strings"

	"ttr/internal/deck"
)

// Zone is where a card is.
type Zone int

const (
	Library Zone = iota
	Hand
	Battlefield
	Graveyard
	Exile
	Command
	zoneCount
)

var zoneNames = [zoneCount]string{"library", "hand", "battlefield", "graveyard", "exile", "command"}

func (z Zone) String() string {
	if z < 0 || z >= zoneCount {
		return "?"
	}
	return zoneNames[z]
}

// ParseZone is a zone by the name String gives it.
func ParseZone(s string) (Zone, bool) {
	for i, n := range zoneNames {
		if n == s {
			return Zone(i), true
		}
	}
	return 0, false
}

// HandSize is how many cards an opening hand has.
const HandSize = 7

// undoDepth is how many actions back u can go.
const undoDepth = 500

// Card is one copy of a card in the game. A deck's "4 Forest" is four of
// these, each tapped or not on its own.
//
// What a card has on it (taps, counters, a note, what it's attached to) is
// the card's in the zone it's in: a card that moves comes to its new zone
// without any of it, the way a card in the game becomes a new object. A
// token that leaves the battlefield is gone.
type Card struct {
	Card   deck.Card // with Qty 1
	Tapped bool
	// Token is a token made during the game, not a card of the deck.
	Token bool
	// Counters is how many +1/+1 counters it has; below zero, -1/-1 ones.
	Counters int
	// Note is free text written on it: L4, x2, stun.
	Note string
	// AttachedTo is the id of the card it is attached to, -1 for none.
	AttachedTo int
}

// newCard is a card fresh to the game: nothing on it, attached to nothing.
func newCard(c deck.Card) Card {
	c.Qty = 1
	return Card{Card: c, AttachedTo: -1}
}

// clear takes off everything a card has on it in its zone.
func (c *Card) clear() {
	c.Tapped, c.Counters, c.Note, c.AttachedTo = false, 0, "", -1
}

// Game is one game in progress.
type Game struct {
	cards []Card
	// zones holds each zone's cards by id, in order. The library's first
	// card is its top.
	zones [zoneCount][]int
	// Turn is the turn being played, from 1.
	Turn int
	// Mulligans is how many times the opening hand was sent back.
	Mulligans int
	// known is how many cards off the top of the library are face up:
	// looked at, or put there from somewhere you could see them.
	known int

	rng  *rand.Rand
	undo []snapshot
	// grouping is set while Together runs, and grouped once the first
	// change in it has been remembered.
	grouping, grouped bool
	// gen counts changes, for what is worked out from the game and kept.
	gen int
}

type snapshot struct {
	cards     []Card
	zones     [zoneCount][]int
	turn      int
	mulligans int
	known     int
}

// New shuffles a deck and draws an opening hand. The commander starts in the
// command zone. Every copy of a card becomes a card of its own.
func New(cards []deck.Card, seed uint64) *Game {
	g := &Game{rng: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	for _, c := range cards {
		n := c.Qty
		if n < 1 {
			n = 1
		}
		for range n {
			g.cards = append(g.cards, newCard(c))
		}
	}
	g.deal()
	return g
}

// deal puts every card back where a game starts and draws the opening hand.
// The tokens made in the game are gone.
func (g *Game) deal() {
	g.zones = [zoneCount][]int{}
	var deckCards []Card
	for _, c := range g.cards {
		if !c.Token {
			c.clear()
			deckCards = append(deckCards, c)
		}
	}
	g.cards = deckCards
	for id := range g.cards {
		if g.cards[id].Card.Commander {
			g.zones[Command] = append(g.zones[Command], id)
		} else {
			g.zones[Library] = append(g.zones[Library], id)
		}
	}
	g.shuffle()
	g.Turn, g.Mulligans = 1, 0
	g.draw(HandSize)
}

func (g *Game) shuffle() {
	lib := g.zones[Library]
	g.rng.Shuffle(len(lib), func(i, j int) { lib[i], lib[j] = lib[j], lib[i] })
	g.known = 0
}

// Card is the card with an id.
func (g *Game) Card(id int) Card { return g.cards[id] }

// Size is how many cards the game has, in every zone.
func (g *Game) Size() int { return len(g.cards) }

// Cards is a zone's cards by id, in order. The caller must not change it.
func (g *Game) Cards(z Zone) []int { return g.zones[z] }

// Count is how many cards a zone holds.
func (g *Game) Count(z Zone) int { return len(g.zones[z]) }

// Known is how many cards off the top of the library are face up.
func (g *Game) Known() int { return g.known }

// ZoneOf is where a card is, and its place there.
func (g *Game) ZoneOf(id int) (Zone, int) {
	for z := range zoneCount {
		for i, other := range g.zones[z] {
			if other == id {
				return z, i
			}
		}
	}
	return Library, -1
}

// remember keeps the game as it is, for Undo. Called by each action just
// before it changes something, so an action that changes nothing leaves
// nothing to undo.
func (g *Game) remember() {
	g.gen++
	if g.grouping {
		if g.grouped {
			return
		}
		g.grouped = true
	}
	s := snapshot{cards: append([]Card(nil), g.cards...), turn: g.Turn, mulligans: g.Mulligans, known: g.known}
	for z := range zoneCount {
		s.zones[z] = append([]int(nil), g.zones[z]...)
	}
	g.undo = append(g.undo, s)
	if len(g.undo) > undoDepth {
		g.undo = g.undo[len(g.undo)-undoDepth:]
	}
}

// Undo takes back the last action, reporting whether there was one.
func (g *Game) Undo() bool {
	if len(g.undo) == 0 {
		return false
	}
	s := g.undo[len(g.undo)-1]
	g.undo = g.undo[:len(g.undo)-1]
	g.gen++
	g.cards, g.zones, g.Turn, g.Mulligans, g.known = s.cards, s.zones, s.turn, s.mulligans, s.known
	return true
}

// Together runs f as one action: whatever it changes, one Undo takes back.
func (g *Game) Together(f func()) {
	g.grouping, g.grouped = true, false
	defer func() { g.grouping, g.grouped = false, false }()
	f()
}

// Gen changes whenever the game does: what is worked out from it can be
// kept until it moves.
func (g *Game) Gen() int { return g.gen }

// CanUndo reports whether there is an action to take back.
func (g *Game) CanUndo() bool { return len(g.undo) > 0 }

// Draw puts the top n cards of the library into the hand, and hands back
// the ids drawn: fewer than n when the library runs out.
func (g *Game) Draw(n int) []int {
	if n < 1 || len(g.zones[Library]) == 0 {
		return nil
	}
	g.remember()
	return g.draw(n)
}

func (g *Game) draw(n int) []int {
	n = min(n, len(g.zones[Library]))
	drawn := append([]int(nil), g.zones[Library][:n]...)
	g.zones[Library] = g.zones[Library][n:]
	g.zones[Hand] = append(g.zones[Hand], drawn...)
	g.known = max(g.known-n, 0)
	return drawn
}

// NextTurn starts the next turn: everything untaps, and a card is drawn.
// It hands back the card drawn, or -1 from an empty library.
func (g *Game) NextTurn() int {
	g.remember()
	g.Turn++
	g.untapAll()
	if d := g.draw(1); len(d) == 1 {
		return d[0]
	}
	return -1
}

// Mulligan shuffles the hand back into the library and draws a new one of
// the same size as the first. Putting cards on the bottom afterwards (the
// London mulligan) is the player's to do, a card at a time.
func (g *Game) Mulligan() {
	g.remember()
	g.zones[Library] = append(g.zones[Library], g.zones[Hand]...)
	g.zones[Hand] = nil
	g.shuffle()
	g.Mulligans++
	g.draw(HandSize)
}

// Restart shuffles every card back and deals a new game.
func (g *Game) Restart() {
	g.remember()
	g.deal()
}

// Look turns the next card off the top of the library face up, reporting
// whether there was one to turn.
func (g *Game) Look() bool {
	if g.known >= len(g.zones[Library]) {
		return false
	}
	g.remember()
	g.known++
	return true
}

// Counting is whether cards in a zone take counters: on the battlefield,
// and in exile (a suspended card's time counters).
func Counting(z Zone) bool { return z == Battlefield || z == Exile }

// Noting is whether cards in a zone take a note: where they take counters,
// and the command zone (the commander's tax).
func Noting(z Zone) bool { return Counting(z) || z == Command }

// AddCounters puts delta +1/+1 counters on a card (a negative delta takes them
// off, and past none they are -1/-1 counters), where its zone takes them.
func (g *Game) AddCounters(id, delta int) bool {
	if z, _ := g.ZoneOf(id); delta == 0 || !Counting(z) {
		return false
	}
	g.remember()
	g.cards[id].Counters += delta
	return true
}

// SetNote writes a note on a card, or with "" rubs it out, where its zone
// takes one.
func (g *Game) SetNote(id int, note string) bool {
	if z, _ := g.ZoneOf(id); !Noting(z) || g.cards[id].Note == note {
		return false
	}
	g.remember()
	g.cards[id].Note = note
	return true
}

// Host is the card a card hangs under: the one it's attached to, or itself.
func (g *Game) Host(id int) int {
	if h := g.cards[id].AttachedTo; h >= 0 {
		return h
	}
	return id
}

// Attached is the cards attached to a card, in the order they were.
func (g *Game) Attached(id int) []int {
	var out []int
	for _, other := range g.zones[Battlefield] {
		if g.cards[other].AttachedTo == id {
			out = append(out, other)
		}
	}
	return out
}

// Attach puts cards under another on the battlefield: an aura, equipment.
// Attaching to a card that is itself attached attaches to what it hangs
// under, so a card is only ever one deep, and what was attached to a card
// being attached falls off. It hands back how many it attached.
func (g *Game) Attach(ids []int, to int) int {
	if z, _ := g.ZoneOf(to); z != Battlefield {
		return 0
	}
	to = g.Host(to)
	n := 0
	for _, id := range ids {
		if z, _ := g.ZoneOf(id); z != Battlefield || id == to || g.cards[id].AttachedTo == to {
			continue
		}
		g.remember()
		for _, under := range g.Attached(id) {
			g.cards[under].AttachedTo = -1
		}
		g.cards[id].AttachedTo = to
		n++
	}
	return n
}

// Detach takes a card off what it's attached to.
func (g *Game) Detach(id int) bool {
	if g.cards[id].AttachedTo < 0 {
		return false
	}
	g.remember()
	g.cards[id].AttachedTo = -1
	return true
}

// MakeToken puts a token onto the battlefield, and hands back its id.
func (g *Game) MakeToken(c deck.Card) int {
	g.remember()
	t := newCard(c)
	t.Token = true
	g.cards = append(g.cards, t)
	id := len(g.cards) - 1
	g.zones[Battlefield] = append(g.zones[Battlefield], id)
	return id
}

// TokenCount is how many tokens are on the battlefield.
func (g *Game) TokenCount() int {
	n := 0
	for _, id := range g.zones[Battlefield] {
		if g.cards[id].Token {
			n++
		}
	}
	return n
}

// Tap turns a card on the battlefield sideways, or back. A card anywhere
// else isn't tapped, and nothing happens.
func (g *Game) Tap(id int) bool {
	if z, _ := g.ZoneOf(id); z != Battlefield {
		return false
	}
	g.remember()
	g.cards[id].Tapped = !g.cards[id].Tapped
	return true
}

// UntapAll untaps every card, reporting whether any was tapped.
func (g *Game) UntapAll() bool {
	if g.TappedCount() == 0 {
		return false
	}
	g.remember()
	g.untapAll()
	return true
}

func (g *Game) untapAll() {
	for id := range g.cards {
		g.cards[id].Tapped = false
	}
}

// TappedCount is how many cards are tapped.
func (g *Game) TappedCount() int {
	n := 0
	for _, c := range g.cards {
		if c.Tapped {
			n++
		}
	}
	return n
}

// Move puts a card in another zone: at the end of it, or for the library on
// top, or with bottom set at the bottom. A card that changes zones comes
// with nothing on it, and what was attached to it falls off; a token that
// leaves the battlefield is gone. A card put on top of the library is one
// you know, so it stays face up; one put on the bottom is out of sight.
func (g *Game) Move(id int, to Zone, bottom bool) bool {
	from, at := g.ZoneOf(id)
	if at < 0 || (from == to && to != Library) {
		return false
	}
	if from == Library && to == Library {
		// Already where it's going: the top card to the top, the bottom one
		// to the bottom.
		if (!bottom && at == 0) || (bottom && at == len(g.zones[Library])-1) {
			return false
		}
	}
	g.remember()
	g.zones[from] = append(g.zones[from][:at:at], g.zones[from][at+1:]...)
	if from == Library && at < g.known {
		g.known--
	}
	if from != to {
		g.cards[id].clear()
		for _, other := range g.zones[Battlefield] {
			if g.cards[other].AttachedTo == id {
				g.cards[other].AttachedTo = -1
			}
		}
	}
	if g.cards[id].Token && to != Battlefield {
		return true // it ceases to exist
	}
	switch {
	case to == Library && !bottom:
		g.zones[Library] = append([]int{id}, g.zones[Library]...)
		g.known++
	default:
		g.zones[to] = append(g.zones[to], id)
	}
	return true
}

// PlayZone is where a card goes when it is played: an instant or a sorcery
// resolves into the graveyard, and anything else stays on the battlefield.
// For a card with two faces, the front decides.
func PlayZone(c deck.Card) Zone {
	front, _, _ := strings.Cut(c.Card.TypeLine, " // ")
	for _, perm := range []string{"Creature", "Artifact", "Enchantment", "Planeswalker", "Land", "Battle"} {
		if strings.Contains(front, perm) {
			return Battlefield
		}
	}
	if strings.Contains(front, "Instant") || strings.Contains(front, "Sorcery") {
		return Graveyard
	}
	return Battlefield
}
