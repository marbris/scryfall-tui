package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The keys and the last thing you did sit in two lines above the panels,
// always two, so the panels never move when a notice comes or goes.

func TestThePanelsStayPutWhateverTheTopLinesSay(t *testing.T) {
	base := withCards(sized(120, 30), "f", sample(), sortArrival)

	noticed := base
	noticed.notice = "+1 Sol Ring"
	expanded := base
	expanded.hintsExpanded = true

	states := map[string]Model{
		"plain":      base,
		"a notice":   noticed,
		"the leader": drive(base, "space"),
		"the i bar":  drive(base, "i"),
		"the T menu": drive(base, "T"),
		"the / bar":  drive(base, "/"),
	}
	for name, m := range states {
		if got := m.topHeight(); got != topRows {
			t.Errorf("%s: the top takes %d lines, want %d:\n%s", name, got, topRows, topBlock(m))
		}
		lines := strings.Split(stripANSI(m.View()), "\n")
		if len(lines) != 30 {
			t.Errorf("%s: the frame is %d lines, want 30", name, len(lines))
		}
		if !strings.HasPrefix(lines[topRows], "╭") {
			t.Errorf("%s: the panels don't start on line %d: %q", name, topRows, lines[topRows])
		}
	}
}

func TestTheKeysAreAboveTheNotice(t *testing.T) {
	m := withCards(sized(120, 30), "f", sample(), sortArrival)
	m.notice = "+1 Sol Ring"
	lines := strings.Split(stripANSI(m.View()), "\n")
	if !strings.Contains(lines[0], "quit") {
		t.Errorf("the keys aren't on the first line: %q", lines[0])
	}
	if !strings.Contains(lines[1], "+1 Sol Ring") {
		t.Errorf("the notice isn't on the second line, next to the panels: %q", lines[1])
	}
}

func TestTheCompletionListIsNextToTheBarYouTypeIn(t *testing.T) {
	withCardNames(t)
	m, _ := ownDeck(sized(160, 30))
	m = drive(typeIn(drive(m, "i"), "sol"), "tab")
	if m.notice == "" {
		t.Fatal("tab listed nothing")
	}
	lines := strings.Split(stripANSI(m.View()), "\n")
	want := stripANSI(m.notice)
	if len(want) > 20 {
		want = want[:20]
	}
	if !strings.Contains(lines[1], want) {
		t.Errorf("the completion list isn't on the second line:\n%s\n%s", lines[0], lines[1])
	}
}

func TestWithKeysOnTheLeaderMenuStandsAboveTheKeysLine(t *testing.T) {
	m := withCards(sized(80, 30), "f", sample(), sortArrival)
	m.hintsExpanded = true

	block := topBlock(m)
	lines := strings.Split(block, "\n")
	if !strings.Contains(lines[0], "space:") {
		t.Errorf("the leader's menu doesn't lead the top: %q", lines[0])
	}
	for _, want := range []string{"q quit", "u undo close", "o only", "t lend tags"} {
		if !strings.Contains(block, want) {
			t.Errorf("%q isn't in the top with ? on:\n%s", want, block)
		}
	}
	height := m.topHeight()

	// A notice takes a line of its own, and the panels don't move for it.
	m.notice = "+1 Sol Ring"
	block = topBlock(m)
	lines = strings.Split(block, "\n")
	if !strings.Contains(lines[len(lines)-1], "Sol Ring") || !strings.Contains(lines[len(lines)-2], "q quit") {
		t.Errorf("the notice isn't under the keys:\n%s", block)
	}
	if m.topHeight() != height {
		t.Errorf("a notice moved the panels with ? on: %d lines, then %d", height, m.topHeight())
	}
}

func TestTheLeaderMenuIsOneWrappedRowInItsGroupsOrder(t *testing.T) {
	// One row, wrapped where it runs out: making panels, then taking them
	// away, then changing every list, a bar between the groups.
	m := drive(withCards(sized(120, 30), "f", sample(), sortArrival), "space")
	if got := len(m.leaderBarLines()); got > topRows {
		t.Errorf("at 120 columns the leader's menu takes %d lines:\n%s", got, topBlock(m))
	}
	m = drive(withCards(sized(80, 30), "f", sample(), sortArrival), "space")
	lines := m.leaderBarLines()
	if len(lines) < 2 {
		t.Fatalf("at 80 columns the menu doesn't wrap:\n%s", topBlock(m))
	}
	flat := stripANSI(strings.Join(lines, " "))
	order := []string{"f find", "d decks", "r rules", "c settings", "g goldfish", "n copy", "u undo close",
		"x close", "o only", "w commit all", "s git push", ". sort all", "/ filter", "b clear all", "t lend tags"}
	at := -1
	for _, w := range order {
		i := strings.Index(flat, w)
		if i < at {
			t.Errorf("%q is out of order in %q", w, flat)
		}
		at = i
	}
	wide := stripANSI(strings.Join(drive(withCards(sized(200, 30), "f", sample(), sortArrival), "space").leaderBarLines(), " "))
	if !strings.Contains(wide, "u undo close │ x close") || !strings.Contains(wide, "o only │ w commit all") {
		t.Errorf("no bar between the groups: %q", wide)
	}
	// In color, measured without the escapes: they take no room.
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(termenv.Ascii) })
	if colored := m.leaderBarLines(); len(colored) != len(lines) {
		t.Errorf("in color the menu takes %d lines, %d without", len(colored), len(lines))
	}
	lipgloss.SetColorProfile(termenv.Ascii)
	// Groups share a line: a row breaks where it runs out, not per group.
	if second := stripANSI(lines[1]); !strings.Contains(second, "o only │ w commit all") {
		t.Errorf("the groups each took a row: %q", second)
	}
}
