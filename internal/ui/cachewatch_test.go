package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ttr/internal/paths"
)

// settingsValue is what the settings show on the row with this label.
func settingsValue(t *testing.T, v *settingsView, label string) string {
	t.Helper()
	for _, r := range v.rows {
		if strings.HasPrefix(r.label, label) {
			return r.value
		}
	}
	t.Fatalf("no %q row", label)
	return ""
}

func TestTheSettingsCountPicturesAsGxKeepsThem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	m := withCards(sized(160, 40), "d", deckSample(), sortArrival)
	m, v := settingsPanel(t, m)
	if got := settingsValue(t, v, "card pictures"); got != "0 B" {
		t.Fatalf("card pictures start at %q, want 0 B", got)
	}
	keep := func(name string, size int) {
		dir := filepath.Join(paths.Cache(), "images")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, size), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// gx keeps a picture: the settings count it when the picture arrives.
	keep("a.crop.jpg", 2048)
	next, cmd := m.Update(pictureMsg{key: "a"})
	m = next.(Model)
	if got := settingsValue(t, v, "card pictures"); got != "2 KB" {
		t.Errorf("after a picture came, card pictures show %q, want 2 KB", got)
	}
	if cmd != nil {
		if _, ok := cmd().(cacheWalkMsg); ok {
			t.Error("the first picture waited for a walk it didn't need")
		}
	}

	// gX brings the next one at once: it is counted at the end of the gap,
	// not lost.
	keep("b.crop.jpg", 2048)
	next, cmd = m.Update(pictureMsg{key: "b"})
	m = next.(Model)
	if got := settingsValue(t, v, "card pictures"); got != "2 KB" {
		t.Errorf("a picture inside the gap was counted at once (%q): every picture would walk the cache", got)
	}
	if cmd == nil {
		t.Fatal("a picture inside the gap asked for no later walk")
	}
	if !m.cacheWalkDue {
		t.Error("no walk is due after a picture inside the gap")
	}
	next, _ = m.Update(cacheWalkMsg{})
	m = next.(Model)
	if got := settingsValue(t, v, "card pictures"); got != "4 KB" {
		t.Errorf("at the end of the gap, card pictures show %q, want 4 KB", got)
	}
	if !strings.Contains(stripANSI(m.View()), "4 KB") {
		t.Error("the panel doesn't draw the new size")
	}
}

func TestWithoutSettingsOpenNothingWalksTheCache(t *testing.T) {
	m := withCards(sized(160, 40), "d", deckSample(), sortArrival)
	next, _ := m.Update(pictureMsg{key: "a"})
	if m = next.(Model); !m.cacheWalkAt.IsZero() || m.cacheWalkDue {
		t.Error("a picture walked the cache with no settings on screen")
	}
}
