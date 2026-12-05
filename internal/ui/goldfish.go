package ui

import (
	"math/rand/v2"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"ttr/internal/deck"
	"ttr/internal/goldfish"
	"ttr/internal/keymap"
	"ttr/internal/rules"
	"ttr/internal/rulings"
	"ttr/internal/theme"
)

// space g: goldfishing. The deck in front of you shuffled, seven cards
// drawn, and the first turns played out by hand, to see whether the deck
// does what you built it to (log/plans/2026-12-04-goldfishing.md).
//
// A game is one panel, the zones under headings: the hand, the battlefield,
// the command zone, the top of the library as far as you've looked, the
// graveyard and exile. The card under the cursor is in the card column as
// anywhere else. The keys are the goldfish scope's: enter plays, t taps, m
// moves to a zone, d draws, n starts the next turn, u undoes. + and - put
// +1/+1 counters on a card, w writes a note on it, v picks cards and a
// attaches them under the card at the cursor, i makes a token (fishtoken.go).
// What v picks, the other keys act on, the way a list's picks are.
//
// The game itself, with no screen, is internal/goldfish.

// fishSeed shuffles a new game. Tests set it, to know what is drawn.
var fishSeed = func() uint64 { return rand.Uint64() }

// resolveFish finds a kept game's cards. Tests set it, to stay off Scryfall.
var resolveFish = deck.Resolve

// fishView is a goldfish game in a panel.
type fishView struct {
	game *goldfish.Game
	// name is the deck's.
	name string
	// at is the cursor, among the cards on screen in the order drawn.
	at int
	// offset is how far the body has scrolled, in lines.
	offset int
	// rules is what the card column highlights oracle text with.
	rules rules.Data
	// picks is what v has picked out, by id.
	picks map[int]bool
	// noting is the cards w is writing a note on, while its prompt is up.
	noting []int
	// lastToken is the token i last made, which its prompt starts with,
	// so i enter makes another.
	lastToken string
	// counted is the game's cards outside the library as a list, which the
	// statistics count and narrow; countedAt is the game's Gen it was made
	// at. Built when the statistics first ask.
	counted   *cardList
	countedAt int
	// sort1 and sort2 sort each zone, as a list's two sorts do (. and ,),
	// and desc1 and desc2 turn them round. Arrival is the order the cards
	// came into the zone. The library is never sorted: its order is the game.
	sort1, sort2 cardSort
	desc1, desc2 bool
}

// fishArrival is what the header calls a game's arrival order.
const fishArrival = "as played"

// sorted is ids in the game's sort.
func (v *fishView) sorted(ids []int) []int {
	if v.sort1 == sortArrival {
		if !v.desc1 {
			return ids
		}
		out := make([]int, len(ids))
		for i, id := range ids {
			out[len(ids)-1-i] = id
		}
		return out
	}
	out := append([]int(nil), ids...)
	less := lessFor(sortSpec{first: v.sort1, then: v.sort2, desc1: v.desc1, desc2: v.desc2})
	g := v.game
	sort.SliceStable(out, func(i, j int) bool { return less(g.Card(out[i]).Card, g.Card(out[j]).Card) })
	return out
}

// fishNext is the next sort in the cycle, past the inclusion order: where
// else a card is on screen sorts nothing in a game.
func fishNext(s cardSort, delta int) cardSort {
	s = s.next(delta)
	if s == sortInclusion {
		s = s.next(delta)
	}
	return s
}

// resort changes the sorts with f, keeping the cursor on its card.
func (v *fishView) resort(f func()) {
	id, had := v.current()
	f()
	if had {
		for i, other := range v.order() {
			if other == id {
				v.at = i
			}
		}
	}
}

// orderNames is the sorts as the header shows them, the second first, as
// on a list: it colours the names on the left, the first fills the column.
func (v *fishView) orderNames() []string {
	var out []string
	if v.sort2 != sortArrival {
		out = append(out, v.sort2.String()+dirArrow(v.desc2))
	}
	name := v.sort1.String()
	if v.sort1 == sortArrival {
		name = fishArrival
	}
	return append(out, name+dirArrow(v.desc1))
}

