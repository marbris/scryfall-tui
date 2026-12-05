package ui

import (
	"slices"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ttr/internal/deck"
	"ttr/internal/keymap"
	"ttr/internal/query"
	"ttr/internal/state"
	"ttr/internal/stats"
	"ttr/internal/theme"
)

// Computed tags: a list's filter kept under a name.
//
// T f on a list with a filter asks for a name and keeps the filter —
// the / text and the statistics categories both — as a tag: "real ramp"
// for /otag:ramp -o:treasure · [Mana Value 0 ∨ 1 ∨ 2]. It sits among the
// tags in a colour of its own (theme.ComputedTag), in every list, and a card has it while the filter
// would keep the card there. Nothing is written into the decks: it is worked
// out from the card each time, so it follows edits, borrowed tags and new
// Tagger data as they come.
//
// ctrl+t in the statistics shows a Scryfall Tagger row's tag with the tags,
// and takes one out from its row there. A Tagger tag shown with the tags is one
// of them, named for the tag, whose filter is otag:X. It keeps the otag
// row's path, so a filter on it and F's picks read as they did before
// computed tags.

// ctag: in / is the same test as a computed tag's row. It looks the tag up
// as it matches, as the row does.
func init() {
	query.Computed = func(name string, c deck.Card) bool {
		t := globalTags.ctag(name)
		return t != nil && t.match(c)
	}
}

// computedTag is a filter kept under a name.
type computedTag struct {
	Name string `json:"name"`
	// Query is the / filter, in Tutor's query language.
	Query string `json:"query,omitempty"`
	// Stats is the statistics categories, as a session keeps them.
	Stats []savedClause `json:"stats,omitempty"`

	// Read once, when loaded or kept, not each time a card is matched.
	q    query.Query
	expr stats.Expr
	// loops is a filter that reaches its own name through other computed
	// tags, which a hand-edited file could hold. It matches nothing.
	loops bool
}

// compile reads the filter.
func (t *computedTag) compile() {
	t.q = query.Parse(t.Query)
	t.expr = restoreClauses(t.Stats)
}

// match reports whether a card, as the list sees it (effective), has the
// tag.
func (t *computedTag) match(c deck.Card) bool {
	return !t.loops && t.q.Match(c) && t.expr.Match(c)
}

// otag is the Scryfall Tagger tag the computed tag just is, if it is one:
// named X, filtering otag:X and nothing else.
func (t *computedTag) otag() (string, bool) {
	if len(t.Stats) == 0 && t.Query == otagQuery(t.Name) {
		return t.Name, true
	}
	return "", false
}

// otagQuery is the filter for a Tagger tag.
func otagQuery(label string) string {
	if strings.ContainsAny(label, " \"") {
		return `otag:"` + strings.ReplaceAll(label, `"`, "") + `"`
	}
	return "otag:" + label
}

// definition is the filter as the list's header writes it.
func (t *computedTag) definition() string {
	return filterText(t.Query, t.expr)
}

// filterText is a list's two filters as its header writes them.
func filterText(q string, e stats.Expr) string {
	var parts []string
	if q != "" {
		parts = append(parts, "/"+q)
	}
	if len(e) > 0 {
		parts = append(parts, "["+e.String()+"]")
	}
	return strings.Join(parts, " · ")
}

// refs is the computed tags the filter uses, by name: its ctag: words and
// its statistics rows.
func (t *computedTag) refs() []string {
	out := slices.Clone(query.Parse(t.Query).Ctags())
	for _, sc := range t.Stats {
		if name, ok := stats.CtagPathName(sc.Path); ok && sc.Group == "Tags" {
			out = append(out, name)
		}
	}
	return out
}

// reaches reports whether following the computed tags named in from, and
// the ones their filters name, comes to target.
func (x *tagIndex) reaches(from []string, target string) bool {
	seen := map[string]bool{}
	for len(from) > 0 {
		name := from[0]
		from = from[1:]
		if strings.EqualFold(name, target) {
			return true
		}
		if seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		if t := x.ctag(name); t != nil {
			from = append(from, t.refs()...)
		}
	}
	return false
}

// ctag is the computed tag by name, or nil. Case doesn't count: ctag: in /
// reads names lowercased.
func (x *tagIndex) ctag(name string) *computedTag {
	for _, t := range x.ctags {
		if strings.EqualFold(t.Name, name) {
			return t
		}
	}
	return nil
}

// hasOtag reports whether a Tagger tag is shown with the tags.
func (x *tagIndex) hasOtag(label string) bool {
	if t := x.ctag(label); t != nil {
		_, ok := t.otag()
		return ok
	}
	return false
}

// keep puts a computed tag among the tags, in place of one of the same
// name, and says whether it replaced one.
func (x *tagIndex) keep(t *computedTag) bool {
	t.compile()
	x.gen++
	for i, o := range x.ctags {
		if strings.EqualFold(o.Name, t.Name) {
			x.ctags[i] = t
			return true
		}
	}
	x.ctags = append(x.ctags, t)
	return false
}

