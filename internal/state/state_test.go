package state

import (
	"os"
	"path/filepath"
	"testing"
)

func ownState(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	return filepath.Join(dir, "ttr")
}

func TestSaveThenLoadGivesItBack(t *testing.T) {
	ownState(t)
	in := map[string]string{"sol ring": "abc"}
	if err := Save(in, Printings); err != nil {
		t.Fatal(err)
	}
	var out map[string]string
	if !Load(&out, Printings) || out["sol ring"] != "abc" {
		t.Fatalf("read back %v", out)
	}
}

func TestAMissingOrBrokenFileReadsAsNothing(t *testing.T) {
	dir := ownState(t)
	out := []string{"kept"}
	if Load(&out, Queries) || len(out) != 1 {
		t.Fatalf("a missing file read as %v", out)
	}
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, Queries), []byte("{not json"), 0644)
	if Load(&out, Queries) || out[0] != "kept" {
		t.Fatalf("a broken file read as %v", out)
	}
}

func TestAnOldNameIsReadAndGoesOnTheNextSave(t *testing.T) {
	dir := ownState(t)
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, TagLists), []byte(`["elves"]`), 0644)

	var got []string
	if !Load(&got, GlobalTags, TagLists) || len(got) != 1 || got[0] != "elves" {
		t.Fatalf("the old file read as %v", got)
	}
	if err := Save(got, GlobalTags, TagLists); err != nil {
		t.Fatal(err)
	}
	if Exists(TagLists) || !Exists(GlobalTags) {
		t.Fatal("after a save the new file should be there and the old one gone")
	}
}

func TestTheNewNameWinsOverTheOld(t *testing.T) {
	dir := ownState(t)
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, TagLists), []byte(`["old"]`), 0644)
	os.WriteFile(filepath.Join(dir, GlobalTags), []byte(`["new"]`), 0644)
	var got []string
	if !Load(&got, GlobalTags, TagLists) || got[0] != "new" {
		t.Fatalf("read %v", got)
	}
}

func TestSaveLeavesNoTemporaryFiles(t *testing.T) {
	dir := ownState(t)
	for i := 0; i < 3; i++ {
		if err := Save(i, Refresh); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("the state dir holds %v", names)
	}
}

func TestRemoveOfAMissingFileIsFine(t *testing.T) {
	ownState(t)
	if err := Remove(ShareEditing); err != nil {
		t.Fatal(err)
	}
}