// statList is the cards the statistics count: everything outside the
// library (Martin's call: what's in it is what you don't know), one row a
// name, as many copies as are out.
func (v *fishView) statList() *cardList {
	g := v.game
	if v.counted != nil && v.countedAt == g.Gen() {
		return v.counted
	}
	var cards []deck.Card
	at := map[string]int{}
	for _, z := range fishZones {
		if z == goldfish.Library {
			continue
		}
		for _, id := range g.Cards(z) {
			c := g.Card(id).Card
			key := strings.ToLower(c.Card.Name)
			if i, ok := at[key]; ok {
				cards[i].Qty++
				continue
			}
			at[key] = len(cards)
			c.Qty = 1
			cards = append(cards, c)
		}
	}
	if v.counted == nil {
		v.counted = newCardList(cards, sortMana, "game")
	} else {
		v.counted.all = cards
		v.counted.refresh()
	}
	v.countedAt = g.Gen()
	return v.counted
}

// matches is whether a card is in the statistics' narrowing, if any.
func (v *fishView) matches(id int) bool {
	if v.counted == nil || len(v.counted.statFilter) == 0 {
		return true
	}
	return v.counted.statFilter.Match(effective(v.game.Card(id).Card, ""))
}

// fishZones is the order the zones are drawn in: what you play from and
// onto first, then what is gone.
var fishZones = []goldfish.Zone{goldfish.Hand, goldfish.Battlefield, goldfish.Command,
	goldfish.Library, goldfish.Graveyard, goldfish.Exile}

// goldfish is space g: a game of the focused list, or of the editing deck
// when the focused panel isn't a list of cards.
func (m *Model) goldfish() {
	src := m.ws.editingList()
	if p := m.ws.current(); p != nil && p.cardsView() != nil {
		src = p.cardsView()
	}
	if src == nil || src.empty() {
		m.notice = "goldfish a deck: open one first, or choose one to edit"
		return
	}
	name := src.title()
	if src.deck != nil && src.deck.Name != "" {
		name = src.deck.Name
	}
	v := &fishView{game: goldfish.New(src.all, fishSeed()), name: name, rules: src.rules}
	if !v.rules.Loaded() {
		v.rules = m.rules
	}
	m.ws.open(KindGoldfish).show(v)
}

// shown is a zone's cards as they are drawn: the battlefield's lands after
// everything else, each card with what is attached to it under it, and of
// the library only the cards face up on top.
func (v *fishView) shown(z goldfish.Zone) []int {
	g := v.game
	ids := g.Cards(z)
	switch z {
	case goldfish.Library:
		// Not counted, so not narrowed: the cards you're looking at stay.
		return ids[:g.Known()]
	case goldfish.Battlefield:
		var rest, lands []int
		for _, id := range ids {
			switch {
			case g.Card(id).AttachedTo >= 0:
				// drawn under its host
			case isLand(g.Card(id)):
				lands = append(lands, id)
			default:
				rest = append(rest, id)
			}
		}
		var out []int
		for _, id := range append(v.sorted(rest), v.sorted(lands)...) {
			var under []int
			for _, a := range g.Attached(id) {
				if v.matches(a) {
					under = append(under, a)
				}
			}
			// A card stays while it, or something on it, is in the narrowing.
			if v.matches(id) || len(under) > 0 {
				out = append(out, id)
				out = append(out, under...)
			}
		}
		return out
	}
	var out []int
	for _, id := range v.sorted(ids) {
		if v.matches(id) {
			out = append(out, id)
		}
	}
	return out
}

func isLand(c goldfish.Card) bool {
	front, _, _ := strings.Cut(c.Card.Card.TypeLine, " // ")
	return strings.Contains(front, "Land")
}

// always is whether a zone shows its heading when empty. The hand, the
// battlefield and the library are always there; the rest appear once
// something is in them.
func always(z goldfish.Zone) bool {
	return z == goldfish.Hand || z == goldfish.Battlefield || z == goldfish.Library
}

// order is every card on screen, top to bottom: what the cursor walks.
func (v *fishView) order() []int {
	var out []int
	for _, z := range fishZones {
		out = append(out, v.shown(z)...)
	}
	return out
}

// current is the card under the cursor.
func (v *fishView) current() (int, bool) {
	ids := v.order()
	if v.at < 0 || v.at >= len(ids) {
		return 0, false
	}
	return ids[v.at], true
}

// selection is what the keys act on: the picks, in the order they're on
// screen, or else the card under the cursor.
func (v *fishView) selection() []int {
	var out []int
	if len(v.picks) > 0 {
		for _, id := range v.order() {
			if v.picks[id] {
				out = append(out, id)
			}
		}
	}
	if len(out) == 0 {
		if id, ok := v.current(); ok {
			out = []int{id}
		}
	}
	return out
}

