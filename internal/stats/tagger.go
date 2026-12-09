package stats

import (
	"sort"
	"strings"

	"ttr/internal/deck"
	"ttr/internal/tagger"
	"ttr/internal/theme"
)

// The Scryfall Tagger group: what Tagger says the cards do, apart from the
// deck's own tags, which a few hundred of Tagger's would bury.
//
// Tagger's tags are a family tree, so the group is drawn as one: the tags
// at the top first, each counting every card that has it or anything under
// it — removal counts the artifact removal and the enchantment removal —
// and a tag opened (enter) shows its children beneath it, indented, each
// with its own bar. A tag can have more than one parent, so a row is named
// by its path from the top, not by its tag alone: removal-artifact under
// removal and under artifact-matters are two rows.

// TaggerGroup is the group's title.
const TaggerGroup = "Scryfall Tagger"

// pathSep joins the tags of a path. Tag names are slugs and have no slash.
const pathSep = "/"

// taggerRows is the tree of tags the cards in rowSource have, the roots and
// whatever open has opened, each level by how many of the counted cards it
// holds, and the untagged remainder last. A tag none of the counted cards
// has is left out — the tree is long, and the narrowing would leave it full
// of zeros — unless keep has it or a tag under it: a row in the filter has
// to stay, or the filter couldn't be taken off it.
//
// flat lists the smallest tags instead: the ones Tagger gave the cards
// themselves, not the families above them, in one level. See flatTaggerRows.
//
// filter, when set, is every tag at any depth whose name has it in, flat.
func taggerRows(rowSource, counted []deck.Card, open, keep map[string]bool, flat bool, filter string) []Row {
	tg := tagger.Current()
	if tg == nil {
		return nil
	}
	base := map[int]int{}
	tagged := false
	for _, e := range rowSource {
		for t := range tg.Closure(e.Card.OracleID) {
			base[t] += copies(e)
			tagged = true
		}
	}
	if !tagged {
		return nil
	}
	count := map[int]int{}
	untagged := 0
	for _, e := range counted {
		closure := tg.Closure(e.Card.OracleID)
		for t := range closure {
			count[t] += copies(e)
		}
		if len(closure) == 0 {
			untagged += copies(e)
		}
	}

	// kept reports whether path is in keep, or leads to a path that is.
	kept := func(path string) bool {
		for k := range keep {
			if k == path || strings.HasPrefix(k, path+pathSep) {
				return true
			}
		}
		return false
	}

	// present is the tags among is that the counted cards have, or that keep
	// holds on to, the most counted first.
	present := func(is []int, parent string) []int {
		var out []int
		for _, i := range is {
			if base[i] > 0 && (count[i] > 0 || kept(join(parent, tg.Tags[i].Label))) {
				out = append(out, i)
			}
		}
		sort.SliceStable(out, func(a, b int) bool {
			if count[out[a]] != count[out[b]] {
				return count[out[a]] > count[out[b]]
			}
			if base[out[a]] != base[out[b]] {
				return base[out[a]] > base[out[b]]
			}
			return tg.Tags[out[a]].Label < tg.Tags[out[b]].Label
		})
		return out
	}

	var rows []Row
	if filter = strings.ToLower(strings.TrimSpace(filter)); filter != "" {
		rows = matchingTaggerRows(tg, base, count, keep, filter)
		if strings.Contains(untaggedLabel, filter) && (untagged > 0 || keep[untaggedLabel]) {
			rows = append(rows, TaggerRow(untaggedLabel))
		}
		return rows
	}
	if flat {
		rows = flatTaggerRows(tg, rowSource, base, count, keep)
	}
	var walk func(tags []int, parent string, depth int)
	walk = func(tags []int, parent string, depth int) {
		for _, t := range present(tags, parent) {
			path := join(parent, tg.Tags[t].Label)
			children := present(tg.Tags[t].Children, path)
			r := taggerRow(path)
			r.Depth, r.Expandable = depth, len(children) > 0
			rows = append(rows, r)
			if open[path] {
				walk(children, path, depth+1)
			}
		}
	}
	if !flat {
		walk(tg.Roots(), "", 0)
	}

	if untagged > 0 || keep[untaggedLabel] {
		rows = append(rows, TaggerRow(untaggedLabel))
	}
	return rows
}

