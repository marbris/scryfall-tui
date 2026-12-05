package ui

import (
	"os"
	"strings"
	"testing"

	"ttr/internal/state"
	"ttr/internal/stats"
	"ttr/internal/theme"
)

// typeText types s a key at a time.
func typeText(m Model, s string) Model {
	for _, r := range s {
		if r == ' ' {
			m = drive(m, "space")
			continue
		}
		m = drive(m, string(r))
	}
	return m
}

// slashFilter sets the focused list's / filter as typed.
func slashFilter(m Model, q string) Model {
	return drive(typeText(drive(m, "/"), q), "enter")
}

// keepAs answers T f's prompt with a name.
func keepAs(t *testing.T, m Model, name string) Model {
	t.Helper()
	m = drive(m, "T", "f")
	if p := m.ws.current(); p.asking != askKeepFilter {
		t.Fatalf("T f didn't ask for a name (asking %v, notice %q)", p.asking, m.notice)
	}
	return drive(typeText(m, name), "enter")
}

func TestTFKeepsTheSlashFilterAsATagAmongTheTags(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = slashFilter(m, "t:creature")
	m = keepAs(t, m, "real dorks")

	kept := globalTags.ctag("real dorks")
	if kept == nil || kept.Query != "t:creature" || len(kept.Stats) != 0 {
		t.Fatalf("kept %+v", kept)
	}
	if got := loadCtags(); len(got) != 1 || got[0].Name != "real dorks" || got[0].Query != "t:creature" {
		t.Errorf("computedtags.json holds %+v", got)
	}
	if !strings.Contains(m.notice, "real dorks is kept with the tags") {
		t.Errorf("notice %q", m.notice)
	}

	// It counts in the Tags group of the whole list, filter or not.
	m = drive(m, "b", "s")
	r, ok := findRow(m.statGroups(), "Tags", "real dorks")
	if !ok || r.Count != 3 || r.Path != "ctag:real dorks" || r.Color != theme.ComputedTag {
		t.Fatalf("the Tags row is %+v (found %v), want 3 creatures in the computed tags' colour", r, ok)
	}
	if theme.ComputedTag == theme.Info || theme.ComputedTag == theme.Highlight || theme.ComputedTag == theme.MemberOther {
		t.Error("computed tags share a colour with the other tags")
	}
	// And it filters like any tag.
	m = unfold(m)
	m.pointAt(r)
	m = drive(m, "ctrl+a")
	if n := m.ws.current().cardsView().count(); n != 3 {
		t.Errorf("filtering by it left %d cards, want 3", n)
	}
}

func TestATagKeptFromTheStatisticsKeepsBothFilters(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = slashFilter(m, "mv<=1")
	m = pointStat(t, drive(m, "s"), stats.TypeGroup, "Creature")
	m = drive(m, "ctrl+a")
	// T f keeps it with the statistics up; their ctrl+t is a row's.
	m = keepAs(t, m, "dorks")
	kept := globalTags.ctag("dorks")
	if kept == nil || kept.definition() != "/mv<=1 · [Creature]" {
		t.Fatalf("kept %+v", kept)
	}
	// Llanowar Elves and Elvish Mystic: creatures at one.
	m = drive(m, "b")
	r, ok := findRow(m.statGroups(), "Tags", "dorks")
	if !ok || r.Count != 2 {
		t.Fatalf("dorks counts %+v, want the 2 elves", r)
	}

	// Its filter shows under it when it's highlighted, and ctrl+t on it
	// takes it out of the tags and out of a filter it's in.
	m = unfold(m)
	m.pointAt(r)
	if body := stripANSI(strings.Join(m.renderStats(70), "\n")); !strings.Contains(body, "/mv<=1 · [Creature]") {
		t.Errorf("the definition isn't under the row:\n%s", body)
	}
	if hints := strings.Join(flatHints(m.statsHints()), " "); !strings.Contains(hints, "take out of the tags") {
		t.Errorf("ctrl+t doesn't offer to take it out: %s", hints)
	}
	m = drive(m, "ctrl+a")
	l := m.ws.current().cardsView()
	if len(l.statFilter) != 1 {
		t.Fatalf("the filter is %v", l.statFilter)
	}
	m = drive(m, "ctrl+t")
	if globalTags.ctag("dorks") != nil || len(loadCtags()) != 0 {
		t.Error("dorks is still kept")
	}
	if len(l.statFilter) != 0 || l.count() != len(l.all) {
		t.Errorf("the filter still holds it: %v, %d cards", l.statFilter, l.count())
	}
	if _, ok := findRow(m.statGroups(), "Tags", "dorks"); ok {
		t.Error("its row is still among the tags")
	}
}