// selectionIn is whether any of the selection is in a zone where ok says.
func (v *fishView) selectionIn(ok func(goldfish.Zone) bool) bool {
	for _, id := range v.selection() {
		if z, _ := v.game.ZoneOf(id); ok(z) {
			return true
		}
	}
	return false
}

// currentZone is where the card under the cursor is.
func (v *fishView) currentZone() (goldfish.Zone, bool) {
	id, ok := v.current()
	if !ok {
		return 0, false
	}
	z, _ := v.game.ZoneOf(id)
	return z, true
}

func (v *fishView) clamp() {
	n := len(v.order())
	v.at = maxInt(minInt(v.at, n-1), 0)
}

// heading is a zone's title and what is worth knowing about it at a glance.
func (v *fishView) heading(z goldfish.Zone) []string {
	g := v.game
	name := strings.ToUpper(z.String()[:1]) + z.String()[1:]
	parts := []string{name + " " + itoa(g.Count(z))}
	switch z {
	case goldfish.Battlefield:
		lands, tapped := 0, 0
		for _, id := range g.Cards(z) {
			if isLand(g.Card(id)) {
				lands++
			}
			if g.Card(id).Tapped {
				tapped++
			}
		}
		if lands > 0 {
			parts = append(parts, itoa(lands)+" lands")
		}
		if tapped > 0 {
			parts = append(parts, itoa(tapped)+" tapped")
		}
		if n := g.TokenCount(); n == 1 {
			parts = append(parts, "1 token")
		} else if n > 1 {
			parts = append(parts, itoa(n)+" tokens")
		}
	case goldfish.Library:
		if k := g.Known(); k > 0 {
			parts = append(parts, "top "+itoa(k)+" face up")
		}
	}
	return parts
}

// ── As a view ───────────────────────────────────────────────────

func (v *fishView) title() string { return "goldfish: " + v.name }

func (v *fishView) subtitle() string {
	var parts []string
	for _, row := range v.headerRows() {
		parts = append(parts, row...)
	}
	return strings.Join(parts, " · ")
}

// headerRows is the header under the game's name, a row per kind of fact
// as a list's is: the game, its sorts, what narrows it.
func (v *fishView) headerRows() [][]string {
	g := v.game
	game := []string{"turn " + itoa(g.Turn)}
	if g.Mulligans > 0 {
		game = append(game, "mulligans "+itoa(g.Mulligans))
	}
	var narrow []string
	if n := len(v.picks); n > 0 {
		narrow = append(narrow, itoa(n)+" picked")
	}
	if v.counted != nil && len(v.counted.statFilter) > 0 {
		narrow = append(narrow, "["+v.counted.statFilter.String()+"]")
	}
	return [][]string{game, v.orderNames(), narrow}
}

func (v *fishView) lines(width, height int, focused bool, m *Model) []string {
	// The other view of the game, or a narrowing, may have taken rows away.
	v.clamp()
	head := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(theme.TextMuted)
	var out []string
	cursorLine, n := 0, 0
	for _, z := range fishZones {
		ids := v.shown(z)
		if len(ids) == 0 && !always(z) && v.game.Count(z) == 0 {
			continue
		}
		parts := v.heading(z)
		for i, line := range packStyled(parts, " · ", width) {
			if i == 0 {
				// The zone's name stands out; its counts don't.
				name, rest, _ := strings.Cut(line, " ")
				line = head.Render(name) + " " + muted.Render(rest)
			} else {
				line = muted.Render(line)
			}
			out = append(out, line)
		}
		for _, id := range ids {
			c := v.game.Card(id)
			st := rowState{cursor: focused && n == v.at, selected: v.picks[id], then: v.sort2}
			if c.Tapped {
				st.glyph, st.glyphCol = "T", theme.Highlight
			}
			if n == v.at {
				cursorLine = len(out)
			}
			// What is attached to a card hangs under it, indented.
			indent := ""
			if c.AttachedTo >= 0 {
				indent = "  "
			}
			out = append(out, indent+renderRowCol(c.Card, v.sort1, st, width-len(indent), 0))
			// Counters and a note go on a line of their own under the card,
			// wrapped, so a narrow panel still shows all of them.
			if marks := fishMarks(c); marks != "" {
				pad := indent + strings.Repeat(" ", gutter)
				for _, line := range mutedLines(marks, maxInt(width-len(pad), 1)) {
					out = append(out, pad+line)
				}
			}
			n++
		}
	}
	v.offset = scrollTo(cursorLine, v.offset, height, len(out))
	// The heading over the top card stays in sight while the cursor is on it.
	if v.offset > 0 && cursorLine-v.offset < 1 {
		v.offset = maxInt(cursorLine-1, 0)
	}
	end := minInt(v.offset+height, len(out))
	return fillTo(out[minInt(v.offset, end):end], width, height)
}