// drop takes a computed tag out, and says whether it was there.
func (x *tagIndex) drop(name string) bool {
	for i, t := range x.ctags {
		if strings.EqualFold(t.Name, name) {
			x.ctags = slices.Delete(slices.Clone(x.ctags), i, i+1)
			x.gen++
			return true
		}
	}
	return false
}

// markLoops finds the filters that reach their own name.
func (x *tagIndex) markLoops() {
	for _, t := range x.ctags {
		t.loops = x.reaches(t.refs(), t.Name)
	}
}

// rowOf is the row in the Tags group for a computed tag: the otag's row
// for a Tagger tag, otherwise its own.
func (x *tagIndex) rowOf(name string) stats.Row {
	if t := x.ctag(name); t != nil {
		if label, ok := t.otag(); ok {
			return stats.OtagRow(label)
		}
	}
	return ctagRow(name)
}

// ctagRow is a computed tag's own row. It looks the tag up as it matches,
// so a filter holding it follows the tag when it is kept again, and matches
// nothing once it is taken out.
func ctagRow(name string) stats.Row {
	return stats.CtagRow(name, func(c deck.Card) bool {
		t := globalTags.ctag(name)
		return t != nil && t.match(c)
	})
}

// loadCtags reads the computed tags, or, before there were any, the Tagger
// tags shown with the tags, each as otag:X.
func loadCtags() []*computedTag {
	var tags []*computedTag
	if !state.Load(&tags, state.ComputedTags) {
		var labels []string
		state.Load(&labels, state.GlobalOtags)
		for _, l := range labels {
			tags = append(tags, &computedTag{Name: l, Query: otagQuery(l)})
		}
	}
	out := tags[:0]
	for _, t := range tags {
		if t != nil && strings.TrimSpace(t.Name) != "" {
			out = append(out, t)
		}
	}
	return out
}

// compileCtags reads every computed tag's filter, once they're all there to
// refer to each other.
func (x *tagIndex) compileCtags() {
	for _, t := range x.ctags {
		t.compile()
	}
	x.markLoops()
}

func saveCtags(tags []*computedTag) {
	state.Save(tags, state.ComputedTags, state.GlobalOtags)
}

// shownCtags is the computed tags for the Tags group: the Tagger tags among
// them by label, the rest by name and test.
func shownCtags() (otags []string, computed []stats.Computed) {
	for _, t := range globalTags.ctags {
		if label, ok := t.otag(); ok {
			otags = append(otags, label)
			continue
		}
		t := t
		computed = append(computed, stats.Computed{Name: t.Name, Match: t.match})
	}
	return otags, computed
}

// cardCtags is the computed tags a card has, as the list it's in sees it,
// counted as their rows in the statistics count.
func cardCtags(c deck.Card) []string {
	var out []string
	for _, t := range globalTags.ctags {
		if t.match(c) {
			out = append(out, t.Name)
		}
	}
	return out
}

// splitCtags parts computed tags by name into the Tagger tags shown with
// the tags, drawn in Tagger's colour, and the rest, drawn in their own.
func splitCtags(names []string) (otags, computed []string) {
	for _, n := range names {
		if t := globalTags.ctag(n); t != nil {
			if _, ok := t.otag(); ok {
				otags = append(otags, n)
				continue
			}
		}
		computed = append(computed, n)
	}
	return otags, computed
}

// ctagColour is the colour a computed tag is drawn in: Tagger's for a
// Tagger tag shown with the tags, its own for the rest.
func ctagColour(name string) lipgloss.Color {
	if t := globalTags.ctag(name); t != nil {
		if _, ok := t.otag(); ok {
			return theme.Info
		}
	}
	return theme.ComputedTag
}

// ── Keeping a filter ────────────────────────────────────────────

// filterOf is a list's filter, as a computed tag would keep it, or false
// when the list isn't filtered.
func filterOf(l *cardList) (*computedTag, bool) {
	if l == nil || (strings.TrimSpace(l.filter) == "" && len(l.statFilter) == 0) {
		return nil, false
	}
	return &computedTag{Query: strings.TrimSpace(l.filter), Stats: saveClauses(l.statFilter)}, true
}

// askKeepFilter is T f on a filtered list: a name for its filter.
func (m *Model) askKeepFilter(p *panel, l *cardList) bool {
	t, ok := filterOf(l)
	if !ok {
		return false
	}
	t.compile()
	p.ask(askKeepFilter, "keep the filter as", "")
	p.askInput.Placeholder = "a name, e.g. real ramp"
	p.keeping = t
	return true
}

// keepFilter names the filter the prompt was raised on.
func (m *Model) keepFilter(t *computedTag, name string) {
	name = strings.TrimSpace(name)
	if t == nil || name == "" {
		return
	}
	t.Name = name
	if globalTags.reaches(t.refs(), name) {
		m.notice = "can't keep it as " + name + ": its filter uses " + name + " itself"
		return
	}
	if globalTags.keep(t) {
		m.notice = name + " is replaced with " + t.definition()
	} else {
		m.notice = name + " is kept with the tags — " + keymap.Hint(keymap.Stats, keymap.StatsOtag) + " on its row in the statistics takes it out"
	}
	saveCtags(globalTags.ctags)
	m.refreshLists()
}

