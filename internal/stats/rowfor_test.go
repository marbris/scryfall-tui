package stats

import (
	"testing"

	"ttr/internal/deck"
	"ttr/internal/mtg"
)

func TestEveryRowCanBeFoundAgainWithoutTheCards(t *testing.T) {
	cards := []deck.Card{
		{Qty: 1, Tags: []string{"ramp"}, Card: mtg.Card{Name: "Sol Ring", TypeLine: "Artifact", CMC: 1, Rarity: "uncommon", Prices: mtg.Prices{USD: "1.50"}}},
		{Qty: 1, Card: mtg.Card{Name: "Elf", TypeLine: "Creature — Elf", CMC: 1, Colors: []string{"G"}, Rarity: "bonus"}},
		{Qty: 1, Card: mtg.Card{Name: "Fireball", TypeLine: "Sorcery", ManaCost: "{X}{R}", CMC: 1, Colors: []string{"R"}, Rarity: "common"}},
	}
	for _, g := range GroupsBy(cards, cards, Options{Open: map[string]bool{"type:Creature": true}}) {
		for _, r := range g.Rows {
			got, ok := RowFor(r.Group, r.Label, r.Path)
			if !ok || !got.Same(&r) {
				t.Errorf("%s/%s (%s) found as %+v, %v", r.Group, r.Label, r.Path, got, ok)
				continue
			}
			for _, c := range cards {
				if got.Match(c) != r.Match(c) {
					t.Errorf("%s/%s matches %s differently found again", r.Group, r.Label, c.Card.Name)
				}
			}
		}
	}
	if _, ok := RowFor("Color", "Purple", ""); ok {
		t.Error("found a color that isn't one")
	}
}

func TestAComputedTagSitsAmongTheTags(t *testing.T) {
	cards := []deck.Card{
		{Qty: 1, Tags: []string{"ramp"}, Card: mtg.Card{Name: "Sol Ring"}},
		{Qty: 2, Card: mtg.Card{Name: "Elf"}},
	}
	elf := func(c deck.Card) bool { return c.Card.Name == "Elf" }
	none := func(deck.Card) bool { return false }
	var tags []Row
	for _, g := range GroupsBy(cards, cards, Options{Computed: []Computed{{"dorks", elf}, {"nothing", none}}}) {
		if g.Title == "Tags" {
			tags = g.Rows
		}
	}
	if len(tags) == 0 || tags[0].Path != "ctag:dorks" || tags[0].Count != 2 {
		t.Fatalf("tags %+v", tags)
	}
	for _, r := range tags {
		if r.Label == "nothing" {
			t.Error("a computed tag no card has has a row")
		}
	}
	if name, ok := CtagName(tags[0]); !ok || name != "dorks" || tags[0].FilterName() != "ctag:dorks" {
		t.Errorf("named %q %v, filter name %q", name, ok, tags[0].FilterName())
	}
}
