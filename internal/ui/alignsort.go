package ui

import (
	"fmt"

	"ttr/internal/deck"
)

// space . sorts every other list the way the focused one is sorted, and
// takes each of them to the same place in that order: sorted by mana value
// then type, on a one-drop creature, every list shows its first one-drop
// creature at the top (or what would follow one, if it has none).
//
// It is . in the panel space: . sorts the list in front of you, space .
// the panels.

// sortState is a list's two orders and which way each runs.
type sortState struct {
	first, then  cardSort
	desc1, desc2 bool
}

func (s sortState) String() string {
	text := s.first.String() + dirArrow(s.desc1)
	if s.then != sortArrival && s.then != s.first {
		text += ", then " + s.then.String() + dirArrow(s.desc2)
	}
	return text
}

// alignSorts is space ..
func (m *Model) alignSorts() {
	p := m.ws.current()
	if p == nil {
		return
	}
	var (
		from    sortState
		on      deck.Card
		had     bool
		members map[string]membership
	)
	switch v := p.top().(type) {
	case *cardList:
		from = sortState{v.order, v.order2, v.desc1, v.desc2}
		on, had = v.current()
		members = v.members
	case *fishView:
		from = sortState{v.sort1, v.sort2, v.desc1, v.desc2}
		if id, ok := v.current(); ok {
			on, had = v.game.Card(id).Card, true
		}
	default:
		m.notice = "only a list has a sort to share — this panel has none"
		return
	}

	n := 0
	for _, other := range m.ws.panels {
		if other == p {
			continue
		}
		switch v := other.top().(type) {
		case *cardList:
			v.alignTo(from, on, had, members)
			n++
		case *fishView:
			v.alignTo(from)
			n++
		}
	}
	switch n {
	case 0:
		m.notice = "no other list to sort"
	case 1:
		m.notice = "1 other list sorts by " + from.String()
	default:
		m.notice = fmt.Sprintf("%d other lists sort by %s", n, from)
	}
}

// alignTo sorts the list as from says and puts the first row that doesn't
// sort before on at the top, with the cursor on it. members is where else
// on is, from its own list, for the inclusion order.
func (l *cardList) alignTo(from sortState, on deck.Card, had bool, members map[string]membership) {
	l.order, l.order2, l.desc1, l.desc2 = from.first, from.then, from.desc1, from.desc2
	l.refresh()
	if !had || len(l.rows) == 0 {
		return
	}
	if from.first == sortArrival {
		// Arrival has no key to stand at; the same card is the nearest
		// thing to the same place.
		l.selectByName(on.Card.Name)
		return
	}
	at := l.firstNotBefore(from, on, members)
	l.cursor.at, l.cursor.offset = at, at
}

// firstNotBefore is the first row whose keys, the first order's then the
// second's, are not before on's: the top of on's group, or the row that
// would follow it. Past the end, the last row.
func (l *cardList) firstNotBefore(from sortState, on deck.Card, members map[string]membership) int {
	key1 := keyOf(from.first, members, on)
	second := from.then != sortArrival && from.then != from.first
	var key2 sortKeyVal
	if second {
		key2 = keyOf(from.then, members, on)
	}
	for i, r := range l.rows {
		c := cmpKeys(from.first, from.desc1, keyOf(from.first, l.members, r), key1)
		if c == 0 && second {
			c = cmpKeys(from.then, from.desc2, keyOf(from.then, l.members, r), key2)
		}
		if c >= 0 {
			return i
		}
	}
	return len(l.rows) - 1
}

// alignTo sorts the game's zones as from says, keeping the cursor on its
// card. Where else a card is sorts nothing in a game, so the inclusion
// order is passed over: as the first order it leaves the game's sorts as
// they are, as the second it leaves the game none.
func (v *fishView) alignTo(from sortState) {
	if from.first == sortInclusion {
		return
	}
	v.resort(func() {
		v.sort1, v.desc1 = from.first, from.desc1
		v.sort2, v.desc2 = from.then, from.desc2
		if v.sort2 == sortInclusion {
			v.sort2, v.desc2 = sortArrival, false
		}
	})
}
