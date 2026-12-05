package ui

import (
	"maps"
	"slices"
)

// space n: a copy of the panel you're in, beside it, so the same cards can
// be looked at two ways at once — sorted differently, filtered differently,
// one showing the lands and the other the rest.
//
// The copy is taken from what's in hand rather than fetched again, so it
// comes up as it was: cards, sorts, filters, cursor. What was half done —
// a prompt being answered, cards picked with v — stays with the original.

// copyPanel puts a copy of the focused panel to its right and focuses it.
func (m *Model) copyPanel() {
	p := m.ws.current()
	if p == nil {
		return
	}
	var stack []view
	for _, v := range p.stack {
		c := copyView(v)
		if c == nil {
			// A view reached from another — a deck's versions — isn't
			// copied; the copy stops at the one it was reached from.
			break
		}
		stack = append(stack, c)
	}
	if len(p.stack) > 0 && len(stack) == 0 {
		m.notice = "there's one " + p.kind.String() + " panel — it isn't copied"
		return
	}

	c := m.ws.open(p.kind)
	id := c.id
	*c = *p
	c.id = id
	c.stack = stack
	if len(stack) > 0 {
		c.title = stack[len(stack)-1].title()
	}
	c.asking, c.tagComp, c.otagComp, c.filterComp = askNone, nil, nil, nil
	c.filtering, c.filterAll, c.filterAllBefore = false, false, nil
	c.search.Blur()
	c.askInput.Blur()
	c.filterInput.Blur()
	// An answer on its way finds its panel by id, and that is the original.
	c.loading, c.awaitingStore, c.pending = false, false, nil
	if len(stack) == 0 {
		c.searchOpen = true
		c.search.Focus()
	}
}

// copyView is a copy of a view that can stand on its own, or nil.
func copyView(v view) view {
	switch v := v.(type) {
	case *cardList:
		return v.copy()
	case *deckList:
		c := *v
		c.all, c.rows, c.folders = slices.Clone(v.all), slices.Clone(v.rows), slices.Clone(v.folders)
		c.legality, c.colours = maps.Clone(v.legality), maps.Clone(v.colours)
		c.expanded, c.fetching = maps.Clone(v.expanded), map[string]bool{}
		c.confirming, c.moving = nil, nil
		return &c
	case *rulesView:
		c := *v
		c.all, c.rows = slices.Clone(v.all), slices.Clone(v.rows)
		return &c
	case *fishView:
		// The same game, seen twice: a move in one is a move in both.
		return v.copy()
	}
	return nil
}

// hasCard reports whether the panel's rows are cards, one under the
// cursor: a list of cards, or a goldfish game.
func (p *panel) hasCard() bool {
	if p.cardsView() != nil {
		return true
	}
	_, ok := p.top().(*fishView)
	return ok
}

// copy is the list as it stands, sorted and narrowed the same, with nothing
// picked. The rulings are shared: they say the same of a card in either. A
// deck of yours shares its deckState with the copy, so the two are one deck;
// anything else gets cards of its own.
func (l *cardList) copy() *cardList {
	c := *l
	if !l.local() {
		s := *l.deckState
		s.all, s.undo = slices.Clone(l.all), slices.Clone(l.undo)
		c.deckState = &s
	}
	c.marks = map[string]bool{}
	c.members, c.nameSet, c.shownSet = nil, nil, nil
	if l.deck != nil {
		info := *l.deck
		c.deck = &info
	}
	c.refresh()
	return &c
}

// local reports whether the list is a deck of yours.
func (l *cardList) local() bool { return l.deck != nil && l.deck.Local() }

// sharing is the other open lists holding l's deck: the ones an edit to l
// has already changed, whose rows are still the old ones.
func (m Model) sharing(l *cardList) []*cardList {
	var out []*cardList
	for _, d := range m.openDecks() {
		if d.list != l && d.list.deckState == l.deckState {
			out = append(out, d.list)
		}
	}
	return out
}

// refreshSharers redraws the rows of every other panel on l's deck after an
// edit: the cards are already theirs (deckState), but each sorts and
// narrows its own rows from them. An edit that counts as one (tagEdits)
// also moves the global tags, which refresh every list anyway; this is for
// the changes that don't, like fresher card data arriving.
func (m Model) refreshSharers(l *cardList) {
	for _, o := range m.sharing(l) {
		o.refresh()
	}
}

// openList is a list already open on a deck of yours, to share its cards
// with another panel opening the same deck, or nil.
func (m Model) openList(slug string) *cardList {
	for _, d := range m.openDecks() {
		if d.list.local() && d.list.deck.Slug == slug {
			return d.list
		}
	}
	return nil
}