// fishMarks is what a card has on it, as a line: its counters (and what they
// make it, for a creature with a number for power and toughness), then its
// note.
func fishMarks(c goldfish.Card) string {
	var parts []string
	if n := c.Counters; n != 0 {
		sign, abs := "+", n
		if n < 0 {
			sign, abs = "-", -n
		}
		s := sign + itoa(abs) + "/" + sign + itoa(abs)
		pw, okP := statValue(c.Card.Card.Power)
		tg, okT := statValue(c.Card.Card.Toughness)
		if okP && okT && pw >= 0 && tg >= 0 {
			s += " → " + itoa(pw+n) + "/" + itoa(tg+n)
		}
		parts = append(parts, s)
	}
	if c.Note != "" {
		parts = append(parts, c.Note)
	}
	return strings.Join(parts, " · ")
}

func (v *fishView) key(k string, m *Model, p *panel) (bool, tea.Cmd) {
	n := len(v.order())
	if k == toTop {
		v.at = 0
		return true, nil
	}
	switch keymap.Lookup(keymap.List, k) {
	case keymap.ListDown:
		v.at = minInt(v.at+1, n-1)
		return true, nil
	case keymap.ListUp:
		v.at = maxInt(v.at-1, 0)
		return true, nil
	case keymap.ListBottom:
		v.at = maxInt(n-1, 0)
		return true, nil
	}

	switch keymap.Lookup(keymap.Cards, k) {
	case keymap.CardsSort1Next, keymap.CardsSort1Prev:
		delta := 1
		if keymap.Lookup(keymap.Cards, k) == keymap.CardsSort1Prev {
			delta = -1
		}
		v.resort(func() { v.sort1 = fishNext(v.sort1, delta); v.desc1 = v.sort1.descending() })
		return true, nil
	case keymap.CardsSort2Next, keymap.CardsSort2Prev:
		delta := 1
		if keymap.Lookup(keymap.Cards, k) == keymap.CardsSort2Prev {
			delta = -1
		}
		v.resort(func() { v.sort2 = fishNext(v.sort2, delta); v.desc2 = v.sort2.descending() })
		return true, nil
	case keymap.CardsSort1Dir:
		v.resort(func() { v.desc1 = !v.desc1 })
		return true, nil
	case keymap.CardsSort2Dir:
		v.resort(func() { v.desc2 = !v.desc2 })
		return true, nil
	}

	g := v.game
	id, onCard := v.current()
	sel := v.selection()
	action := keymap.Lookup(keymap.Goldfish, k)
	switch action {
	case keymap.GoldfishPick:
		if onCard {
			if v.picks == nil {
				v.picks = map[int]bool{}
			}
			if v.picks[id] {
				delete(v.picks, id)
			} else {
				v.picks[id] = true
			}
			v.at = minInt(v.at+1, n-1)
		}
		return true, nil
	case keymap.GoldfishPlay:
		var gone []string
		g.Together(func() {
			for _, id := range sel {
				if z, _ := g.ZoneOf(id); z == goldfish.Battlefield {
					continue
				}
				to := goldfish.PlayZone(g.Card(id).Card)
				g.Move(id, to, false)
				if to != goldfish.Battlefield {
					gone = append(gone, g.Card(id).Card.Card.Name)
				}
			}
		})
		if len(gone) > 0 {
			m.notice = strings.Join(gone, ", ") + " → graveyard"
		}
	case keymap.GoldfishDraw:
		if d := g.Draw(1); len(d) == 1 {
			m.notice = "drew " + g.Card(d[0]).Card.Card.Name
		} else {
			m.notice = "the library is empty"
		}
	case keymap.GoldfishNextTurn:
		drawn := g.NextTurn()
		m.notice = "turn " + itoa(g.Turn) + " · untapped · "
		if drawn >= 0 {
			m.notice += "drew " + g.Card(drawn).Card.Card.Name
		} else {
			m.notice += "the library is empty"
		}
	case keymap.GoldfishMulligan:
		g.Mulligan()
		m.notice = "mulligan " + itoa(g.Mulligans) + ": put " + itoa(g.Mulligans) + " on the bottom with " +
			keymap.Hint(keymap.Goldfish, keymap.GoldfishMove) + " " + keymap.Hint(keymap.FishMove, keymap.FishMoveBottom)
	case keymap.GoldfishMove:
		if onCard {
			m.fishMove = true
		}
		return true, nil // the picks stay for the zone
	case keymap.GoldfishLook:
		if !g.Look() {
			m.notice = "every card left in the library is face up"
		}
	case keymap.GoldfishTap:
		g.Together(func() {
			for _, id := range sel {
				g.Tap(id)
			}
		})
	case keymap.GoldfishCountUp, keymap.GoldfishCountDown:
		delta := 1
		if action == keymap.GoldfishCountDown {
			delta = -1
		}
		g.Together(func() {
			for _, id := range sel {
				g.AddCounters(id, delta)
			}
		})
		return true, nil // the picks stay, for another counter
	case keymap.GoldfishNote:
		var on []int
		for _, id := range sel {
			if z, _ := g.ZoneOf(id); goldfish.Noting(z) {
				on = append(on, id)
			}
		}
		if len(on) == 0 {
			m.notice = "notes go on cards on the battlefield, in exile and in the command zone"
			return true, nil
		}
		v.noting = on
		p.ask(askFishNote, "note", g.Card(on[0]).Note)
		p.askInput.Placeholder = "L4, x2, stun; empty rubs it out"
		return true, nil
	case keymap.GoldfishAttach:
		if !onCard {
			return true, nil
		}
		switch {
		case len(v.picks) == 0 && g.Card(id).AttachedTo >= 0:
			g.Detach(id)
			m.notice = g.Card(id).Card.Card.Name + " is attached to nothing"
		case len(v.picks) == 0:
			m.notice = "pick what to attach with " + keymap.Hint(keymap.Goldfish, keymap.GoldfishPick) + ", then " +
				keymap.Hint(keymap.Goldfish, keymap.GoldfishAttach) + " on the card to attach it to"
			return true, nil
		default:
			host := g.Card(g.Host(id)).Card.Card.Name
			if n := g.Attach(sel, id); n > 0 {
				m.notice = itoa(n) + " attached to " + host
			} else {
				m.notice = "attach cards on the battlefield to a card there"
			}
		}
		// The rows moved about; the cursor stays on its card.
		for i, other := range v.order() {
			if other == id {
				v.at = i
			}
		}
	case keymap.GoldfishToken:
		cmd := m.askToken(v, p)
		return true, cmd
	case keymap.GoldfishUntapAll:
		if !g.UntapAll() {
			m.notice = "nothing is tapped"
		}
	case keymap.GoldfishUndo:
		if !g.Undo() {
			m.notice = "nothing to undo"
		}
	case keymap.GoldfishRestart:
		g.Restart()
		m.notice = "shuffled up · a new seven · " + keymap.Hint(keymap.Goldfish, keymap.GoldfishUndo) + " takes it back"
	default:
		return false, nil
	}
	// What was picked has been acted on (or the game has moved on under
	// it), so the picks go.
	v.picks = nil
	v.clamp()
	return true, nil
}

