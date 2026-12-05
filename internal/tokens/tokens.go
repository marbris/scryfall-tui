// Package tokens is every token Scryfall has, one per oracle text, for a
// goldfish game's i: the token you make is a real card, with its type line,
// text and picture, found by name with tab completion.
//
// The card store leaves tokens out (they aren't cards anyone puts in a
// deck), so the list is the one thing here that comes from a Scryfall
// search: t:token unique:cards, about 840 tokens in five pages. It is kept
// in the cache directory for a week, and an older copy is used at once
// while a new one is fetched (stale-while-revalidate, as elsewhere).
//
// A token's all_parts names the cards that make it, which is how a game
// knows which tokens its own deck makes, and offers those first.
package tokens

import (
	"encoding/json"
	"net/url"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"ttr/internal/diskcache"
	"ttr/internal/fetch"
	"ttr/internal/mtg"
)

// Token is one token, and the names of the cards that make it.
type Token struct {
	Card   mtg.Card `json:"card"`
	MadeBy []string `json:"made_by,omitempty"`
}

// List is every token, each with a label of its own: its name, and as much
// more (power and toughness, colors, keywords) as tells it from the other
// tokens of that name.
type List struct {
	Tokens []Token
	labels []string
	// sorted is the labels' indexes in order, by lowercased label.
	sorted []int
	lower  []string
}

// file is where the list is kept, in the cache directory.
const file = "tokens.json"

// maxAge is how long a kept list is trusted. New tokens come with sets.
const maxAge = 7 * 24 * time.Hour

// SearchURL is Scryfall's search. A variable, for the tests.
var SearchURL = "https://api.scryfall.com/cards/search"

var current atomic.Pointer[List]

// Current is the list in use, nil until one is loaded.
func Current() *List { return current.Load() }

// SetCurrent puts a list in use.
func SetCurrent(l *List) { current.Store(l) }

// Kept is the list as kept on disk, of any age: ok is whether there is
// one, fresh whether it is younger than a week.
func Kept() (l *List, fresh, ok bool) {
	var ts []Token
	fresh, ok = diskcache.Load(file, maxAge, &ts)
	if !ok || len(ts) == 0 {
		return nil, false, false
	}
	return New(ts), fresh, true
}

// related is the part of a Scryfall card's all_parts this reads.
type related struct {
	Component string `json:"component"`
	Name      string `json:"name"`
}

type page struct {
	Data []struct {
		mtg.Card
		AllParts []related `json:"all_parts"`
	} `json:"data"`
	HasMore  bool   `json:"has_more"`
	NextPage string `json:"next_page"`
}

// Refresh fetches the list from Scryfall and keeps it. A failure leaves
// what was kept as it was.
func Refresh() (*List, error) {
	next := SearchURL + "?q=" + url.QueryEscape("t:token unique:cards") + "&order=name"
	var ts []Token
	for next != "" {
		body, err := fetch.Get(next)
		if err != nil {
			return nil, err
		}
		var p page
		if err := json.Unmarshal(body, &p); err != nil {
			return nil, err
		}
		for _, c := range p.Data {
			t := Token{Card: c.Card}
			// What a game never shows: kept small on disk and in memory.
			t.Card.Legalities, t.Card.Prices, t.Card.Games = nil, mtg.Prices{}, nil
			for _, r := range c.AllParts {
				if r.Component != "token" && r.Name != c.Name {
					t.MadeBy = append(t.MadeBy, r.Name)
				}
			}
			ts = append(ts, t)
		}
		next = ""
		if p.HasMore {
			next = p.NextPage
		}
	}
	diskcache.Save(file, ts)
	return New(ts), nil
}

// New is a list of tokens, labelled.
func New(ts []Token) *List {
	l := &List{Tokens: ts, labels: labels(ts)}
	l.lower = make([]string, len(ts))
	l.sorted = make([]int, len(ts))
	for i, s := range l.labels {
		l.lower[i] = strings.ToLower(s)
		l.sorted[i] = i
	}
	sort.SliceStable(l.sorted, func(a, b int) bool { return l.lower[l.sorted[a]] < l.lower[l.sorted[b]] })
	return l
}

