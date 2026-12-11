package packaged

import (
	"strings"
	"testing"
)

func by(t *testing.T, name string) {
	t.Helper()
	was := By
	By = name
	t.Cleanup(func() { By = was })
}

func TestAReleaseBinaryIsntPackaged(t *testing.T) {
	by(t, "")
	if Is() || Name() != "" {
		t.Errorf("an unset By says packaged=%v name=%q", Is(), Name())
	}
}

func TestEachKnownManagerNamesItsOwnCommands(t *testing.T) {
	for _, c := range []struct{ by, name, upgrade, remove string }{
		{"homebrew", "Homebrew", "brew upgrade ttr", "brew uninstall ttr"},
		{"aur", "the AUR", "yay -Syu", "pacman -R ttr"},
	} {
		by(t, c.by)
		if !Is() || Name() != c.name {
			t.Errorf("%s: packaged=%v name=%q", c.by, Is(), Name())
		}
		if !strings.Contains(Upgrade(), c.upgrade) || !strings.Contains(Remove(), c.remove) {
			t.Errorf("%s: upgrade %q, remove %q", c.by, Upgrade(), Remove())
		}
	}
}

func TestAnotherManagerIsNamedAsThePackagerWroteIt(t *testing.T) {
	by(t, "Nix")
	if Name() != "Nix" || Upgrade() != "your package manager" {
		t.Errorf("name %q, upgrade %q", Name(), Upgrade())
	}
}