func (v *fishView) info(width int) []string {
	id, ok := v.current()
	if !ok {
		return nil
	}
	c := v.game.Card(id).Card
	rs, _ := rulings.Current().Of(c.Card.OracleID)
	return cardInfo(c, width, v.rules, rs, nil, nil)
}

// keys is what works on the card under the cursor (or the picks) and on the
// game, offered only where it would do something.
func (v *fishView) keys() []hintGroup {
	g := v.game
	gk := func(what string, a keymap.Action) [2]string { return hint(what, keymap.Goldfish, a) }
	var card [][2]string
	id, onCard := v.current()
	if onCard {
		if v.selectionIn(func(z goldfish.Zone) bool { return z != goldfish.Battlefield }) {
			what := "play"
			if sel := v.selection(); len(sel) == 1 && goldfish.PlayZone(g.Card(sel[0]).Card) != goldfish.Battlefield {
				what = "cast (→ graveyard)"
			}
			card = append(card, gk(what, keymap.GoldfishPlay))
		}
		if v.selectionIn(func(z goldfish.Zone) bool { return z == goldfish.Battlefield }) {
			what := "tap"
			if sel := v.selection(); len(sel) == 1 && g.Card(sel[0]).Tapped {
				what = "untap"
			}
			card = append(card, gk(what, keymap.GoldfishTap))
		}
		card = append(card, gk("move to…", keymap.GoldfishMove))
		if v.selectionIn(goldfish.Counting) {
			card = append(card, hint("+1/+1 counter", keymap.Goldfish, keymap.GoldfishCountUp, keymap.GoldfishCountDown))
		}
		if v.selectionIn(goldfish.Noting) {
			card = append(card, gk("note", keymap.GoldfishNote))
		}
		what := "pick"
		if v.picks[id] {
			what = "unpick"
		}
		card = append(card, gk(what, keymap.GoldfishPick))
		z, _ := g.ZoneOf(id)
		switch {
		case len(v.picks) > 0 && z == goldfish.Battlefield:
			card = append(card, gk("attach the picks here", keymap.GoldfishAttach))
		case len(v.picks) == 0 && g.Card(id).AttachedTo >= 0:
			card = append(card, gk("detach", keymap.GoldfishAttach))
		}
	}
	var game [][2]string
	if g.Count(goldfish.Library) > 0 {
		game = append(game, gk("draw", keymap.GoldfishDraw))
	}
	game = append(game, gk("next turn: untap, draw", keymap.GoldfishNextTurn))
	if g.Known() < g.Count(goldfish.Library) {
		game = append(game, gk("look at the next card", keymap.GoldfishLook))
	}
	if g.TappedCount() > 0 {
		game = append(game, gk("untap all", keymap.GoldfishUntapAll))
	}
	game = append(game, gk("make a token", keymap.GoldfishToken))
	game = append(game, gk("mulligan", keymap.GoldfishMulligan))
	if g.CanUndo() {
		game = append(game, gk("undo", keymap.GoldfishUndo))
	}
	game = append(game, gk("start over", keymap.GoldfishRestart))
	// The information panel's keys are infoKeys', as for a list of cards.
	return []hintGroup{
		{"navigation", [][2]string{
			hint("sort 1 & 2", keymap.Cards, keymap.CardsSort1Next, keymap.CardsSort1Prev,
				keymap.CardsSort2Next, keymap.CardsSort2Prev),
			hint("flip sort 1/2", keymap.Cards, keymap.CardsSort1Dir, keymap.CardsSort2Dir),
		}},
		{"card", card},
		{"game", game},
	}
}

