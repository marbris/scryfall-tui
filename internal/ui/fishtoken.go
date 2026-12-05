package ui

import (
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ttr/internal/deck"
	"ttr/internal/goldfish"
	"ttr/internal/keymap"
	"ttr/internal/tokens"
)

// i in a goldfish game: a token, made by name. The tokens are Scryfall's
// (internal/tokens), so the one you make is a real card, with its text in
// the card column and its picture on gx. tab completes the name; with
// nothing typed it walks the tokens the deck's own cards make. A number in
// front makes that many: "3 Treasure".

// tokensMsg is the token list, loaded or fetched.
type tokensMsg struct {
	list *tokens.List
	err  error
	// stale is a kept list older than a week: in use, and fetched again.
	stale bool
}

// loadTokens is the list as kept, or fetched when there's none kept. A
// variable, so tests stay off Scryfall.
var loadTokens = func() tea.Msg {
	if l, fresh, ok := tokens.Kept(); ok {
		return tokensMsg{list: l, stale: !fresh}
	}
	l, err := tokens.Refresh()
	return tokensMsg{list: l, err: err}
}

// refreshTokens fetches the list again, behind one already in use.
var refreshTokens = func() tea.Msg {
	l, err := tokens.Refresh()
	return tokensMsg{list: l, err: err}
}

func (m Model) handleTokens(msg tokensMsg) (tea.Model, tea.Cmd) {
	m.tokensAsked = false
	if msg.err != nil {
		if tokens.Current() == nil {
			m.notice = "the tokens didn't download: " + msg.err.Error()
		}
		return m, nil
	}
	if msg.list != nil {
		tokens.SetCurrent(msg.list)
	}
	if msg.stale {
		m.tokensAsked = true
		return m, refreshTokens
	}
	return m, nil
}

// askToken raises i's prompt, with the last token made in it, and sends
// for the list if it isn't in.
func (m *Model) askToken(v *fishView, p *panel) tea.Cmd {
	p.ask(askFishToken, "token", v.lastToken)
	p.askInput.Placeholder = "a token's name, tab completes it"
	if l := tokens.Current(); l != nil {
		if made := l.MadeBy(v.cardNames()); len(made) > 0 {
			m.notice = "this deck makes " + tokenList(l, made, -1)
		}
		return nil
	}
	if m.tokensAsked {
		return nil
	}
	m.tokensAsked = true
	m.notice = "downloading Scryfall's tokens…"
	return loadTokens
}

