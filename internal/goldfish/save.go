package goldfish

import (
	"math/rand/v2"

	"ttr/internal/deck"
)

// A game as it is kept between sessions: each zone's cards in order, by
// what finds the card again. The undo history isn't kept.

// Saved is a game as session.json keeps it.
type Saved struct {
	Turn      int                    `json:"turn"`
	Mulligans int                    `json:"mulligans,omitempty"`
	Known     int                    `json:"known,omitempty"`
	Zones     map[string][]SavedCard `json:"zones"`
}

// SavedCard is one card, by name and printing.
type SavedCard struct {
	Name      string   `json:"name"`
	Set       string   `json:"set,omitempty"`
	Number    string   `json:"number,omitempty"`
	Commander bool     `json:"commander,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Tapped    bool     `json:"tapped,omitempty"`
}

// Entry is the deck line that finds the card again.
func (s SavedCard) Entry() deck.Entry {
	e := deck.Entry{Qty: 1, Name: s.Name, Set: s.Set, Collector: s.Number, Tags: s.Tags}
	if s.Commander {
		e.Section = "commander"
	}
	return e
}

// Save is the game as it is kept.
func (g *Game) Save() Saved {
	s := Saved{Turn: g.Turn, Mulligans: g.Mulligans, Known: g.known, Zones: map[string][]SavedCard{}}
	for z := range zoneCount {
		for _, id := range g.zones[z] {
			c := g.cards[id]
			s.Zones[z.String()] = append(s.Zones[z.String()], SavedCard{
				Name: c.Card.Card.Name, Set: c.Card.Card.Set, Number: c.Card.Card.CollectorNumber,
				Commander: c.Card.Commander, Tags: c.Card.Tags, Tapped: c.Tapped,
			})
		}
	}
	return s
}

// Entries is every card a kept game needs found, for deck.Resolve.
func (s Saved) Entries() []deck.Entry {
	var out []deck.Entry
	for z := range zoneCount {
		for _, c := range s.Zones[z.String()] {
			out = append(out, c.Entry())
		}
	}
	return out
}

// Load puts a kept game back. find turns a kept card into the card; one it
// can't find comes back with its name only, which is still a card you can
// play.
func Load(s Saved, find func(SavedCard) (deck.Card, bool), seed uint64) *Game {
	g := &Game{rng: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)), Turn: max(s.Turn, 1), Mulligans: s.Mulligans}
	for z := range zoneCount {
		for _, sc := range s.Zones[z.String()] {
			c, ok := find(sc)
			if !ok {
				c = deck.Card{Qty: 1, Commander: sc.Commander, Tags: sc.Tags}
				c.Card.Name = sc.Name
			}
			c.Qty = 1
			g.zones[z] = append(g.zones[z], len(g.cards))
			g.cards = append(g.cards, Card{Card: c, Tapped: sc.Tapped && z == Battlefield})
		}
	}
	g.known = min(max(s.Known, 0), len(g.zones[Library]))
	return g
}
