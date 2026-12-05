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
	Token     bool     `json:"token,omitempty"`
	Counters  int      `json:"counters,omitempty"`
	Note      string   `json:"note,omitempty"`
	// On is the card it's attached to, by its place on the battlefield
	// counting from 1; 0 for none.
	On int `json:"on,omitempty"`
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
	place := map[int]int{}
	for i, id := range g.zones[Battlefield] {
		place[id] = i + 1
	}
	for z := range zoneCount {
		for _, id := range g.zones[z] {
			c := g.cards[id]
			sc := SavedCard{
				Name: c.Card.Card.Name, Set: c.Card.Card.Set, Number: c.Card.Card.CollectorNumber,
				Commander: c.Card.Commander, Tags: c.Card.Tags, Tapped: c.Tapped,
				Token: c.Token, Counters: c.Counters, Note: c.Note,
			}
			if c.AttachedTo >= 0 {
				sc.On = place[c.AttachedTo]
			}
			s.Zones[z.String()] = append(s.Zones[z.String()], sc)
		}
	}
	return s
}

// Entries is every card of the deck a kept game needs found, for
// deck.Resolve. Tokens aren't among them: deck.Resolve doesn't know them.
func (s Saved) Entries() []deck.Entry {
	var out []deck.Entry
	for z := range zoneCount {
		for _, c := range s.Zones[z.String()] {
			if !c.Token {
				out = append(out, c.Entry())
			}
		}
	}
	return out
}

// HasTokens reports whether a kept game has tokens to find.
func (s Saved) HasTokens() bool {
	for _, cards := range s.Zones {
		for _, c := range cards {
			if c.Token {
				return true
			}
		}
	}
	return false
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
			gc := newCard(c)
			gc.Token = sc.Token
			if z == Battlefield {
				gc.Tapped = sc.Tapped
			}
			if Counting(z) {
				gc.Counters = sc.Counters
			}
			if Noting(z) {
				gc.Note = sc.Note
			}
			if gc.Token && z != Battlefield {
				continue // a token anywhere else would have gone
			}
			g.zones[z] = append(g.zones[z], len(g.cards))
			g.cards = append(g.cards, gc)
		}
	}
	// Attachments, by place on the battlefield, once every card is there.
	bf := g.zones[Battlefield]
	for i, sc := range s.Zones[Battlefield.String()] {
		if i < len(bf) && sc.On > 0 && sc.On <= len(bf) && sc.On-1 != i {
			g.cards[bf[i]].AttachedTo = bf[sc.On-1]
		}
	}
	g.known = min(max(s.Known, 0), len(g.zones[Library]))
	return g
}