// flatTaggerRows is the smallest tags: every tag Tagger gave a card of
// rowSource itself — not "a tag with nothing under it", or a card tagged
// with a family's own tag would drop out — the most counted first. A row's
// path is its tag alone, which for a tag at the top is its path in the tree
// too. A tag deeper down that's in the filter (keep) keeps its tree path,
// so its row is the filter's and can be taken off; and, as in the tree, a
// tag the counted cards have lost goes unless the filter holds it.
func flatTaggerRows(tg *tagger.Data, rowSource []deck.Card, base, count map[int]int, keep map[string]bool) []Row {
	keptPath := map[string]string{}
	for k := range keep {
		keptPath[k[strings.LastIndex(k, pathSep)+1:]] = k
	}
	own := map[int]bool{}
	for _, e := range rowSource {
		for _, t := range tg.Cards[e.Card.OracleID] {
			own[t] = true
		}
	}
	var tags []int
	for t := range own {
		_, kept := keptPath[tg.Tags[t].Label]
		if base[t] > 0 && (count[t] > 0 || kept) {
			tags = append(tags, t)
		}
	}
	sort.Slice(tags, func(a, b int) bool {
		if count[tags[a]] != count[tags[b]] {
			return count[tags[a]] > count[tags[b]]
		}
		if base[tags[a]] != base[tags[b]] {
			return base[tags[a]] > base[tags[b]]
		}
		return tg.Tags[tags[a]].Label < tg.Tags[tags[b]].Label
	})
	rows := make([]Row, 0, len(tags))
	for _, t := range tags {
		path := tg.Tags[t].Label
		if p, ok := keptPath[path]; ok {
			path = p
		}
		rows = append(rows, taggerRow(path))
	}
	return rows
}

// matchingTaggerRows is every tag the cards have, at any depth, whose name
// has filter in: the most counted first, by its tag alone (or its path in
// the filter, as flatTaggerRows does).
func matchingTaggerRows(tg *tagger.Data, base, count map[int]int, keep map[string]bool, filter string) []Row {
	keptPath := map[string]string{}
	for k := range keep {
		keptPath[k[strings.LastIndex(k, pathSep)+1:]] = k
	}
	var tags []int
	for t := range base {
		label := tg.Tags[t].Label
		_, kept := keptPath[label]
		if base[t] > 0 && (count[t] > 0 || kept) && strings.Contains(strings.ToLower(label), filter) {
			tags = append(tags, t)
		}
	}
	sort.Slice(tags, func(a, b int) bool {
		if count[tags[a]] != count[tags[b]] {
			return count[tags[a]] > count[tags[b]]
		}
		if base[tags[a]] != base[tags[b]] {
			return base[tags[a]] > base[tags[b]]
		}
		return tg.Tags[tags[a]].Label < tg.Tags[tags[b]].Label
	})
	rows := make([]Row, 0, len(tags))
	for _, t := range tags {
		path := tg.Tags[t].Label
		if p, ok := keptPath[path]; ok {
			path = p
		}
		rows = append(rows, taggerRow(path))
	}
	return rows
}

// join is a tag's path under its parent's.
func join(parent, label string) string {
	if parent == "" {
		return label
	}
	return parent + pathSep + label
}

// TaggerRow is the row for a path of tags, whether or not it's on show: a
// statistics filter restored from the last session names its rows this
// way, and the tags may not even be in yet. It asks for them as it matches.
func TaggerRow(path string) Row {
	if path == untaggedLabel {
		return Row{
			Group: TaggerGroup, Label: untaggedLabel, Path: untaggedLabel, Color: theme.TextDim,
			Match: func(ci deck.Card) bool { return !tagger.Current().Tagged(ci.Card.OracleID) },
		}
	}
	return taggerRow(path)
}

func taggerRow(path string) Row {
	label := path[strings.LastIndex(path, pathSep)+1:]
	return Row{
		Group: TaggerGroup, Label: label, Path: path, Color: theme.Info,
		Match: func(ci deck.Card) bool {
			tg := tagger.Current()
			t, ok := tg.Find(label)
			return ok && tg.Has(ci.Card.OracleID, t)
		},
	}
}
