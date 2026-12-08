package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTheLogoLettersLineUp(t *testing.T) {
	for i, letter := range logoLetters {
		if len(letter) != logoHeight {
			t.Fatalf("letter %d has %d rows, want %d", i, len(letter), logoHeight)
		}
		for r, row := range letter {
			if lipgloss.Width(row) != lipgloss.Width(letter[0]) {
				t.Errorf("letter %d row %d is %d wide, its first row %d", i, r, lipgloss.Width(row), lipgloss.Width(letter[0]))
			}
		}
	}
	if len(logoLetters) != 5 {
		t.Errorf("%d letters, want the five of TUTOR, one per color of mana", len(logoLetters))
	}
}

func TestTheSplashShowsTheLogoWhereItFits(t *testing.T) {
	m := sized(120, 40)
	view := stripANSI(m.View())
	if !strings.Contains(view, "████████╗") {
		t.Errorf("a 120x40 splash has no logo:\n%s", view)
	}
	if strings.Contains(view, "Tutor\n") || strings.Contains(view, " Tutor ") {
		t.Error("the splash shows the plain name as well as the logo")
	}
	for _, want := range []string{"find cards", "your decks", "for the menu"} {
		if !strings.Contains(view, want) {
			t.Errorf("the splash with the logo lost %q", want)
		}
	}
}

func TestASmallTerminalGetsTheNameInPlainLetters(t *testing.T) {
	for _, size := range [][2]int{{40, 40}, {120, 14}} {
		m := sized(size[0], size[1])
		view := stripANSI(m.View())
		if strings.Contains(view, "█") {
			t.Errorf("%dx%d: the logo doesn't fit, but is drawn:\n%s", size[0], size[1], view)
		}
		if !strings.Contains(view, "Tutor") {
			t.Errorf("%dx%d: no name on the splash:\n%s", size[0], size[1], view)
		}
		for _, line := range strings.Split(view, "\n") {
			if lipgloss.Width(line) > size[0] {
				t.Errorf("%dx%d: a line runs %d wide", size[0], size[1], lipgloss.Width(line))
			}
		}
	}
}