func TestAComputedTagShowsOnTheCardAndFPicksIt(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = keepAs(t, slashFilter(m, "t:creature"), "dork")
	m = drive(m, "b")
	l := m.ws.current().cardsView()
	l.selectByName("Llanowar Elves")
	if info := stripANSI(strings.Join(l.info(60), "\n")); !strings.Contains(info, "dork") {
		t.Errorf("the card doesn't show its computed tag:\n%s", info)
	}
	c, _ := l.current()
	var paths []string
	for _, r := range pickRows(effective(c, l.lenderKey())) {
		paths = append(paths, r.Path)
	}
	if !strings.Contains(strings.Join(paths, " "), "ctag:dork") {
		t.Errorf("F walks %v, not the computed tag", paths)
	}
	l.selectByName("Sol Ring")
	if info := stripANSI(strings.Join(l.info(60), "\n")); strings.Contains(info, "dork") {
		t.Errorf("Sol Ring shows the computed tag:\n%s", info)
	}
}

func TestKeepingTheSameNameReplacesIt(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = keepAs(t, slashFilter(m, "t:creature"), "x")
	m = keepAs(t, slashFilter(drive(m, "b"), "t:artifact"), "x")
	if !strings.Contains(m.notice, "replaced") {
		t.Errorf("notice %q doesn't say replaced", m.notice)
	}
	if got := loadCtags(); len(got) != 1 || got[0].Query != "t:artifact" {
		t.Errorf("kept %+v", got)
	}
}

func TestAFilterThatUsesItsOwnNameIsRefused(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	var m Model
	globalTags.keep(&computedTag{Name: "a", Query: "t:creature"})
	globalTags.keep(&computedTag{Name: "b", Stats: []savedClause{{Op: "and", Group: "Tags", Label: "a", Path: "ctag:a"}}})
	m.keepFilter(&computedTag{Stats: []savedClause{{Op: "and", Group: "Tags", Label: "b", Path: "ctag:b"}}}, "a")
	if !strings.Contains(m.notice, "uses a itself") {
		t.Errorf("notice %q", m.notice)
	}
	if globalTags.ctag("a").Query != "t:creature" {
		t.Error("a was replaced by a filter that loops")
	}

	// A hand-edited file that loops matches nothing rather than hanging.
	globalTags = &tagIndex{ctags: []*computedTag{
		{Name: "a", Stats: []savedClause{{Op: "and", Group: "Tags", Label: "b", Path: "ctag:b"}}},
		{Name: "b", Stats: []savedClause{{Op: "and", Group: "Tags", Label: "a", Path: "ctag:a"}}},
	}}
	globalTags.compileCtags()
	for _, c := range deckSample() {
		if len(cardCtags(c)) != 0 {
			t.Errorf("%s has a looping tag", c.Card.Name)
		}
	}
}

