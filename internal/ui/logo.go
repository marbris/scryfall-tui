package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ttr/internal/theme"
)

// The logo on the splash: TUTOR in big block letters, the figlet font
// "ANSI Shadow" that many terminal programs open with (LazyVim among them):
// full blocks for the letters, box-drawing lines for their shadow. Each
// letter is one of the five colors of mana, in the order Magic gives them,
// W U B R G, which TUTOR happens to have five letters for.
//
// The letters are drawn here once, so the README's picture of the logo
// (demo/logo.py) is made from the same text.

// logoLetters is each letter, row by row. Rows of a letter are the same
// width, and every letter has logoHeight rows.
var logoLetters = [][]string{
	{ // T
		"████████╗",
		"╚══██╔══╝",
		"   ██║   ",
		"   ██║   ",
		"   ██║   ",
		"   ╚═╝   ",
	},
	{ // U
		"██╗   ██╗",
		"██║   ██║",
		"██║   ██║",
		"██║   ██║",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	{ // T
		"████████╗",
		"╚══██╔══╝",
		"   ██║   ",
		"   ██║   ",
		"   ██║   ",
		"   ╚═╝   ",
	},
	{ // O
		" ██████╗ ",
		"██╔═══██╗",
		"██║   ██║",
		"██║   ██║",
		"╚██████╔╝",
		" ╚═════╝ ",
	},
	{ // R
		"██████╗ ",
		"██╔══██╗",
		"██████╔╝",
		"██╔══██╗",
		"██║  ██║",
		"╚═╝  ╚═╝",
	},
}

const logoHeight = 6

// logoWidth is how many cells the logo takes across.
func logoWidth() int {
	w := 0
	for _, l := range logoLetters {
		w += lipgloss.Width(l[0])
	}
	return w
}

// logo is the logo's rows, each letter in its color of mana.
func logo() []string {
	colors := []lipgloss.Color{theme.ManaW, theme.ManaU, theme.ManaB, theme.ManaR, theme.ManaG}
	rows := make([]string, logoHeight)
	for i, letter := range logoLetters {
		style := lipgloss.NewStyle().Foreground(colors[i%len(colors)]).Bold(true)
		for r := range rows {
			rows[r] += style.Render(letter[r])
		}
	}
	return rows
}

// logoText is the logo without color, as plain text.
func logoText() string {
	rows := make([]string, logoHeight)
	for _, letter := range logoLetters {
		for r := range rows {
			rows[r] += letter[r]
		}
	}
	return strings.Join(rows, "\n")
}
