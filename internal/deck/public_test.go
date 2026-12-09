package deck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cloneOf is what somebody reading the public repository gets.
func cloneOf(t *testing.T, remote string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "reader")
	if out, err := exec.Command("git", "clone", "-q", "-b", DefaultBranch, remote, dir).CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v %s", err, out)
	}
	return dir
}

func exists(dir, rel string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	return err == nil
}

func TestPublishMirrorsThePublicDecksAlone(t *testing.T) {
	if !GitAvailable() {
		t.Skip("no git")
	}
	isolate(t)
	seed(t, "doran/doran", "name: Doran\n\n[mainboard]\n1 Sol Ring\n")
	seed(t, "doran/doran-considering", "name: Doran (considering)\n\n[mainboard]\n1 Forest\n")
	seed(t, "belakor", "name: Belakor\n\n[mainboard]\n1 Sol Ring\n")
	seed(t, "secret/plan", "name: Plan\n\n[mainboard]\n1 Island\n")
	writeFile(filepath.Join(Dir(), "doran", "primer.md"), "# Doran\n")
	writeFile(filepath.Join(Dir(), "belakor.md"), "Hit hard.\n")
	if err := RecordPrimer("doran/primer.md", "primer"); err != nil {
		t.Fatal(err)
	}

	remote := bareRemote(t)
	if err := ConnectPublic(remote); err != nil {
		t.Fatal(err)
	}
	if PublicUnit("doran/doran-considering") != "doran" || PublicUnit("belakor") != "belakor" {
		t.Fatal("the public unit isn't the folder, or the top-level list")
	}
	for _, u := range []string{"doran", "belakor"} {
		if err := SetPublic(u, true); err != nil {
			t.Fatal(err)
		}
	}
	if HasUncommittedEdits("doran/doran") || !IsPublic("doran") {
		t.Fatal("the mark isn't kept")
	}

	res, err := Publish()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || res.Decks != 2 {
		t.Errorf("published %+v", res)
	}
	got := cloneOf(t, remote)
	for _, want := range []string{"doran/doran.list", "doran/doran-considering.list", "doran/primer.md", "belakor/belakor.list", "belakor/belakor.md", "README.md"} {
		if !exists(got, want) {
			t.Errorf("%s isn't published", want)
		}
	}
	if exists(got, "secret") || exists(got, "public.json") {
		t.Error("a private deck, or the mark, was published")
	}
	readme, _ := os.ReadFile(filepath.Join(got, "README.md"))
	if !strings.Contains(string(readme), "[Doran](doran/)") || !strings.Contains(string(readme), "[Belakor](belakor/)") {
		t.Errorf("the README:\n%s", readme)
	}

	// Again with nothing new: nothing to push.
	if res, err := Publish(); err != nil || res.Changed {
		t.Errorf("a second publish: %+v %v", res, err)
	}

	// Private again: it leaves the public repository.
	if err := SetPublic("belakor", false); err != nil {
		t.Fatal(err)
	}
	if _, err := Publish(); err != nil {
		t.Fatal(err)
	}
	got = cloneOf(t, remote)
	if exists(got, "belakor") || !exists(got, "doran/doran.list") {
		t.Error("making belakor private didn't take it out alone")
	}
}

func TestAMovedPublicFolderStaysPublic(t *testing.T) {
	if !GitAvailable() {
		t.Skip("no git")
	}
	isolate(t)
	seed(t, "doran/doran", "name: Doran\n\n[mainboard]\n1 Sol Ring\n")
	SaveVersioned("doran/doran", mustRead(t, "doran/doran"))
	SetPublic("doran", true)
	if err := MoveFolder("doran", "golgari"); err != nil {
		t.Fatal(err)
	}
	if err := RenamePublic("doran", "golgari"); err != nil {
		t.Fatal(err)
	}
	if IsPublic("doran") || !IsPublic("golgari") {
		t.Errorf("public: %v", PublicDecks())
	}
}

func mustRead(t *testing.T, slug string) *File {
	t.Helper()
	d, err := Read(slug)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestAFoldersMainListIsTheOneNamedAfterIt(t *testing.T) {
	isolate(t)
	seed(t, "ghen/ghen-reanimator-development", "name: Dev\n")
	seed(t, "ghen/ghen-reanimator", "name: Ghen Reanimator\n")
	seed(t, "ghen/ghen-reanimator-development-considering", "name: Cons\n")
	if got := MainList("ghen"); got != "ghen/ghen-reanimator" {
		t.Errorf("main list %q, want the shortest", got)
	}
	seed(t, "ghen/ghen", "name: Ghen\n")
	if got := MainList("ghen"); got != "ghen/ghen" {
		t.Errorf("main list %q, want the one named after the folder", got)
	}
	if got := MainListName("ghen"); got != "Ghen" {
		t.Errorf("name %q", got)
	}
}