// cardNames is every name among the game's own cards: what the tokens it
// makes are found by.
func (v *fishView) cardNames() []string {
	seen := map[string]bool{}
	var out []string
	for id := range v.game.Size() {
		c := v.game.Card(id)
		if n := c.Card.Card.Name; !c.Token && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// splitCount takes the number off the front of what's typed: "3 Treasure"
// is 3 and "Treasure". before is the number and its space, as typed.
func splitCount(s string) (n int, before, rest string) {
	head, tail, ok := strings.Cut(strings.TrimLeft(s, " "), " ")
	if ok {
		if k, err := strconv.Atoi(head); err == nil && k > 0 {
			return min(k, 99), s[:len(s)-len(tail)], tail
		}
	}
	return 1, "", s
}

// completeToken is tab (delta 1) or shift+tab (-1) in i's prompt.
func (m *Model) completeToken(p *panel, delta int) {
	v, ok := p.top().(*fishView)
	if !ok {
		return
	}
	value := p.askInput.Value()
	set := func(s string) string { p.setAsk(s); return p.askInput.Value() }
	l := tokens.Current()

	// Still walking: the input is what the last tab left, so step on.
	if c := p.tagComp; c != nil && c.shown == value && len(c.fits) > 1 && l != nil {
		c.shown = set(c.step(delta))
		m.notice = countedList("tokens", c.fits, c.at)
		return
	}
	p.tagComp = nil
	if l == nil {
		m.notice = "Scryfall's tokens are still downloading"
		return
	}
	_, before, typed := splitCount(value)
	typed = strings.TrimLeft(typed, " ")
	made := l.MadeBy(v.cardNames())
	ids := made
	if typed != "" {
		ids = l.Starting(typed, made)
	}
	fits := make([]string, len(ids))
	for i, id := range ids {
		fits[i] = l.Label(id)
	}
	switch len(fits) {
	case 0:
		if typed == "" {
			m.notice = "no token Scryfall knows is made by this deck's cards: type a name"
		} else {
			m.notice = `no token starts with "` + typed + `"`
		}
		return
	case 1:
		set(before + fits[0])
		m.notice = ""
		return
	}
	filled := before + commonPrefixFold(fits)
	if typed == "" {
		filled = value
	}
	p.tagComp = startWalk(before, fits, value, filled, len(value), set)
	m.notice = countedList("tokens", fits, -1)
}

// tokenList is some tokens by label, for the notice line.
func tokenList(l *tokens.List, ids []int, at int) string {
	labels := make([]string, len(ids))
	for i, id := range ids {
		labels[i] = l.Label(id)
	}
	return countedList("tokens", labels, at)
}

// makeToken is enter in i's prompt: the token named, made, as many times
// as the number in front says.
func (m *Model) makeToken(v *fishView, p *panel, answer string) {
	l := tokens.Current()
	if l == nil {
		m.notice = "Scryfall's tokens are still downloading: try again in a moment"
		p.ask(askFishToken, "token", answer)
		return
	}
	n, _, name := splitCount(answer)
	i, fits, ok := l.Find(name)
	if !ok {
		if fits == 0 {
			m.notice = `no token is called "` + strings.TrimSpace(name) + `"`
		} else {
			m.notice = itoa(fits) + " tokens fit: tab lists them"
		}
		p.ask(askFishToken, "token", answer)
		p.askInput.Placeholder = "a token's name, tab completes it"
		return
	}
	t := l.Tokens[i]
	var last int
	v.game.Together(func() {
		for range n {
			last = v.game.MakeToken(deck.Card{Qty: 1, Card: t.Card})
		}
	})
	v.lastToken = l.Label(i)
	v.picks = nil
	for at, id := range v.order() {
		if id == last {
			v.at = at
		}
	}
	what := l.Label(i)
	if n > 1 {
		what = itoa(n) + " " + what
	}
	m.notice = "made " + what + " · " + keymap.Hint(keymap.Goldfish, keymap.GoldfishToken) + " enter makes another"
}

// writeNote is enter in w's prompt.
func (v *fishView) writeNote(note string) {
	on := v.noting
	v.noting = nil
	v.game.Together(func() {
		for _, id := range on {
			v.game.SetNote(id, note)
		}
	})
	v.picks = nil
}

// fishTokens finds a kept game's tokens in the token list: the printing
// kept, or a token of that name. One it can't find comes back by name.
func fishTokens(s goldfish.Saved) func(goldfish.SavedCard) (deck.Card, bool) {
	l, _, ok := tokens.Kept()
	if !ok && s.HasTokens() {
		l, _ = tokens.Refresh()
	}
	return func(sc goldfish.SavedCard) (deck.Card, bool) {
		if l == nil {
			return deck.Card{}, false
		}
		byName := -1
		for i, t := range l.Tokens {
			if strings.EqualFold(t.Card.Set, sc.Set) && t.Card.CollectorNumber == sc.Number && strings.EqualFold(t.Card.Name, sc.Name) {
				return deck.Card{Qty: 1, Card: t.Card}, true
			}
			if byName < 0 && strings.EqualFold(t.Card.Name, sc.Name) {
				byName = i
			}
		}
		if byName >= 0 {
			return deck.Card{Qty: 1, Card: l.Tokens[byName].Card}, true
		}
		return deck.Card{}, false
	}
}
