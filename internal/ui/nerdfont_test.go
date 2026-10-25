package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestANerdFontIsFoundByItsFileName(t *testing.T) {
	dir := t.TempDir()
	if nerdFontIn([]string{dir, filepath.Join(dir, "missing")}) {
		t.Error("found a Nerd Font in an empty folder")
	}
	os.WriteFile(filepath.Join(dir, "Menlo.ttc"), nil, 0644)
	if nerdFontIn([]string{dir}) {
		t.Error("took Menlo for a Nerd Font")
	}
	for _, name := range []string{"JetBrainsMonoNerdFont-Regular.ttf", "Hack Nerd Font Complete.ttf", "Iosevka-Nerd-Font-Complete.ttf"} {
		sub := t.TempDir()
		os.MkdirAll(filepath.Join(sub, "fonts"), 0755)
		os.WriteFile(filepath.Join(sub, "fonts", name), nil, 0644)
		if !nerdFontIn([]string{filepath.Join(dir, "missing"), sub}) {
			t.Errorf("didn't find %s", name)
		}
	}
}
