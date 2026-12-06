package ui

import (
	"strings"
	"testing"

	"ttr/internal/stats"
)

// searchFor runs a search in a new panel over the cards on disk and files
// its answer.
func searchFor(t *testing.T, m Model, q string) (Model, *panel) {
	t.Helper()
	m, p := typed(m, q)
	m, cmd := press(m, "enter")
	return settle(m, cmd), p
}

func TestCtagInASearchIsWrittenOutAsItsFilter(t *testing.T) {
	isolate(t)
	m := sized(160, 40)
	freshGlobalTags(t)
	withStore(t)
	globalTags.keep(&computedTag{Name: "dorks", Query: "t:creature mv<=1"})
	globalTags.keep(&computedTag{Name: "real dorks", Query: "ctag:dorks o:add"})

	m, p := searchFor(t, m, `ctag:"real dorks"`)
	l := p.cardsView()
	if l == nil || len(l.all) != 1 || l.all[0].Card.Name != "Llanowar Elves" {
		t.Fatalf("ctag: in a search found %v (err %v, notice %q)", l, p.err, m.notice)
	}
	if p.title != `ctag:"real dorks"` || m.history[0] != `ctag:"real dorks"` {
		t.Errorf("the title %q and history %v aren't what was typed", p.title, m.history)
	}
	if m.notice != "" {
		t.Errorf("notice %q", m.notice)
	}

	m, p = searchFor(t, m, "-ctag:dorks t:creature")
	if l := p.cardsView(); l == nil || len(l.all) != 1 || l.all[0].Card.Name != "Dwynen, Gilt-Leaf Daen" {
		t.Errorf("-ctag: in a search found %v", l)
	}
}

func TestASearchSaysWhichCtagsItLeftOut(t *testing.T) {
	isolate(t)
	m := sized(160, 40)
	freshGlobalTags(t)
	withStore(t)
	creatures := stats.Row{Group: "Type", Label: "Creature"}
	globalTags.keep(&computedTag{Name: "picked", Stats: saveClauses(stats.Expr{{Row: creatures}})})

	m, p := searchFor(t, m, "ctag:picked ctag:nosuch t:artifact")
	if l := p.cardsView(); l == nil || len(l.all) != 1 || l.all[0].Card.Name != "Sol Ring" {
		t.Errorf("the rest of the search found %v", l)
	}
	for _, want := range []string{"“ctag:picked” left out: a search can't use statistics categories", "“ctag:nosuch” left out: no such computed tag"} {
		if !strings.Contains(m.notice, want) {
			t.Errorf("notice %q doesn't say %q", m.notice, want)
		}
	}

	asked, note := searchable("ctag:picked")
	if strings.TrimSpace(asked) != "" || note == "" {
		t.Errorf("searchable(ctag:picked) = %q, %q", asked, note)
	}
}

func TestTabCompletesACtagInTheSearchBarAndSaysSo(t *testing.T) {
	isolate(t)
	m := sized(160, 40)
	freshGlobalTags(t)

	// No computed tags: tab changes the target, as the hint says.
	m, p := typed(m, "t:elf ctag:rea")
	if m.canCompleteOtag(p) || strings.Contains(stripANSI(m.View()), "complete the tag") {
		t.Fatal("completing a ctag: is offered with no computed tags")
	}

	globalTags.keep(&computedTag{Name: "real ramp", Query: "otag:ramp"})
	globalTags.keep(&computedTag{Name: "removal", Query: "otag:removal"})
	view := stripANSI(m.View())
	if !m.canCompleteOtag(p) || !strings.Contains(view, "complete the tag") || strings.Contains(view, "another target") {
		t.Fatalf("tab on ctag: isn't offered as completing:\n%s", view)
	}
	m = drive(m, "tab")
	if got := p.search.Value(); got != `t:elf ctag:"real ramp" ` {
		t.Errorf("tab made %q", got)
	}
	if p.kind != KindFind {
		t.Error("tab changed the bar's target while completing")
	}
}