// dropCtag takes a computed tag out, and out of any filter it was in,
// since its row is gone from under it.
func (m *Model) dropCtag(name string) {
	row := globalTags.rowOf(name)
	if !globalTags.drop(name) {
		return
	}
	for _, p := range m.ws.panels {
		if l := p.cardsView(); l != nil && l.statFilter.Has(row) {
			l.statFilter = l.statFilter.Without(row)
		}
	}
	saveCtags(globalTags.ctags)
	m.refreshLists()
}

// takeOutCtag is d on a computed tag in the decks panel.
func (m *Model) takeOutCtag(name string) {
	t := globalTags.ctag(name)
	if t == nil {
		return
	}
	def := t.definition()
	m.dropCtag(name)
	m.notice = name + " no longer shows with the tags"
	if _, ok := t.otag(); !ok && def != "" {
		m.notice = name + " is taken out of the tags; its filter was " + def
	}
}

// refreshLists re-narrows every list on screen, whose filters may hold a
// computed tag that has just changed, and redraws the decks panels, which
// list the computed tags.
func (m *Model) refreshLists() {
	for _, p := range m.ws.panels {
		for _, v := range p.stack {
			switch l := v.(type) {
			case *cardList:
				l.refresh()
			case *deckList:
				l.refresh()
			}
		}
	}
}

// ── A category shown with the tags ──────────────────────────────

// ctagOfRow is the computed tag that is just one statistics row, shown with
// the tags by ctrl+t on it, if there is one.
func ctagOfRow(r stats.Row) *computedTag {
	for _, t := range globalTags.ctags {
		if t.Query == "" && len(t.Stats) == 1 {
			sc := t.Stats[0]
			if sc.Op == opName(stats.And) && sc.Group == r.Group && sc.Label == r.Label && sc.Path == r.Path {
				return t
			}
		}
	}
	return nil
}

// categoryName is how a query would write a statistics row, as the name
// of the computed tag ctrl+t makes of it: c:r, t:human, mv=3, r:rare,
// usd<0.5. The row stays the filter (Color leaves out lands, as the row
// does); the name only says which it is.
func categoryName(r stats.Row) (string, bool) {
	label := strings.ToLower(r.Label)
	if r.Group == "" || label == "" {
		return "", false
	}
	switch r.Group {
	case "Color":
		code := map[string]string{"white": "w", "blue": "u", "black": "b", "red": "r", "green": "g",
			"colorless": "c", "multi": "m"}[label]
		return "c:" + code, code != ""
	case stats.TypeGroup:
		return "t:" + label, true
	case "Mana Value":
		if n, ok := strings.CutSuffix(label, "+"); ok {
			return "mv>=" + n, true
		}
		return "mv=" + label, true
	case "Rarity":
		return "r:" + label, true
	case "Price (USD)":
		price := strings.ReplaceAll(strings.ReplaceAll(label, "$", ""), "–", "-")
		if strings.HasPrefix(price, "<") || strings.HasPrefix(price, ">") {
			return "usd" + price, true
		}
		return "usd:" + price, true
	}
	return strings.ToLower(r.Group) + ":" + label, true
}

// ── In the decks panel ──────────────────────────────────────────

// ctagEntries is the computed tags as rows of the decks panel's global tags
// folder, by name, each named as its row in the statistics.
func ctagEntries() []deckEntry {
	var out []deckEntry
	for _, t := range globalTags.ctags {
		out = append(out, deckEntry{kind: entryCtag, name: globalTags.rowOf(t.Name).Name, slug: t.Name})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].slug) < strings.ToLower(out[j].slug) })
	return out
}

// ctagInfo is the information panel for a computed tag's row in the decks
// panel: what it is, its filter, and how to take it out.
func ctagInfo(name string, width int) []string {
	t := globalTags.ctag(name)
	if t == nil {
		return nil
	}
	dim := lipgloss.NewStyle().Foreground(theme.TextDim)
	var out []string
	if label, ok := t.otag(); ok {
		out = append(out, wrapStyled("Scryfall Tagger tag, shown with the tags", width, dim)...)
		out = append(out, wrapStyled("cards Tagger tags "+label, width, dim)...)
	} else {
		out = append(out, wrapStyled("computed tag: a card has it while this filter keeps it", width, dim)...)
		out = append(out, wrapStyled(t.definition(), width, lipgloss.NewStyle().Foreground(theme.ComputedTag))...)
	}
	if t.loops {
		out = append(out, wrapStyled("matches nothing: its filter uses its own name", width, lipgloss.NewStyle().Foreground(theme.Error))...)
	}
	return append(append(out, ""), mutedLines(keymap.Hint(keymap.Decks, keymap.DecksDelete)+": take out of the tags", width)...)
}
