package ui

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"ttr/internal/theme"
)

// A deck's primer, drawn from its Markdown.
//
// Tutor's own small part of Markdown, enough for a primer: headings,
// paragraphs, lists (nested by indent), quotes, code blocks and rules, and
// inside a line bold, italic, code, links and Moxfield's [[card]] names. It
// wraps to the column, which is often narrow, so a library that lays out
// for a whole terminal would be no help; anything it doesn't know is shown
// as the text it is.

// mdSeg is a run of text in one style.
type mdSeg struct {
	text  string
	style lipgloss.Style
}

var (
	mdHeading = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	mdRule    = regexp.MustCompile(`^\s{0,3}([-*_])(\s*[-*_]){2,}\s*$`)
	mdItem    = regexp.MustCompile(`^(\s*)([-*+]|\d{1,3}[.)])\s+(.*)$`)
	mdQuote   = regexp.MustCompile(`^\s{0,3}>\s?(.*)$`)
	mdFence   = regexp.MustCompile("^\\s{0,3}(```|~~~)")
)

// renderMarkdown is Markdown laid out in lines no wider than width.
func renderMarkdown(src string, width int) []string {
	if width < 4 {
		width = 4
	}
	text := lipgloss.NewStyle().Foreground(theme.Text)
	var out []string
	blank := func() {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
	}

	var para []string // lines of the paragraph being gathered
	var paraLead, paraHang string
	var paraStyle lipgloss.Style
	flush := func() {
		if len(para) == 0 {
			return
		}
		out = append(out, wrapSegs(inlineMarkdown(strings.Join(para, " "), paraStyle), width, paraLead, paraHang)...)
		para = nil
	}
	start := func(lead, hang string, style lipgloss.Style) {
		flush()
		paraLead, paraHang, paraStyle = lead, hang, style
	}

	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	inQuote := false
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		switch {
		case mdFence.MatchString(line):
			flush()
			fence := strings.TrimSpace(line)[:3]
			code := lipgloss.NewStyle().Foreground(theme.Special)
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), fence); i++ {
				for _, l := range hardWrapKeep(strings.ReplaceAll(lines[i], "\t", "    "), width-2) {
					out = append(out, "  "+code.Render(l))
				}
			}
			inQuote = false
			continue
		case strings.TrimSpace(line) == "":
			flush()
			inQuote = false
			blank()
			continue
		}
		if h := mdHeading.FindStringSubmatch(line); h != nil {
			flush()
			blank()
			style := lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
			if len(h[1]) == 1 {
				style = style.Underline(true)
			}
			out = append(out, wrapSegs(inlineMarkdown(h[2], style), width, "", "")...)
			inQuote = false
			continue
		}
		if mdRule.MatchString(line) {
			flush()
			out = append(out, lipgloss.NewStyle().Foreground(theme.TextMuted).Render(strings.Repeat("─", width)))
			inQuote = false
			continue
		}
		if q := mdQuote.FindStringSubmatch(line); q != nil {
			if !inQuote {
				bar := lipgloss.NewStyle().Foreground(theme.TextMuted).Render("│ ")
				start(bar, bar, lipgloss.NewStyle().Foreground(theme.TextMuted).Italic(true))
				inQuote = true
			}
			if strings.TrimSpace(q[1]) != "" {
				para = append(para, q[1])
			}
			continue
		}
		if it := mdItem.FindStringSubmatch(line); it != nil {
			depth := len(strings.ReplaceAll(it[1], "\t", "  ")) / 2
			mark := "• "
			if it[2][0] >= '0' && it[2][0] <= '9' {
				mark = it[2] + " "
			}
			indent := strings.Repeat("  ", depth)
			bullet := lipgloss.NewStyle().Foreground(theme.Accent).Render(mark)
			start(indent+bullet, indent+strings.Repeat(" ", textWidth(mark)), text)
			para = append(para, it[3])
			inQuote = false
			continue
		}
		if len(para) == 0 {
			start("", "", text)
		}
		para = append(para, strings.TrimSpace(line))
	}
	flush()
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// hardWrapKeep breaks a line at width without touching its spaces, for code.
func hardWrapKeep(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	r := []rune(s)
	for len(r) > 0 {
		n := 0
		for n < len(r) && textWidth(string(r[:n+1])) <= width {
			n++
		}
		n = maxInt(n, 1)
		out = append(out, string(r[:n]))
		r = r[n:]
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// inlineMarkdown splits a line into its styled runs: **bold**, *italic*,
// `code`, [links](url), ![pictures](url) and [[card names]], over base.
func inlineMarkdown(s string, base lipgloss.Style) []mdSeg {
	var segs []mdSeg
	bold, italic := false, false
	var cur strings.Builder
	style := func() lipgloss.Style {
		st := base
		if bold {
			st = st.Bold(true)
		}
		if italic {
			st = st.Italic(true)
		}
		return st
	}
	emit := func() {
		if cur.Len() > 0 {
			segs = append(segs, mdSeg{cur.String(), style()})
			cur.Reset()
		}
	}
	link := lipgloss.NewStyle().Foreground(theme.Info).Underline(true)
	card := lipgloss.NewStyle().Foreground(theme.Info).Bold(true)
	code := lipgloss.NewStyle().Foreground(theme.Special)
	for i := 0; i < len(s); {
		rest := s[i:]
		switch {
		case rest[0] == '\\' && len(rest) > 1 && strings.ContainsRune("\\`*_[]()#+-.!>", rune(rest[1])):
			cur.WriteByte(rest[1])
			i += 2
			continue
		case rest[0] == '`':
			if end := strings.IndexByte(rest[1:], '`'); end >= 0 {
				emit()
				segs = append(segs, mdSeg{rest[1 : 1+end], code})
				i += end + 2
				continue
			}
		case strings.HasPrefix(rest, "[["):
			if end := strings.Index(rest, "]]"); end > 2 {
				emit()
				segs = append(segs, mdSeg{rest[2:end], card})
				i += end + 2
				continue
			}
		case strings.HasPrefix(rest, "!["), rest[0] == '[':
			img := rest[0] == '!'
			open := 1
			if img {
				open = 2
			}
			if close := strings.Index(rest, "]("); close > open-1 {
				if end := strings.IndexByte(rest[close:], ')'); end > 0 {
					label := rest[open:close]
					emit()
					if img {
						segs = append(segs, mdSeg{"[" + label + "]", lipgloss.NewStyle().Foreground(theme.TextMuted)})
					} else {
						segs = append(segs, inlineMarkdown(label, link)...)
					}
					i += close + end + 1
					continue
				}
			}
		case strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__"):
			if bold || strings.Contains(rest[2:], rest[:2]) {
				emit()
				bold = !bold
				i += 2
				continue
			}
		case rest[0] == '*' || (rest[0] == '_' && (i == 0 || s[i-1] == ' ')) || (rest[0] == '_' && italic):
			if italic || strings.ContainsRune(rest[1:], rune(rest[0])) {
				emit()
				italic = !italic
				i++
				continue
			}
		}
		cur.WriteByte(rest[0])
		i++
	}
	emit()
	return segs
}

// wrapSegs lays styled runs into lines of width: lead before the first,
// hang before the rest (a list's bullet and the indent under it). A word
// wider than a line is broken, never cut.
func wrapSegs(segs []mdSeg, width int, lead, hang string) []string {
	type word struct {
		parts []mdSeg // a word can change style inside: **bold**ness
		space bool    // a space before it
	}
	var words []word
	space := false
	for _, sg := range segs {
		text := sg.text
		for text != "" {
			if text[0] == ' ' {
				space = true
				text = strings.TrimLeft(text, " ")
				continue
			}
			end := strings.IndexByte(text, ' ')
			if end < 0 {
				end = len(text)
			}
			piece := mdSeg{text[:end], sg.style}
			if len(words) > 0 && !space {
				words[len(words)-1].parts = append(words[len(words)-1].parts, piece)
			} else {
				words = append(words, word{parts: []mdSeg{piece}, space: space})
			}
			space = false
			text = text[end:]
		}
	}
	wordWidth := func(w word) int {
		n := 0
		for _, p := range w.parts {
			n += textWidth(p.text)
		}
		return n
	}

	var out []string
	prefix := lead
	var line strings.Builder
	used := textWidth(stripStyles(prefix))
	empty := true
	newLine := func() {
		out = append(out, prefix+line.String()+strings.Repeat(" ", maxInt(width-used, 0)))
		line.Reset()
		prefix = hang
		used = textWidth(stripStyles(prefix))
		empty = true
	}
	for _, w := range words {
		ww := wordWidth(w)
		if !empty && used+1+ww > width {
			newLine()
		}
		if !empty {
			line.WriteString(" ")
			used++
		}
		for _, p := range w.parts {
			text := p.text
			// Only a word wider than a whole line gets here too wide: it
			// fills the line and carries on under it.
			for textWidth(text) > width-used {
				if width-used <= 0 {
					newLine()
					continue
				}
				r := []rune(text)
				n := 0
				for n < len(r) && textWidth(string(r[:n+1])) <= width-used {
					n++
				}
				n = maxInt(n, 1)
				line.WriteString(p.style.Render(string(r[:n])))
				used += textWidth(string(r[:n]))
				text = string(r[n:])
				empty = false
				newLine()
			}
			if text != "" {
				line.WriteString(p.style.Render(text))
				used += textWidth(text)
				empty = false
			}
		}
	}
	if !empty || len(out) == 0 {
		newLine()
	}
	return out
}
