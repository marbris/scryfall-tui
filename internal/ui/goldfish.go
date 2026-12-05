package ui

import (
	"math/rand/v2"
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
// moves to a zone, d draws, n starts the next turn, u undoes.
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
// everything else, and of the library only the cards face up on top.
func (v *fishView) shown(z goldfish.Zone) []int {
	ids := v.game.Cards(z)
	switch z {
	case goldfish.Library:
		return ids[:v.game.Known()]
	case goldfish.Battlefield:
		var rest, lands []int
		for _, id := range ids {
			if isLand(v.game.Card(id)) {
				lands = append(lands, id)
			} else {
				rest = append(rest, id)
			}
		}
		return append(rest, lands...)
	}
	return ids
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
	g := v.game
	out := "turn " + itoa(g.Turn)
	if g.Mulligans > 0 {
		out += " · mulligans " + itoa(g.Mulligans)
	}
	return out
}

func (v *fishView) lines(width, height int, focused bool, m *Model) []string {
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
			st := rowState{cursor: focused && n == v.at}
			if c.Tapped {
				st.glyph, st.glyphCol = "T", theme.Highlight
			}
			if n == v.at {
				cursorLine = len(out)
			}
			out = append(out, renderRowCol(c.Card, sortMana, st, width, 0))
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

	g := v.game
	id, onCard := v.current()
	// The statistics count a list of cards, and a game isn't one (yet): s
	// here would open an empty column.
	if keymap.Lookup(keymap.Global, k) == keymap.GlobalStats {
		return true, nil
	}
	switch keymap.Lookup(keymap.Goldfish, k) {
	case keymap.GoldfishPlay:
		if z, ok := v.currentZone(); ok && z != goldfish.Battlefield {
			to := goldfish.PlayZone(g.Card(id).Card)
			g.Move(id, to, false)
			if to != goldfish.Battlefield {
				m.notice = g.Card(id).Card.Card.Name + " → " + to.String()
			}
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
	case keymap.GoldfishLook:
		if !g.Look() {
			m.notice = "every card left in the library is face up"
		}
	case keymap.GoldfishTap:
		if onCard {
			g.Tap(id)
		}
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

// keys is what works on the card under the cursor and on the game, offered
// only where it would do something.
func (v *fishView) keys() []hintGroup {
	g := v.game
	gk := func(what string, a keymap.Action) [2]string { return hint(what, keymap.Goldfish, a) }
	var card [][2]string
	if z, ok := v.currentZone(); ok {
		if z != goldfish.Battlefield {
			id, _ := v.current()
			what := "play"
			if goldfish.PlayZone(g.Card(id).Card) != goldfish.Battlefield {
				what = "cast (→ graveyard)"
			}
			card = append(card, gk(what, keymap.GoldfishPlay))
		} else {
			id, _ := v.current()
			what := "tap"
			if g.Card(id).Tapped {
				what = "untap"
			}
			card = append(card, gk(what, keymap.GoldfishTap))
		}
		card = append(card, gk("move to…", keymap.GoldfishMove))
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
	game = append(game, gk("mulligan", keymap.GoldfishMulligan))
	if g.CanUndo() {
		game = append(game, gk("undo", keymap.GoldfishUndo))
	}
	game = append(game, gk("start over", keymap.GoldfishRestart))
	return []hintGroup{
		{"navigation", nil},
		{"card", card},
		{"game", game},
		{"info panel", [][2]string{hint("half page", keymap.Global, keymap.GlobalInfoUp, keymap.GlobalInfoDown)}},
	}
}

func (v *fishView) clear() bool { return false }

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
	from, _ := v.currentZone()
	var out [][2]string
	for _, mv := range fishMoves {
		if mv.zone == from && mv.zone != goldfish.Library {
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
	id, ok := v.current()
	if !ok {
		return
	}
	action := keymap.Lookup(keymap.FishMove, key)
	for _, mv := range fishMoves {
		if mv.action != action {
			continue
		}
		if v.game.Move(id, mv.zone, mv.bottom) {
			m.notice = v.game.Card(id).Card.Card.Name + " → " + mv.what
		}
		v.clamp()
		return
	}
}

// ── Kept between sessions ───────────────────────────────────────

// fishLoadedMsg is a kept game, its cards found again.
type fishLoadedMsg struct {
	panel int
	name  string
	game  *goldfish.Game
}

// loadFish finds a kept game's cards, off the main loop: the way a deck's
// are, from the cards on disk and then Scryfall.
func loadFish(panelID int, name string, s goldfish.Saved) tea.Cmd {
	return func() tea.Msg {
		cards, _ := resolveFish(s.Entries())
		byPrinting := map[string]deck.Card{}
		byName := map[string]deck.Card{}
		for _, c := range cards {
			byPrinting[printingKey(c.Card.Name, c.Card.Set, c.Card.CollectorNumber)] = c
			byName[strings.ToLower(c.Card.Name)] = c
		}
		find := func(sc goldfish.SavedCard) (deck.Card, bool) {
			c, ok := byPrinting[printingKey(sc.Name, sc.Set, sc.Number)]
			if !ok {
				c, ok = byName[strings.ToLower(sc.Name)]
			}
			c.Commander, c.Tags = sc.Commander, sc.Tags
			return c, ok
		}
		return fishLoadedMsg{panel: panelID, name: name, game: goldfish.Load(s, find, fishSeed())}
	}
}

func printingKey(name, set, number string) string {
	return strings.ToLower(name) + "\x00" + strings.ToLower(set) + "\x00" + number
}

func (m Model) handleFishLoaded(msg fishLoadedMsg) (tea.Model, tea.Cmd) {
	p := m.ws.byID(msg.panel)
	if p == nil {
		return m, nil
	}
	p.show(&fishView{game: msg.game, name: msg.name, rules: m.rules})
	return m, nil
}
