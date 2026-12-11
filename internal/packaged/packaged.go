// Package packaged says whether a package manager installed this ttr, and
// which. A package build sets it with
//
//	-ldflags "-X ttr/internal/packaged.By=homebrew"
//
// A package manager owns the binary it installed: replacing or deleting it
// behind its back puts the two out of step (and under pacman the file isn't
// the user's to write). So a packaged ttr leaves updating and removing the
// program to the package manager, and says which command does it.
package packaged

import "strings"

// By is the package manager that built this ttr: "homebrew", "aur", or
// another name a packager chose. Empty for a release binary or a build from
// source.
var By string

// Is reports whether a package manager installed this ttr.
func Is() bool { return strings.TrimSpace(By) != "" }

// Name is the package manager as a person says it: "Homebrew", "the AUR".
func Name() string {
	switch key() {
	case "homebrew", "brew":
		return "Homebrew"
	case "aur":
		return "the AUR"
	case "":
		return ""
	}
	return strings.TrimSpace(By)
}

// Upgrade is what updates a packaged ttr.
func Upgrade() string {
	switch key() {
	case "homebrew", "brew":
		return "brew upgrade ttr"
	case "aur":
		return "your AUR helper (yay -Syu) or a rebuild of the ttr package"
	}
	return "your package manager"
}

// Remove is what takes a packaged ttr away.
func Remove() string {
	switch key() {
	case "homebrew", "brew":
		return "brew uninstall ttr"
	case "aur":
		return "sudo pacman -R ttr"
	}
	return "your package manager"
}

func key() string { return strings.ToLower(strings.TrimSpace(By)) }