// clear drops the picks, for esc.
func (v *fishView) clear() bool {
	if len(v.picks) == 0 {
		return false
	}
	v.picks = nil
	return true
}

// ── m: moving a card to a zone ──────────────────────────────────

// fishMoves is m's menu, in the order it's shown.
var fishMoves = []struct {
	action keymap.Action
	zone   goldfish.Zone
	bottom bool
	what   string
}{
	{keymap.FishMoveHand, goldfish.Hand, false, "hand"},
	{keymap.FishMoveBattlefield, goldfish.Battlefield, false, "battlefield"},
	{keymap.FishMoveGraveyard, goldfish.Graveyard, false, "graveyard"},
	{keymap.FishMoveExile, goldfish.Exile, false, "exile"},
	{keymap.FishMoveCommand, goldfish.Command, false, "command zone"},
	{keymap.FishMoveTop, goldfish.Library, false, "library top"},
	{keymap.FishMoveBottom, goldfish.Library, true, "library bottom"},
}

// focusedFish is the game in the focused panel, if that is what it holds.
func (m Model) focusedFish() *fishView {
	p := m.ws.current()
	if p == nil {
		return nil
	}
	v, _ := p.top().(*fishView)
	return v
}

// fishMoveHints is m's menu as hints: every zone but the one the card is
// in, and esc, which leaves it.
func (m Model) fishMoveHints() [][2]string {
	v := m.focusedFish()
	if v == nil {
		return nil
	}
	// A zone every card being moved is already in isn't offered.
	from := map[goldfish.Zone]bool{}
	for _, id := range v.selection() {
		z, _ := v.game.ZoneOf(id)
		from[z] = true
	}
	var out [][2]string
	for _, mv := range fishMoves {
		if len(from) == 1 && from[mv.zone] && mv.zone != goldfish.Library {
			continue
		}
		out = append(out, hint(mv.what, keymap.FishMove, mv.action))
	}
	return append(out, [2]string{"esc", "cancel"})
}