// Label is the label of the token at i.
func (l *List) Label(i int) string { return l.labels[i] }

// Starting is every token whose label starts with prefix, ignoring case,
// the tokens in first (in their order) and then the rest, by label.
func (l *List) Starting(prefix string, first []int) []int {
	p := strings.ToLower(prefix)
	var out []int
	seen := map[int]bool{}
	for _, i := range first {
		if strings.HasPrefix(l.lower[i], p) {
			out = append(out, i)
			seen[i] = true
		}
	}
	for _, i := range l.sorted {
		if !seen[i] && strings.HasPrefix(l.lower[i], p) {
			out = append(out, i)
		}
	}
	return out
}

// Find is the token a typed name settles on: the one with that label, or
// the only one with that name, or the only one whose label starts with it.
// Otherwise it hands back how many fit, ok false.
func (l *List) Find(typed string) (i, fits int, ok bool) {
	t := strings.ToLower(strings.TrimSpace(typed))
	if t == "" {
		return 0, 0, false
	}
	var byName []int
	for i := range l.Tokens {
		if l.lower[i] == t {
			return i, 1, true
		}
		if strings.ToLower(l.Tokens[i].Card.Name) == t {
			byName = append(byName, i)
		}
	}
	if len(byName) == 1 {
		return byName[0], 1, true
	}
	if len(byName) > 1 {
		return 0, len(byName), false
	}
	starts := l.Starting(t, nil)
	if len(starts) == 1 {
		return starts[0], 1, true
	}
	return 0, len(starts), false
}

// MadeBy is the tokens any of the named cards make, in the list's order.
func (l *List) MadeBy(names []string) []int {
	want := map[string]bool{}
	for _, n := range names {
		want[strings.ToLower(n)] = true
	}
	var out []int
	for _, i := range l.sorted {
		for _, n := range l.Tokens[i].MadeBy {
			if want[strings.ToLower(n)] {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// labels names each token: its name when that's enough, and otherwise its
// name with as much as it takes to tell it from the others of that name —
// power and toughness, then colors, then keywords, then whether it's an
// artifact. Two still alike are numbered.
func labels(ts []Token) []string {
	steps := func(c mtg.Card) []string {
		pt := ""
		if c.Power != "" || c.Toughness != "" {
			pt = c.Power + "/" + c.Toughness
		}
		kw := strings.ToLower(strings.Join(c.Keywords, " "))
		art := ""
		if strings.Contains(c.TypeLine, "Artifact") {
			art = "artifact"
		}
		return []string{pt, colorWord(c.DisplayColors()), kw, art}
	}
	label := func(c mtg.Card, level int) string {
		parts := []string{c.Name}
		for _, s := range steps(c)[:level] {
			if s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, " ")
	}
	byName := map[string][]int{}
	for i, t := range ts {
		byName[strings.ToLower(t.Card.Name)] = append(byName[strings.ToLower(t.Card.Name)], i)
	}
	out := make([]string, len(ts))
	for _, group := range byName {
		for _, i := range group {
			level := 0
			for ; level < 4; level++ {
				mine, alike := label(ts[i].Card, level), 0
				for _, j := range group {
					if j != i && strings.EqualFold(label(ts[j].Card, level), mine) {
						alike++
					}
				}
				if alike == 0 {
					break
				}
			}
			out[i] = label(ts[i].Card, level)
		}
	}
	// Whatever is still alike is numbered, in the list's order.
	count := map[string]int{}
	for i, s := range out {
		k := strings.ToLower(s)
		count[k]++
		if count[k] > 1 {
			out[i] = s + " " + itoa(count[k])
		}
	}
	return out
}

// colorWord is a token's colors as their letters, or colorless.
func colorWord(cs []string) string {
	if len(cs) == 0 {
		return "colorless"
	}
	return strings.Join(cs, "")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
