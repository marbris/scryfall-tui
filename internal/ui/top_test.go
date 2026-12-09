package ui

import (
	"strings"
	"testing"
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

func TestTheLeaderMenuIsInItsThreeGroups(t *testing.T) {
	// At 120 columns two rows hold it: making and taking away panels, then
	// changing every list.
	m := drive(withCards(sized(120, 30), "f", sample(), sortArrival), "space")
	if got := len(m.leaderBarLines()); got > topRows {
		t.Errorf("at 120 columns the leader's menu takes %d lines:\n%s", got, topBlock(m))
	}
	// At 80 each group has a row: nothing lost, nothing split.
	m = drive(withCards(sized(80, 30), "f", sample(), sortArrival), "space")
	lines := m.leaderBarLines()
	if len(lines) != 3 {
		t.Fatalf("at 80 columns the menu takes %d lines, want a row a group:\n%s", len(lines), topBlock(m))
	}
	for i, want := range [][]string{
		{"f find", "d decks", "r rules", "c settings", "g goldfish", "n copy", "u undo close"},
		{"x close", "o only"},
		{"w commit all", "s git push", ". sort all", "/ filter", "b clear all", "t lend tags"},
	} {
		for _, w := range want {
			if !strings.Contains(stripANSI(lines[i]), w) {
				t.Errorf("row %d lacks %q: %q", i+1, w, stripANSI(lines[i]))
			}
		}
	}
}
