package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"ttr/internal/deck"
)

// The primer: Markdown on how to play a deck, drawn in the decks panel's
// information (plan 2026-12-09-public-decks-primer-and-small-items, phase 2).

func plainLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimRight(stripANSI(l), " ")
	}
	return out
}

func TestMarkdownIsDrawnToTheWidth(t *testing.T) {
	src := "# How to play\n\nRamp **early**, then cast *the big one* with `{G}` mana — see [the guide](https://example.com) and [[Sol Ring]].\n\n" +
		"- ramp first\n  and keep going\n- then:\n  1. draw\n  2. win\n\n> a quote\n\n---\n\n```\nfor i in 1..3\n```\n\nantidisestablishmentarianismically\n"
	width := 20
	lines := renderMarkdown(src, width)
	plain := plainLines(lines)
	text := strings.Join(plain, "\n")
	for i, l := range lines {
		if w := textWidth(stripANSI(l)); w > width {
			t.Errorf("line %d is %d wide: %q", i, w, stripANSI(l))
		}
		if strings.Contains(stripANSI(l), "…") {
			t.Errorf("line %d ends in an ellipsis: %q", i, stripANSI(l))
		}
	}
	for _, want := range []string{"How to play", "Ramp early, then", "the guide and Sol", "Ring.", "• ramp first and", "  keep going", "• then:", "  1. draw", "  2. win", "│ a quote", "────", "  for i in 1..3"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q isn't drawn:\n%s", want, text)
		}
	}
	for _, gone := range []string{"**", "](", "https://", "[[", "`", "```", "# "} {
		if strings.Contains(text, gone) {
			t.Errorf("%q is left in:\n%s", gone, text)
		}
	}
	// A word wider than the line is broken, not cut.
	if !strings.Contains(strings.ReplaceAll(text, "\n", ""), "antidisestablishmentarianismically") {
		t.Errorf("the long word lost letters:\n%s", text)
	}
}

func TestMarkdownStylesItsRuns(t *testing.T) {
	segs := inlineMarkdown("plain **bold *both*** _it_ `code` \\*not\\*", plainStyle())
	var got []string
	for _, s := range segs {
		got = append(got, s.text)
	}
	if strings.Join(got, "|") != "plain |bold |both| |it| |code| *not*" {
		t.Errorf("runs %q", strings.Join(got, "|"))
	}
	if !segs[1].style.GetBold() || !segs[2].style.GetBold() || !segs[2].style.GetItalic() || segs[4].style.GetBold() || !segs[4].style.GetItalic() {
		t.Error("bold and italic aren't where they should be")
	}
}

// primedDecks is a folder with a list and a primer, and a top-level list
// without one.
func primedDecks(t *testing.T) {
	t.Helper()
	seedDeck(t, "doran/doran", "name: Doran\n\n[mainboard]\n1 Sol Ring\n")
	seedDeck(t, "doran/doran-considering", "name: Doran (considering)\n\n[mainboard]\n1 Forest\n")
	seedDeck(t, "belakor", "name: Belakor\n\n[mainboard]\n1 Sol Ring\n")
	if err := os.WriteFile(filepath.Join(deck.Dir(), "doran", "primer.md"), []byte("# How to play\n\nRamp, then **win** with toughness.\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestADecksPrimerShowsUnderItsFacts(t *testing.T) {
	isolate(t)
	primedDecks(t)
	m := drive(sized(160, 40), "space", "d")
	l := m.ws.current().top().(*deckList)
	l.expanded["doran"] = true
	l.refresh()
	cursorOnSlug(t, l, entryLocal, "doran/doran-considering")
	info := strings.Join(plainLines(l.info(50)), "\n")
	for _, want := range []string{"Doran (considering)", "local · 1 card", "in doran", "How to play", "Ramp, then win with toughness."} {
		if !strings.Contains(info, want) {
			t.Errorf("%q isn't in the information:\n%s", want, info)
		}
	}
	for _, gone := range []string{"enter: open", "gv: versions", "t: pin", "enter: look"} {
		if strings.Contains(info, gone) {
			t.Errorf("the key hint %q is still in the information:\n%s", gone, info)
		}
	}
	if keys := fmt.Sprint(l.keys()); !strings.Contains(keys, "m edit the primer") || !strings.Contains(keys, "t pin to global tags") {
		t.Errorf("the keys don't offer the primer and the pin: %s", keys)
	}
	// The folder shows it too.
	cursorOnSlug(t, l, entryFolder, "doran")
	if info := strings.Join(plainLines(l.info(50)), "\n"); !strings.Contains(info, "How to play") || !strings.Contains(info, "folder · 2 decks") {
		t.Errorf("the folder's information:\n%s", info)
	}
	// A top-level list has none, and m offers to write one beside it.
	cursorOnSlug(t, l, entryLocal, "belakor")
	if info := strings.Join(plainLines(l.info(50)), "\n"); strings.Contains(info, "How to play") {
		t.Errorf("belakor shows doran's primer:\n%s", info)
	}
	if keys := fmt.Sprint(l.keys()); !strings.Contains(keys, "m write a primer") {
		t.Errorf("m isn't offered on a list without a primer: %s", keys)
	}
	if rel, _, ok := l.primerTarget(); !ok || rel != "belakor.md" {
		t.Errorf("m would write %q", rel)
	}
	// With ? on, the decks panel's hints show m; the info has no keys.
	if view := stripANSI(drive(m, "?").View()); !strings.Contains(view, "m write a primer") {
		t.Errorf("? doesn't show m:\n%s", view)
	}
}

func TestMOpensThePrimerInTheEditor(t *testing.T) {
	isolate(t)
	primedDecks(t)
	m := drive(sized(160, 40), "space", "d")
	l := m.ws.current().top().(*deckList)
	cursorOnSlug(t, l, entryLocal, "belakor")
	if _, cmd := press(m, "m"); cmd == nil {
		t.Fatal("m did nothing")
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "nvim -u NONE")
	if args := primerEditor("/x/belakor.md").Args; strings.Join(args, " ") != "nvim -u NONE /x/belakor.md" {
		t.Errorf("the editor runs %v", args)
	}
	t.Setenv("VISUAL", "code -w")
	if args := primerEditor("f.md").Args; strings.Join(args, " ") != "code -w f.md" {
		t.Errorf("VISUAL doesn't win: %v", args)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if args := primerEditor("f.md").Args; strings.Join(args, " ") != "vi f.md" {
		t.Errorf("without an editor: %v", args)
	}
}

func TestAPrimerIsCommittedAndAnEmptyOneRemoved(t *testing.T) {
	isolate(t)
	primedDecks(t)
	file := deck.PrimerPath("belakor.md")
	os.WriteFile(file, []byte("Hit hard.\n"), 0644)
	if err := deck.RecordPrimer("belakor.md", "Primer for Belakor"); err != nil {
		t.Fatal(err)
	}
	if deck.PrimerOf("belakor") != "belakor.md" {
		t.Error("the top-level list doesn't find its primer")
	}
	os.WriteFile(file, []byte("  \n"), 0644)
	if err := deck.RecordPrimer("belakor.md", "Primer for Belakor"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Error("an emptied primer is still there")
	}
}

func plainStyle() lipgloss.Style { return lipgloss.NewStyle() }
