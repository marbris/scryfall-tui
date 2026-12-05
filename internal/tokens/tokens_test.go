package tokens

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ttr/internal/mtg"
)

func tok(name, p, t string, colors []string, kw ...string) Token {
	return Token{Card: mtg.Card{Name: name, Power: p, Toughness: t, Colors: colors, Keywords: kw, TypeLine: "Token Creature — " + name}}
}

func TestLabelsSayOnlyWhatTellsTokensApart(t *testing.T) {
	treasure := Token{Card: mtg.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}, MadeBy: []string{"Dockside Extortionist"}}
	l := New([]Token{
		treasure,
		tok("Soldier", "1", "1", []string{"W"}),
		tok("Soldier", "1", "1", []string{"R"}),
		tok("Soldier", "2", "2", []string{"W"}),
		tok("Soldier", "1", "1", []string{"W"}, "Lifelink"),
		tok("Soldier", "1", "1", []string{"W"}),
	})
	want := []string{"Treasure", "Soldier 1/1 W", "Soldier 1/1 R", "Soldier 2/2", "Soldier 1/1 W lifelink", "Soldier 1/1 W 2"}
	for i, w := range want {
		if got := l.Label(i); got != w {
			t.Errorf("label %d is %q, want %q", i, got, w)
		}
	}
	seen := map[string]bool{}
	for i := range l.Tokens {
		if seen[strings.ToLower(l.Label(i))] {
			t.Errorf("%q twice", l.Label(i))
		}
		seen[strings.ToLower(l.Label(i))] = true
	}
}

func TestFindSettlesOnOneTokenOrSaysHowManyFit(t *testing.T) {
	l := New([]Token{
		{Card: mtg.Card{Name: "Treasure"}},
		tok("Soldier", "1", "1", []string{"W"}),
		tok("Soldier", "2", "2", []string{"W"}),
		{Card: mtg.Card{Name: "Food"}},
	})
	if i, _, ok := l.Find("treasure"); !ok || l.Label(i) != "Treasure" {
		t.Error("an exact name didn't find its token")
	}
	if i, _, ok := l.Find("tre"); !ok || l.Label(i) != "Treasure" {
		t.Error("the only label starting so didn't find its token")
	}
	if _, n, ok := l.Find("soldier"); ok || n != 2 {
		t.Errorf("two Soldiers: ok %v, %d fit", ok, n)
	}
	if i, _, ok := l.Find("Soldier 2/2"); !ok || l.Tokens[i].Card.Power != "2" {
		t.Error("a label didn't find its token")
	}
	if _, n, ok := l.Find("zzz"); ok || n != 0 {
		t.Error("nothing should fit zzz")
	}
}

func TestStartingPutsTheDecksTokensFirst(t *testing.T) {
	l := New([]Token{
		{Card: mtg.Card{Name: "Food"}},
		{Card: mtg.Card{Name: "Fish"}, MadeBy: []string{"Lórien Revealed"}},
		{Card: mtg.Card{Name: "Faerie"}},
	})
	made := l.MadeBy([]string{"lórien revealed"})
	got := l.Starting("f", made)
	if len(got) != 3 || l.Label(got[0]) != "Fish" || l.Label(got[1]) != "Faerie" {
		t.Errorf("order %v", got)
	}
}

func TestRefreshFollowsPagesAndKeepsTheList(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("page") == "2" {
			json.NewEncoder(w).Encode(map[string]any{"data": []any{
				map[string]any{"name": "Treasure", "type_line": "Token Artifact — Treasure",
					"all_parts": []any{map[string]any{"component": "token", "name": "Treasure"},
						map[string]any{"component": "combo_piece", "name": "Smothering Tithe"}}},
			}})
			return
		}
		if !strings.Contains(r.URL.Query().Get("q"), "t:token") {
			t.Errorf("query %q", r.URL.Query().Get("q"))
		}
		json.NewEncoder(w).Encode(map[string]any{"has_more": true, "next_page": srv.URL + "/?page=2",
			"data": []any{map[string]any{"name": "Food", "type_line": "Token Artifact — Food"}}})
	}))
	defer srv.Close()
	old := SearchURL
	SearchURL = srv.URL + "/"
	t.Cleanup(func() { SearchURL = old })

	l, err := Refresh()
	if err != nil || len(l.Tokens) != 2 {
		t.Fatalf("err %v, %d tokens", err, len(l.Tokens))
	}
	if got := l.MadeBy([]string{"Smothering Tithe"}); len(got) != 1 || l.Label(got[0]) != "Treasure" {
		t.Errorf("Smothering Tithe makes %v", got)
	}
	kept, fresh, ok := Kept()
	if !ok || !fresh || len(kept.Tokens) != 2 {
		t.Error("the list wasn't kept")
	}
}
