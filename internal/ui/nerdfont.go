package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// The commander's star.
//
// Unicode's stars aren't in the usual coding fonts, so the terminal borrows
// one from a fallback font, at about half the size of ● ◆ ▲ beside it. Nerd
// Font's star (Font Awesome's, U+F005) is as big as they are, but without a
// font that has it the terminal draws an empty box. A terminal can't be
// asked which font it draws with, but it falls back on any installed font
// that has a character, so a Nerd Font installed anywhere is enough.

const (
	nerdStar  = ""
	plainStar = "★"
)

// nerdFont reports whether a font with Nerd Font's icons is installed. It
// is looked for once, and New starts the looking so the first frame needn't
// wait for it. A variable, so the tests can decide.
var nerdFont = sync.OnceValue(detectNerdFont)

// commanderStar is the marker in front of the commander's row.
func commanderStar() string {
	if nerdFont() {
		return nerdStar
	}
	return plainStar
}

// detectNerdFont asks fontconfig (Linux, and macOS with it installed) for a
// font with the star, and failing that looks for a Nerd Font by file name
// where macOS and Windows keep fonts. ~30 ms.
func detectNerdFont() bool {
	if out, err := exec.Command("fc-list", ":charset=f005", "family").Output(); err == nil {
		return strings.TrimSpace(string(out)) != ""
	}
	return nerdFontIn(fontDirs())
}

// fontDirs is where fonts are installed, when there is no fontconfig.
func fontDirs() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{filepath.Join(home, "Library", "Fonts"), "/Library/Fonts"}
	case "windows":
		return []string{
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
			filepath.Join(os.Getenv("WINDIR"), "Fonts"),
		}
	}
	return []string{filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"), "/usr/share/fonts"}
}

// nerdFontIn reports whether any of the directories holds a Nerd Font, by
// its file name: "JetBrainsMonoNerdFont-Regular.ttf", "Hack Nerd Font
// Complete.ttf", "Iosevka-Nerd-Font-Complete.ttf", in a folder of its own
// or not.
func nerdFontIn(dirs []string) bool {
	for _, dir := range dirs {
		found := false
		filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil // an unreadable folder, or none: nothing in it
			}
			name := strings.ToLower(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(d.Name()))
			if !d.IsDir() && strings.Contains(name, "nerdfont") {
				found = true
				return filepath.SkipAll
			}
			return nil
		})
		if found {
			return true
		}
	}
	return false
}