// fishMoveBarLines is the menu along the top, led by m.
func (m Model) fishMoveBarLines() []string {
	key := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	what := lipgloss.NewStyle().Foreground(theme.Text)
	var parts []string
	for _, h := range dropUnbound([]hintGroup{{"", m.fishMoveHints()}}) {
		for _, k := range h.keys {
			parts = append(parts, key.Render(k[0])+" "+what.Render(k[1]))
		}
	}
	if lead := keymap.Hint(keymap.Goldfish, keymap.GoldfishMove); lead != "" && len(parts) > 0 {
		parts[0] = key.Render(lead+":") + " " + parts[0]
	}
	return packStyled(parts, leaderSep(), maxInt(m.width-2, 1))
}

// handleFishMove runs the key after m. A key that names no zone cancels.
func (m *Model) handleFishMove(key string) {
	v := m.focusedFish()
	if v == nil {
		return
	}
	sel := v.selection()
	action := keymap.Lookup(keymap.FishMove, key)
	for _, mv := range fishMoves {
		if mv.action != action {
			continue
		}
		var moved []string
		v.game.Together(func() {
			for _, id := range sel {
				if v.game.Move(id, mv.zone, mv.bottom) {
					moved = append(moved, v.game.Card(id).Card.Card.Name)
				}
			}
		})
		if len(moved) > 0 {
			m.notice = strings.Join(moved, ", ") + " → " + mv.what
		}
		v.picks = nil
		v.clamp()
		return
	}
}

// ── Kept between sessions ───────────────────────────────────────

// fishLoadedMsg is a kept game, its cards found again, and the panels that
// show it: more than one when space n made a second view.
type fishLoadedMsg struct {
	targets []fishTarget
	name    string
	game    *goldfish.Game
}

// fishTarget is a panel waiting for a kept game, and its statistics
// narrowing.
type fishTarget struct {
	panel        int
	stats        []savedClause
	sort1, sort2 string
	desc1, desc2 bool
}

// loadFish finds a kept game's cards, off the main loop: the way a deck's
// are, from the cards on disk and then Scryfall.
func loadFish(targets []fishTarget, name string, s goldfish.Saved) tea.Cmd {
	return func() tea.Msg {
		cards, _ := resolveFish(s.Entries())
		var token func(goldfish.SavedCard) (deck.Card, bool)
		if s.HasTokens() {
			token = fishTokens(s)
		}
		byPrinting := map[string]deck.Card{}
		byName := map[string]deck.Card{}
		for _, c := range cards {
			byPrinting[printingKey(c.Card.Name, c.Card.Set, c.Card.CollectorNumber)] = c
			byName[strings.ToLower(c.Card.Name)] = c
		}
		find := func(sc goldfish.SavedCard) (deck.Card, bool) {
			if sc.Token {
				return token(sc)
			}
			c, ok := byPrinting[printingKey(sc.Name, sc.Set, sc.Number)]
			if !ok {
				c, ok = byName[strings.ToLower(sc.Name)]
			}
			c.Commander, c.Tags = sc.Commander, sc.Tags
			return c, ok
		}
		return fishLoadedMsg{targets: targets, name: name, game: goldfish.Load(s, find, fishSeed())}
	}
}

func printingKey(name, set, number string) string {
	return strings.ToLower(name) + "\x00" + strings.ToLower(set) + "\x00" + number
}

func (m Model) handleFishLoaded(msg fishLoadedMsg) (tea.Model, tea.Cmd) {
	for _, t := range msg.targets {
		p := m.ws.byID(t.panel)
		if p == nil {
			continue
		}
		v := &fishView{game: msg.game, name: msg.name, rules: m.rules}
		if s, ok := parseCardSort(t.sort1); ok {
			v.sort1, v.desc1 = s, t.desc1
		}
		if s, ok := parseCardSort(t.sort2); ok {
			v.sort2, v.desc2 = s, t.desc2
		}
		if e := restoreClauses(t.stats); len(e) > 0 {
			v.statList().statFilter = e
			v.counted.refresh()
		}
		p.show(v)
	}
	return m, nil
}

// copy is a second view of the same game, for space n: its own cursor and
// narrowing, nothing picked.
func (v *fishView) copy() *fishView {
	c := *v
	c.picks, c.noting = nil, nil
	if v.counted != nil {
		c.counted = v.counted.copy()
	}
	return &c
}
