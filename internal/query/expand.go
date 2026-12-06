package query

import (
	"slices"
	"strings"
	"unicode"
)

// Expand writes each ctag: in a query out as the filter the computed tag
// keeps, in parentheses, so a search — which has no list, and so no card to
// ask the ui about — can use it: ctag:ramp t:creature becomes
// (otag:ramp -o:treasure) t:creature, and -ctag:ramp -( … ). The filter's
// own ctag: words are written out too.
//
// filter gives a computed tag's / text by name (lowercased), and false when
// there's no such tag or it can't be written as text. Those words, and a
// tag that reaches itself, are left out of the query; left names them.
func Expand(s string, filter func(name string) (string, bool)) (out string, left []string) {
	return expand(s, filter, nil)
}

func expand(s string, filter func(string) (string, bool), seen []string) (string, []string) {
	var b strings.Builder
	var left []string
	last := 0
	for _, w := range wordSpans(s) {
		key, op, val, ok := splitTerm(w.text)
		if !ok || key != "ctag" || (op != opColon && op != opEq) || val == "" {
			continue
		}
		b.WriteString(s[last:w.start])
		last = w.end
		text, found := filter(val)
		if !found || slices.Contains(seen, val) {
			left = append(left, val)
			continue
		}
		inner, l := expand(text, filter, append(slices.Clip(seen), val))
		left = append(left, l...)
		if strings.TrimSpace(inner) == "" {
			left = append(left, val)
			continue
		}
		if w.neg {
			b.WriteString("-")
		}
		b.WriteString("(" + strings.TrimSpace(inner) + ")")
	}
	b.WriteString(s[last:])
	return b.String(), left
}

// span is a word of a query where it stands in the text: start and end are
// byte offsets, start at its minus if it has one. text is the word as
// tokenize reads it: lowercased, its quotes removed.
type span struct {
	start, end int
	text       string
	neg        bool
}

// wordSpans finds the words of a query as tokenize does, keeping where each
// one is, so a word can be replaced and the rest left as typed.
func wordSpans(s string) []span {
	var out []span
	i := 0
	for i < len(s) {
		r, n := nextAt(s, i)
		switch {
		case unicode.IsSpace(r), r == '(', r == ')':
			i += n
			continue
		}
		start := i
		neg := false
		if r == '-' && i+1 < len(s) {
			if r2, _ := nextAt(s, i+1); !unicode.IsSpace(r2) {
				neg = true
				i++
				if r2 == '(' {
					// -( … ): the minus is the group's.
					i++
					continue
				}
			}
		}
		var b strings.Builder
		inQuote := false
		for i < len(s) {
			r, n := nextAt(s, i)
			if r == '"' {
				inQuote = !inQuote
				i += n
				continue
			}
			if !inQuote && (unicode.IsSpace(r) || r == '(' || r == ')') {
				break
			}
			b.WriteRune(r)
			i += n
		}
		if w := strings.ToLower(b.String()); w != "" {
			out = append(out, span{start: start, end: i, text: w, neg: neg})
		}
	}
	return out
}

// nextAt is the rune at byte offset i.
func nextAt(s string, i int) (rune, int) {
	for _, r := range s[i:] {
		return r, len(string(r))
	}
	return 0, 0
}