func TestTheOtagsShownWithTheTagsBecomeComputedTags(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	if err := os.MkdirAll(state.Path(""), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state.Path(state.GlobalOtags), []byte(`["removal"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadCtags()
	if len(got) != 1 || got[0].Name != "removal" || got[0].Query != "otag:removal" {
		t.Fatalf("read %+v", got)
	}
	if label, ok := got[0].otag(); !ok || label != "removal" {
		t.Error("it isn't the otag it was")
	}
	saveCtags(got)
	if state.Exists(state.GlobalOtags) {
		t.Error("globalotags.json is still there")
	}
	if again := loadCtags(); len(again) != 1 || again[0].Query != "otag:removal" {
		t.Errorf("read back %+v", again)
	}
}

func TestARestoredFilterFindsAComputedTagByName(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	globalTags.keep(&computedTag{Name: "dork", Query: "t:creature"})
	l := m.ws.current().cardsView()
	ps := panelSession{Stats: []savedClause{{Op: "and", Group: "Tags", Label: "dork", Path: "ctag:dork"},
		{Op: "not", Group: "Rarity", Label: "mythic"}}}
	ps.applyLayout(l)
	if n := l.count(); n != 2 {
		t.Errorf("dork and not mythic left %d cards, want the 2 elves", n)
	}
}

// flatHints is hints as "key what" strings.
func flatHints(keys [][2]string) []string {
	var out []string
	for _, k := range keys {
		out = append(out, k[0]+" "+k[1])
	}
	return out
}

// ── Hints ───────────────────────────────────────────────────────

func TestTFIsOfferedOnlyWithAFilterAndNeedsNoEditingDeck(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	// T's menu, at the top, is drawn whether ? is on or not.
	m = drive(m, "T")
	if view := stripANSI(m.View()); strings.Contains(view, "keep this list's filter") || !strings.Contains(view, "editing deck") {
		t.Errorf("T's menu without a filter:\n%s", view)
	}
	if m = drive(m, "f"); m.ws.current().asking != askNone || !strings.Contains(m.notice, "no filter") {
		t.Errorf("T f with no filter: asking %v, notice %q", m.ws.current().asking, m.notice)
	}
	m = slashFilter(m, "t:creature")
	m = drive(m, "T")
	if view := stripANSI(m.View()); strings.Count(view, "keep this list's filter as a tag (no deck)") != 1 {
		t.Errorf("T's menu with a filter doesn't offer f once:\n%s", view)
	}
	// No deck is being edited, and T f works anyway: it writes into none.
	if target, _ := m.editTarget(); target != nil {
		t.Fatal("the test needs no editing deck")
	}
	if m = drive(m, "f"); m.ws.current().asking != askKeepFilter {
		t.Errorf("T f didn't ask for a name (notice %q)", m.notice)
	}
	// ctrl+t is no longer a list key: with a filter and the statistics
	// closed it neither asks nor is offered.
	m = drive(m, "esc", "?")
	if view := stripANSI(m.View()); strings.Contains(view, "ctrl+t") || strings.Contains(view, "keep the filter") {
		t.Errorf("ctrl+t offered on the list:\n%s", view)
	}
	if m = drive(m, "ctrl+t"); m.ws.current().asking != askNone {
		t.Error("ctrl+t on the list asked for a name")
	}
}

func TestWithTheStatisticsUpCtrlTIsOfferedByTheRowUnderIt(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	withTagger(t)
	m := withCards(sized(170, 50), "d", taggedCards(), sortArrival)
	m = drive(m, "s", "?")

	// On a category: show it with the tags. Never to keep the filter.
	m = pointStat(t, m, stats.TypeGroup, "Instant")
	if view := stripANSI(m.View()); strings.Contains(view, "keep the filter") || !strings.Contains(view, "ctrl+t show with the tags") {
		t.Errorf("ctrl+t not offered on a category:\n%s", view)
	}
	// On a heading: nothing.
	m = pointStat(t, m, stats.TypeGroup, "Instant")
	for i := 0; i < 40; i++ {
		if r, ok := m.statUnder(); ok && r.Heading {
			break
		}
		m = drive(m, "ctrl+k")
	}
	if r, ok := m.statUnder(); !ok || !r.Heading {
		t.Fatal("didn't reach a heading")
	}
	if what, _ := m.ctrlTUnder(); what != ctrlTNone {
		t.Errorf("ctrl+t does %v on a heading", what)
	}
	if hints := strings.Join(flatHints(m.statsHints()), " "); strings.Contains(hints, "ctrl+t") {
		t.Errorf("ctrl+t offered on a heading: %s", hints)
	}
	// On a Tagger row: show it with the tags.
	m = pointStat(t, m, stats.TaggerGroup, "removal")
	if view := stripANSI(m.View()); !strings.Contains(view, "show with the tags") {
		t.Errorf("not offered on a Tagger row:\n%s", view)
	}
	// With a filter, on a category: it shows the category, never keeps
	// the filter — that is T f's.
	m = slashFilter(m, "sol")
	m = pointStat(t, m, stats.TypeGroup, "Instant")
	if view := stripANSI(m.View()); strings.Contains(view, "keep the filter") {
		t.Errorf("ctrl+t offers to keep the filter:\n%s", view)
	}
	m = keepAs(t, m, "rocks")
	// On the computed tag's row: take it out.
	m = drive(m, "b")
	m = pointStat(t, m, "Tags", "rocks")
	if view := stripANSI(m.View()); !strings.Contains(view, "take out of the tags") {
		t.Errorf("not offered on the computed row:\n%s", view)
	}
}

func TestWhileNamingAFilterOnlyThePromptsKeysAreOffered(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = slashFilter(m, "t:creature")
	for _, expanded := range []bool{false, true} {
		mm := m
		if expanded {
			mm = drive(mm, "?")
		}
		mm = drive(mm, "T", "f")
		view := stripANSI(mm.View())
		for _, want := range []string{"keep the filter as:", "keep /t:creature as a tag", "leave"} {
			if !strings.Contains(view, want) {
				t.Errorf("? %v: %q missing while naming:\n%s", expanded, want, view)
			}
		}
		for _, gone := range []string{"sort", "flip", "select"} {
			if strings.Contains(view, gone) {
				t.Errorf("? %v: %q offered while naming:\n%s", expanded, gone, view)
			}
		}
		// esc backs out, keeping nothing; an empty name does too.
		if out := drive(mm, "esc"); out.ws.current().asking != askNone || len(globalTags.ctags) != 0 {
			t.Error("esc didn't back out")
		}
		if out := drive(mm, "enter"); out.ws.current().asking != askNone || len(globalTags.ctags) != 0 {
			t.Error("an empty name kept something")
		}
	}
}

// cursorOnSlug puts the decks panel's cursor on the row with a slug and kind.
func cursorOnSlug(t *testing.T, l *deckList, kind entryKind, slug string) {
	t.Helper()
	for i, r := range l.rows {
		if r.kind == kind && r.slug == slug {
			l.cursor.at = i
			return
		}
	}
	t.Fatalf("no row %q among %v", slug, l.rows)
}

func TestTheGlobalTagsFolderListsEveryComputedTagAndDTakesOneOut(t *testing.T) {
	isolate(t)
	resetDecks(t)
	freshGlobalTags(t)
	m := openPanel(sized(160, 30), "d", "")
	// Kept after the model is built, which reads the global tags afresh.
	globalTags.keep(&computedTag{Name: "dorks", Query: "t:creature mv<=1"})
	globalTags.keep(&computedTag{Name: "removal", Query: otagQuery("removal")})
	saveCtags(globalTags.ctags)
	m.refreshLists()

	l := m.ws.current().top().(*deckList)
	cursorOnSlug(t, l, entryFolder, globalTagsFolder)
	m = drive(m, "enter")
	view := stripANSI(m.View())
	for _, want := range []string{"ctag:dorks", "otag:removal"} {
		if !strings.Contains(view, want) {
			t.Errorf("the global tags folder doesn't list %s:\n%s", want, view)
		}
	}
	if strings.Contains(l.subtitle(), "2") {
		t.Errorf("the computed tags count as decks: %q", l.subtitle())
	}

	// Its information: the filter, and what d does here.
	cursorOnSlug(t, l, entryCtag, "dorks")
	info := stripANSI(strings.Join(l.info(40), "\n"))
	for _, want := range []string{"computed tag", "/t:creature mv<=1", "d: take out of the tags"} {
		if !strings.Contains(info, want) {
			t.Errorf("its information lacks %q:\n%s", want, info)
		}
	}
	if view := stripANSI(m.View()); !strings.Contains(view, "d: take out of the tags") {
		t.Errorf("the information panel doesn't show what d does:\n%s", view)
	}

	// The deck keys do nothing on it.
	for _, k := range []string{"enter", "c", "y", "x", "t", "r"} {
		m = drive(m, k)
		if p := m.ws.current(); p.asking != askNone || l.moving != nil || len(m.ws.panels) != 1 {
			t.Fatalf("%s did something on a computed tag (asking %v, moving %v, %d panels)", k, p.asking, l.moving, len(m.ws.panels))
		}
	}
	if len(globalTags.ctags) != 2 {
		t.Fatal("a deck key took a computed tag out")
	}

	// d takes it out, at once, and says what its filter was.
	m = drive(m, "d")
	if l.confirming != nil {
		t.Fatal("d asks to confirm")
	}
	if globalTags.ctag("dorks") != nil || len(loadCtags()) != 1 {
		t.Fatalf("dorks is still kept: %v", loadCtags())
	}
	if !strings.Contains(m.notice, "/t:creature mv<=1") {
		t.Errorf("notice %q doesn't keep the filter", m.notice)
	}
	if view := stripANSI(m.View()); strings.Contains(view, "ctag:dorks") || !strings.Contains(view, "otag:removal") {
		t.Errorf("the folder didn't follow:\n%s", view)
	}

	// The last one out takes the folder with it.
	cursorOnSlug(t, l, entryCtag, "removal")
	m = drive(m, "d")
	for _, r := range l.rows {
		if r.slug == globalTagsFolder {
			t.Errorf("the global tags folder stays with nothing in it: %v", l.rows)
		}
	}
}

func TestTheDecksFilterFindsAComputedTag(t *testing.T) {
	isolate(t)
	resetDecks(t)
	freshGlobalTags(t)
	m := openPanel(sized(160, 30), "d", "")
	globalTags.keep(&computedTag{Name: "real ramp", Query: "t:artifact"})
	m.refreshLists()
	l := m.ws.current().top().(*deckList)
	l.setFilter("ramp")
	if len(l.rows) != 1 || l.rows[0].kind != entryCtag {
		t.Fatalf("filtering by ramp shows %v", l.rows)
	}
	if line := stripANSI(renderEntry(l.rows[0], 40, false)); !strings.Contains(line, "ctag:real ramp") || !strings.Contains(line, globalTagsFolder) {
		t.Errorf("the row reads %q", line)
	}
}

func TestCtagInTheSlashFilterIsTheComputedTag(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = slashFilter(m, "t:creature")
	m = keepAs(t, m, "Real Dorks")
	m = drive(m, "b")

	// Quoted for the space, in any case, as the tag's row counts.
	m = slashFilter(m, `ctag:"real dorks"`)
	l := m.ws.current().cardsView()
	if l.count() != 3 {
		t.Fatalf("ctag: left %d cards, want the 3 creatures", l.count())
	}
	m = drive(m, "b")
	m = slashFilter(m, `-ctag:"real dorks"`)
	if l.count() != len(l.all)-3 {
		t.Errorf("-ctag: left %d of %d cards", l.count(), len(l.all))
	}

	// It follows the tag: kept again, the filter holding it changes with it.
	globalTags.keep(&computedTag{Name: "real dorks", Query: "t:creature mv<=1"})
	m.refreshLists()
	if len(globalTags.ctags) != 1 {
		t.Errorf("a name differing in case made a second tag: %d", len(globalTags.ctags))
	}
	if l.count() != len(l.all)-2 {
		t.Errorf("after keeping it again -ctag: left %d of %d cards, want all but the 2 elves", l.count(), len(l.all))
	}
	// Taken out, it matches nothing.
	m.dropCtag("real dorks")
	if l.count() != len(l.all) {
		t.Errorf("with the tag gone -ctag: left %d of %d cards", l.count(), len(l.all))
	}
}

func TestKeepingRefusesALoopThroughCtag(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	globalTags.keep(&computedTag{Name: "a", Query: "ctag:b t:creature"})
	m.keepFilter(&computedTag{Query: "ctag:A"}, "b")
	if globalTags.ctag("b") != nil || !strings.Contains(m.notice, "uses b itself") {
		t.Errorf("kept a loop; notice %q", m.notice)
	}

	// A hand-edited file with one matches nothing, and doesn't recurse.
	globalTags = &tagIndex{ctags: []*computedTag{
		{Name: "a", Query: "ctag:b"},
		{Name: "b", Query: "ctag:a"},
	}}
	globalTags.compileCtags()
	for _, c := range deckSample() {
		if len(cardCtags(c)) != 0 {
			t.Fatalf("%s has a looping tag", c.Card.Name)
		}
	}
	if info := stripANSI(strings.Join(ctagInfo("a", 60), " ")); !strings.Contains(info, "uses its own name") {
		t.Errorf("the loop isn't said: %s", info)
	}
}

func TestComputedTagsAreDrawnApartFromTaggersAndYours(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	globalTags.keep(&computedTag{Name: "dorks", Query: "t:creature"})
	globalTags.keep(&computedTag{Name: "removal", Query: otagQuery("removal")})
	otags, ctags := splitCtags([]string{"dorks", "removal"})
	if len(otags) != 1 || otags[0] != "removal" || len(ctags) != 1 || ctags[0] != "dorks" {
		t.Fatalf("split into %v and %v", otags, ctags)
	}
	if ctagColour("dorks") != theme.ComputedTag || ctagColour("removal") != theme.Info {
		t.Error("the decks panel's rows aren't in the statistics' colours")
	}
	if globalTags.rowOf("dorks").Color != theme.ComputedTag || globalTags.rowOf("removal").Color != theme.Info {
		t.Error("the rows' colours differ")
	}
}

func TestCtrlTOnACategoryShowsItWithTheTags(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = drive(m, "s")
	m = pointStat(t, m, stats.TypeGroup, "Creature")
	m = drive(m, "ctrl+t")
	kept := globalTags.ctag("t:creature")
	if kept == nil || kept.Query != "" || len(kept.Stats) != 1 || kept.Stats[0].Path != "type:Creature" {
		t.Fatalf("kept %+v (notice %q)", kept, m.notice)
	}
	if got := loadCtags(); len(got) != 1 || got[0].Name != "t:creature" {
		t.Errorf("computedtags.json holds %+v", got)
	}
	r, ok := findRow(m.statGroups(), "Tags", "t:creature")
	if !ok || r.Count != 3 || r.Color != theme.ComputedTag {
		t.Fatalf("its row among the tags is %+v (found %v), want the 3 creatures", r, ok)
	}
	// ctag: in / finds it like any computed tag.
	l := m.ws.current().cardsView()
	m = drive(m, "s")
	m = slashFilter(m, "ctag:t:creature")
	if l.count() != 3 {
		t.Errorf("ctag:t:creature left %d cards", l.count())
	}
	m = drive(m, "b", "s")

	// On the Creature row again it offers to take it out, and does.
	m = pointStat(t, m, stats.TypeGroup, "Creature")
	if what, name := m.ctrlTUnder(); what != ctrlTDrop || name != "t:creature" {
		t.Errorf("ctrl+t again would do %v to %q", what, name)
	}
	if hints := strings.Join(flatHints(m.statsHints()), " "); !strings.Contains(hints, "ctrl+t take out of the tags") {
		t.Errorf("hints: %s", hints)
	}
	m = drive(m, "ctrl+t")
	if globalTags.ctag("t:creature") != nil {
		t.Error("ctrl+t again didn't take it out")
	}
}

func TestCategoryNamesReadAsQueries(t *testing.T) {
	for _, tc := range []struct{ group, label, path, want string }{
		{"Color", "Red", "", "c:r"},
		{"Color", "Multi", "", "c:m"},
		{"Color", "Colorless", "", "c:c"},
		{stats.TypeGroup, "Human", "type:Creature/Human", "t:human"},
		{stats.TypeGroup, "Creature", "type:Creature", "t:creature"},
		{"Mana Value", "3", "", "mv=3"},
		{"Mana Value", "7+", "", "mv>=7"},
		{"Mana Value", "X", "", "mv=x"},
		{"Rarity", "mythic", "", "r:mythic"},
		{"Price (USD)", "<$0.5", "", "usd<0.5"},
		{"Price (USD)", "$1–5", "", "usd:1-5"},
		{"Price (USD)", ">$100", "", "usd>100"},
	} {
		got, ok := categoryName(stats.Row{Group: tc.group, Label: tc.label, Path: tc.path})
		if !ok || got != tc.want {
			t.Errorf("%s %s: %q, want %q", tc.group, tc.label, got, tc.want)
		}
	}
}

func TestTabInTheSlashFilterCompletesTagsCtagsAndOtags(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	withTagger(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	globalTags.keep(&computedTag{Name: "real dorks", Query: "t:creature"})
	globalTags.keep(&computedTag{Name: "removal", Query: otagQuery("removal")})
	p := m.ws.current()
	l := p.cardsView()

	// tag: from the list's tags; the list narrows as it fills in.
	m = typeText(drive(m, "/"), "tag:ra")
	m = drive(m, "tab")
	if got := p.filterInput.Value(); got != "tag:ramp " {
		t.Fatalf("tab made %q", got)
	}
	if l.count() != 3 {
		t.Errorf("tag:ramp left %d cards", l.count())
	}
	// Several fit: listed, then walked.
	m = typeText(m, "-tag:")
	m = drive(m, "tab")
	if !strings.Contains(m.notice, "ramp · removal · wincon") {
		t.Errorf("notice %q", m.notice)
	}
	m = drive(m, "tab")
	if got := p.filterInput.Value(); got != "tag:ramp -tag:ramp" {
		t.Errorf("the walk shows %q", got)
	}
	m = drive(m, "esc")

	// ctag: from the computed tags, quoted when the name has a space.
	m = typeText(drive(m, "/"), "ctag:rea")
	m = drive(m, "tab")
	if got := p.filterInput.Value(); got != `ctag:"real dorks" ` {
		t.Fatalf("tab made %q", got)
	}
	if l.count() != 3 {
		t.Errorf("ctag:\"real dorks\" left %d cards", l.count())
	}
	m = drive(m, "esc")

	// otag: from Scryfall Tagger.
	m = typeText(drive(m, "/"), "(otag:ram")
	m = drive(m, "tab")
	if got := p.filterInput.Value(); got != "(otag:ramp " {
		t.Errorf("tab made %q", got)
	}
	m = drive(m, "esc")

	// Anywhere else tab does nothing, and types nothing.
	m = typeText(drive(m, "/"), "elf")
	m = drive(m, "tab")
	if got := p.filterInput.Value(); got != "elf" {
		t.Errorf("tab on a plain word made %q", got)
	}
}

func TestWhileFilteringOnlyThePromptsKeysAreOffered(t *testing.T) {
	isolate(t)
	freshGlobalTags(t)
	for _, expanded := range []bool{false, true} {
		mm := withCards(sized(170, 50), "d", deckSample(), sortArrival)
		if expanded {
			mm = drive(mm, "?")
		}
		mm = typeText(drive(mm, "/"), "elf")
		view := stripANSI(mm.View())
		for _, want := range []string{"enter keep the filter", "esc put back the filter before"} {
			if !strings.Contains(view, want) {
				t.Errorf("? %v: %q isn't offered:\n%s", expanded, want, view)
			}
		}
		if strings.Contains(view, "complete the tag") || strings.Contains(view, "statistics") {
			t.Errorf("? %v: keys the prompt doesn't have are offered:\n%s", expanded, view)
		}
		mm = typeText(mm, " tag:")
		if view := stripANSI(mm.View()); !strings.Contains(view, "tab shift+tab complete the tag") {
			t.Errorf("? %v: tab isn't offered on tag:\n%s", expanded, view)
		}
	}
}
