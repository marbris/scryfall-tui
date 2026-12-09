package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ttr/internal/deck"
	"ttr/internal/mtg"
	"ttr/internal/stats"
)

// Tests for the small items of notes/improvement-notes-for-later.md
// (plan 2026-12-09-public-decks-primer-and-small-items).

// withSearchLimit sets config.json's search_limit for one test.
func withSearchLimit(t *testing.T, n int) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	os.MkdirAll(filepath.Join(dir, "ttr"), 0755)
	body := "{}"
	if n > 0 {
		body = `{"search_limit": ` + itoa(n) + `}`
	}
	if err := os.WriteFile(filepath.Join(dir, "ttr", "config.json"), []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func headerOf(m Model) string {
	lines := splitLines(stripANSI(m.View()))
	return strings.Join(lines[:min(len(lines), 8)], "\n")
}

func TestAWholeSearchAnswerDoesNotNameTheOrderItAskedFor(t *testing.T) {
	withStore(t)
	scryfallAsked(t)
	withSearchLimit(t, 0)
	m, p := typed(sized(160, 30), "t:creature")
	m, cmd := press(m, "enter")
	m = settle(m, cmd)
	if l := p.cardsView(); l == nil || len(l.rows) != 2 {
		t.Fatalf("the panel holds %v", p.cardsView())
	}
	if strings.Contains(headerOf(m), "edhrec") {
		t.Errorf("every match came back, yet the header names the order:\n%s", headerOf(m))
	}
}

func TestACutSearchAnswerNamesTheOrderAndTheLimitComesFromTheConfig(t *testing.T) {
	withStore(t)
	scryfallAsked(t)
	withSearchLimit(t, 1)
	m, p := typed(sized(160, 30), "t:creature")
	m, cmd := press(m, "enter")
	m = settle(m, cmd)
	l := p.cardsView()
	if l == nil || len(l.rows) != 1 {
		t.Fatalf("search_limit 1 kept %v", l)
	}
	if !strings.Contains(headerOf(m), "edhrec") {
		t.Errorf("1 of 2 came back, and the header doesn't say which order chose it:\n%s", headerOf(m))
	}
	if !strings.Contains(headerOf(m), "1/2") {
		t.Errorf("the header doesn't say how many matched:\n%s", headerOf(m))
	}
}

func statsBody(m Model) string { return stripANSI(strings.Join(m.renderStats(70), "\n")) }

func TestTheTagHeadingsSayWhatTabHasSet(t *testing.T) {
	withTagger(t)
	m := withCards(sized(170, 50), "d", taggedSample(), sortArrival)
	m = drive(m, "s")
	body := statsBody(m)
	if !strings.Contains(body, "Tags · by count") || !strings.Contains(body, "Scryfall Tagger · tree") {
		t.Fatalf("the headings don't say their order:\n%s", body)
	}
	m = drive(pointStat(t, m, "Tags", "ramp"), "tab")
	m = drive(pointStat(t, m, stats.TaggerGroup, "removal"), "tab")
	body = statsBody(m)
	if !strings.Contains(body, "Tags · by name") || !strings.Contains(body, "Scryfall Tagger · smallest") {
		t.Errorf("tab didn't change what the headings say:\n%s", body)
	}
}

// taggedSample is deckSample with Scryfall Tagger's oracle ids on three
// cards (withTagger's: sol is ramp, shatter and disenchant removal).
func taggedSample() []deck.Card {
	cards := deckSample()
	cards = append(cards,
		deck.Card{Qty: 1, Card: mtg.Card{Name: "Shatter", OracleID: "shatter", TypeLine: "Instant", CMC: 2, Rarity: "common"}},
		deck.Card{Qty: 1, Card: mtg.Card{Name: "Disenchant", OracleID: "disenchant", TypeLine: "Instant", CMC: 2, Rarity: "common"}},
	)
	for i := range cards {
		if cards[i].Card.Name == "Sol Ring" {
			cards[i].Card.OracleID = "sol"
		}
	}
	return cards
}

// barOf is how many cells of a statistics row's bar are filled, and how
// many are left.
func barOf(t *testing.T, m Model, label string) (filled, empty int) {
	t.Helper()
	for _, line := range m.renderStats(70) {
		plain := stripANSI(line)
		if strings.Contains(plain, " "+label+" ") && strings.ContainsAny(plain, "█─") {
			return strings.Count(plain, "█"), strings.Count(plain, "─")
		}
	}
	t.Fatalf("no row %q:\n%s", label, statsBody(m))
	return
}

func TestTabOffTheTagsScalesEachGroupToItsOwn(t *testing.T) {
	isolate(t)
	m := withCards(sized(170, 50), "d", deckSample(), sortArrival)
	m = unfold(drive(m, "s"))
	// Four green cards against fourteen commons: a short bar on one scale.
	m = pointStat(t, m, "Color", "Green")
	before, _ := barOf(t, m, "Green")
	if hints := strings.Join(flatHints(m.statsHints()), " "); !strings.Contains(hints, "bars per group") {
		t.Errorf("tab isn't offered off the tags: %s", hints)
	}
	m = drive(m, "tab")
	if !m.stats.groupScale || !strings.Contains(m.statTitle(), "bars per group") {
		t.Fatalf("tab didn't scale per group (title %q)", m.statTitle())
	}
	after, empty := barOf(t, m, "Green")
	if after <= before {
		t.Errorf("Green's bar is %d cells per group, %d on one scale", after, before)
	}
	// The group's longest fills its bar.
	if empty != 0 {
		t.Errorf("Green, its group's longest, leaves %d cells empty", empty)
	}
	if hints := strings.Join(flatHints(m.statsHints()), " "); !strings.Contains(hints, "bars on one scale") {
		t.Errorf("tab doesn't offer the way back: %s", hints)
	}
	// Kept in the session.
	m.saveSession()
	if s := loadSession(); !s.GroupScale {
		t.Error("the session doesn't keep the scale")
	}
}

func TestCtrlSlashFiltersTheStatisticsTags(t *testing.T) {
	withTagger(t)
	m := withCards(sized(170, 50), "d", taggedSample(), sortArrival)
	m = unfold(drive(m, "s"))
	if hints := strings.Join(flatHints(m.statsHints()), " "); !strings.Contains(hints, "ctrl+/ filter the tags") {
		t.Errorf("ctrl+/ isn't offered in the statistics: %s", hints)
	}
	m = typeIn(drive(m, "ctrl+_"), "rem")
	var tags, tagger []string
	for _, g := range m.statGroups() {
		for _, r := range g.Rows {
			switch g.Title {
			case "Tags":
				tags = append(tags, r.Label)
			case stats.TaggerGroup:
				tagger = append(tagger, r.Label)
			}
		}
	}
	if strings.Join(tags, " ") != "removal" {
		t.Errorf("the Tags are %v, want removal alone", tags)
	}
	// Every Tagger tag that matches, the children of a folded parent too.
	if len(tagger) != 3 || !strings.Contains(strings.Join(tagger, " "), "removal-enchantment") {
		t.Errorf("Scryfall Tagger shows %v", tagger)
	}
	if l := m.ws.current().cardsView(); l.filter != "" {
		t.Errorf("ctrl+/ filtered the list: %q", l.filter)
	}
	m = drive(m, "enter")
	if !strings.Contains(m.statTitle(), "tags /rem") {
		t.Errorf("the title doesn't name the tags' filter: %q", m.statTitle())
	}
	if view := stripANSI(drive(m, "?").View()); !strings.Contains(view, "esc clear the tags' filter") {
		t.Errorf("esc doesn't offer to clear it:\n%s", view)
	}
	m = drive(m, "esc")
	if m.stats.tagFilter != "" {
		t.Errorf("esc left the tags' filter %q", m.stats.tagFilter)
	}
	// esc in the prompt puts back the one before.
	m = drive(typeIn(drive(m, "ctrl+_"), "ramp"), "esc")
	if m.stats.tagFilter != "" {
		t.Errorf("esc in the prompt kept %q", m.stats.tagFilter)
	}
}

func TestBAndShiftBNoLongerClear(t *testing.T) {
	m := withCards(sized(120, 30), "d", deckSample(), sortArrival)
	m = slashFilter(m, "elf")
	m = drive(m, "b", "B")
	if l := m.ws.current().cardsView(); l.filter != "elf" {
		t.Errorf("b or B still clears the filter: %q", l.filter)
	}
}
