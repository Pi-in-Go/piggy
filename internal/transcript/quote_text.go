package transcript

// A person's message's quotes, read from its text (a quote is written as a Markdown blockquote of its own
// paragraph, as the composer's Quote writes it), and quoted Markdown as the plain text a reference shows
// (apps/p4/plugins/transcript/quote-text.ts). A fence right after a quote opens the message's own code, and a code
// span keeps its words verbatim. Positions are UTF-16 code units, as upstream's string indices are.

import (
	"regexp"
	"strings"
	"unicode/utf16"
)

// MessagePart is a message's text in its parts, in order: its own words (with where they start in the text: At), or
// what it quotes (Markdown, without `>`), with its lines as runs of the text.
type MessagePart struct {
	Kind  string // "text" | "quote"
	Text  string
	At    int          // text parts: where the words start in the message's text
	Lines []QuotedLine // quote parts
}

// QuotedLine is a quoted line's words (without its `>`) and where they start in the message's text.
type QuotedLine struct {
	Text string
	At   int
}

// Message part kinds.
const (
	PartText  = "text"
	PartQuote = "quote"
)

var (
	quoteFenceRE  = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	quoteMarkerRE = regexp.MustCompile("^ {0,3}>")
	quoteStripRE  = regexp.MustCompile("^ {0,3}> ?")
)

// utf16Len is the length of s in UTF-16 code units (JavaScript's `length`).
func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// jsSpace reports whether r is whitespace in JavaScript's sense (`\s`, `trim`).
func jsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

func jsTrim(s string) string      { return strings.TrimFunc(s, jsSpace) }
func jsTrimStart(s string) string { return strings.TrimLeftFunc(s, jsSpace) }

// MessageParts is `text` in its parts: each run of lines that start with `>` is a quote; the rest is the message's
// own. A code fence of the message's own (an unquoted line opening with three or more backticks or tildes, also right
// after a quote) keeps everything up to its closing fence as the message's own code, `>` lines included; a fence left
// open runs to the end.
func MessageParts(text string) []MessagePart {
	parts := []MessagePart{}
	var lines []QuotedLine
	start, next := 0, 0
	var quoting *bool
	fence := ""
	closeRun := func() {
		texts := make([]string, len(lines))
		for i, l := range lines {
			texts[i] = l.Text
		}
		whole := strings.Join(texts, "\n")
		joined := jsTrim(whole)
		if quoting != nil && *quoting && joined != "" {
			parts = append(parts, MessagePart{Kind: PartQuote, Text: joined, Lines: lines})
		} else if quoting != nil && !*quoting && joined != "" {
			// The message's own lines are kept as written: the trimmed run starts after its leading whitespace.
			parts = append(parts, MessagePart{
				Kind: PartText, Text: joined,
				At: start + utf16Len(whole) - utf16Len(jsTrimStart(whole)),
			})
		}
		lines = nil
		start = next
	}
	for _, line := range strings.Split(text, "\n") {
		marker := ""
		if m := quoteFenceRE.FindStringSubmatch(line); m != nil {
			marker = m[1]
		}
		if fence == "" && marker != "" {
			fence = marker
		} else if fence != "" && marker != "" && fenceCloses(marker, fence, line) {
			fence = ""
		}
		quoted := fence == "" && marker == "" && quoteMarkerRE.MatchString(line)
		// A blank line after a quote ends it; inside the message's own words it is theirs.
		isQuoting := quoting != nil && *quoting
		if (quoting == nil || quoted != *quoting) && (jsTrim(line) != "" || isQuoting) {
			closeRun()
			q := quoted
			quoting = &q
		}
		words := line
		if quoted {
			words = quoteStripRE.ReplaceAllString(line, "")
		}
		lines = append(lines, QuotedLine{Text: words, At: next + utf16Len(line) - utf16Len(words)})
		next += utf16Len(line) + 1
	}
	closeRun()
	return parts
}

// fenceCloses: whether `marker` on `line` closes the fence opened with `opener`: the same character, as long,
// nothing after it.
func fenceCloses(marker, opener, line string) bool {
	return marker[0] == opener[0] && len(marker) >= len(opener) && jsTrim(line) == marker
}

var (
	plainHeadingRE = regexp.MustCompile(`^[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]{0,3}#{1,6}[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]+`)
	plainListRE    = regexp.MustCompile(`^[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]*(?:[-*+]|[0-9]+[.)])[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]+(?:\[[ xX]\][\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]+)?`)
	plainQuoteRE   = regexp.MustCompile(`^[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]*(?:>[\t\n\v\f\r \p{Zs}\x{feff}\x{2028}\x{2029}]?)+`)
)

// PlainText is Markdown as plain text on one line, as a reference shows it: no markers of emphasis, links (a link
// shows its label), headings, lists, quotes (nested ones too) or fences, its lines joined by spaces. A code span keeps
// its words verbatim, only its backticks dropped (`__init__` stays `__init__`), also in a link's label; emphasis that
// spans a code span keeps its markers.
func PlainText(markdown string) string {
	var kept []string
	for _, line := range strings.Split(markdown, "\n") {
		if quoteFenceRE.MatchString(line) {
			continue
		}
		line = plainHeadingRE.ReplaceAllString(line, "")
		line = plainListRE.ReplaceAllString(line, "")
		line = plainQuoteRE.ReplaceAllString(line, "")
		kept = append(kept, line)
	}
	joined := []rune(strings.Join(kept, " "))
	// Links first, read past the code spans (a span in a label stays in it, a link written inside a span stays code),
	// then the line in code spans and text: only the text loses its emphasis.
	linked := replaceLinks(joined)
	var plain strings.Builder
	at := 0
	for i := 0; i < len(linked); {
		if linked[i] != '`' {
			i++
			continue
		}
		cs, ok := firstCodeSpan(linked, i)
		if !ok {
			i++
			continue
		}
		plain.WriteString(unemphasized(linked[at:i]))
		plain.WriteString(string(linked[cs.contentStart:cs.contentEnd]))
		at = cs.end
		i = cs.end
	}
	plain.WriteString(unemphasized(linked[at:]))
	return jsTrim(collapseSpace(plain.String()))
}

func collapseSpace(s string) string {
	var b strings.Builder
	inSpace := false
	for _, r := range s {
		if jsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
			}
			inSpace = true
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

// codeSpanMatch is a code span at a position: a run of backticks, its words, the same run.
type codeSpanMatch struct{ contentStart, contentEnd, end int }

func backtickRun(text []rune, i int) int {
	n := 0
	for i+n < len(text) && text[i+n] == '`' {
		n++
	}
	return n
}

func hasTicks(text []rune, j, n int) bool {
	if j+n > len(text) {
		return false
	}
	for k := 0; k < n; k++ {
		if text[j+k] != '`' {
			return false
		}
	}
	return true
}

// codeSpansAt calls try with each way a code span can match at i, in the order a backtracking engine finds them
// (the run of backticks shortest last, its closing the nearest first), until try returns true.
func codeSpansAt(text []rune, i int, try func(codeSpanMatch) bool) bool {
	run := backtickRun(text, i)
	for n := run; n >= 1; n-- {
		for j := i + n; j+n <= len(text); j++ {
			if hasTicks(text, j, n) && try(codeSpanMatch{contentStart: i + n, contentEnd: j, end: j + n}) {
				return true
			}
		}
	}
	return false
}

func firstCodeSpan(text []rune, i int) (codeSpanMatch, bool) {
	var found codeSpanMatch
	ok := codeSpansAt(text, i, func(m codeSpanMatch) bool { found = m; return true })
	return found, ok
}

// replaceLinks replaces each link or image with its label, leaving code spans whole.
func replaceLinks(text []rune) []rune {
	out := make([]rune, 0, len(text))
	for i := 0; i < len(text); {
		if text[i] == '`' {
			if cs, ok := firstCodeSpan(text, i); ok {
				out = append(out, text[i:cs.end]...)
				i = cs.end
				continue
			}
		} else if label, end, ok := linkAt(text, i); ok {
			out = append(out, label...)
			i = end
			continue
		}
		out = append(out, text[i])
		i++
	}
	return out
}

// linkAt matches `!?[label](target)` at i, whose label holds any characters but `]` and backtick, or code spans.
func linkAt(text []rune, i int) (label []rune, end int, ok bool) {
	p := i
	if p < len(text) && text[p] == '!' {
		p++
	}
	if p >= len(text) || text[p] != '[' {
		return nil, 0, false
	}
	labelStart := p + 1
	var labelEnd int
	var tail func(pos int) bool
	tail = func(pos int) bool {
		if pos+1 < len(text) && text[pos] == ']' && text[pos+1] == '(' {
			for q := pos + 2; q < len(text); q++ {
				if text[q] == ')' {
					labelEnd, end = pos, q+1
					return true
				}
			}
		}
		return false
	}
	var items func(pos int) bool
	items = func(pos int) bool {
		if pos < len(text) && text[pos] != ']' && text[pos] != '`' {
			if items(pos + 1) {
				return true
			}
		} else if pos < len(text) && text[pos] == '`' {
			if codeSpansAt(text, pos, func(m codeSpanMatch) bool { return items(m.end) }) {
				return true
			}
		}
		return tail(pos)
	}
	if !items(labelStart) {
		return nil, 0, false
	}
	return text[labelStart:labelEnd], end, true
}

func isLineTerminator(r rune) bool { return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029 }

func isWordRune(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// unemphasized is text without the markers of emphasis.
func unemphasized(text []rune) string {
	return string(singleEmphasis([]rune(pairedEmphasis(text))))
}

// pairedEmphasis: /(\*\*|__|~~)(.+?)\1/g replaced by $2.
func pairedEmphasis(text []rune) string {
	var out []rune
	for i := 0; i < len(text); {
		if i+1 < len(text) && text[i] == text[i+1] && (text[i] == '*' || text[i] == '_' || text[i] == '~') {
			m := text[i]
			matched := false
			for j := i + 3; j+1 < len(text) || j+1 == len(text)-0 && false; j++ {
				if isLineTerminator(text[j-1]) {
					break
				}
				if text[j] == m && j+1 < len(text) && text[j+1] == m {
					out = append(out, text[i+2:j]...)
					i = j + 2
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		}
		out = append(out, text[i])
		i++
	}
	return string(out)
}

// singleEmphasis: /(^|[^\w*])[*_](?!\s)(.+?)(?<!\s)[*_](?=[^\w*]|$)/g replaced by $1$2.
func singleEmphasis(text []rune) []rune {
	var out []rune
	for i := 0; i < len(text); {
		if prefix, end, ok := singleEmphasisAt(text, i); ok {
			out = append(out, prefix...)
			out = append(out, end.content...)
			i = end.next
			continue
		}
		out = append(out, text[i])
		i++
	}
	return out
}

type emphasisEnd struct {
	content []rune
	next    int
}

func singleEmphasisAt(text []rune, i int) (prefix []rune, end emphasisEnd, ok bool) {
	body := func(open int) (emphasisEnd, bool) {
		// text[open] is the opening marker.
		if open >= len(text) || (text[open] != '*' && text[open] != '_') {
			return emphasisEnd{}, false
		}
		a := open + 1
		if a < len(text) && jsSpace(text[a]) {
			return emphasisEnd{}, false
		}
		for k := a + 1; k < len(text); k++ {
			if isLineTerminator(text[k-1]) {
				return emphasisEnd{}, false
			}
			if (text[k] == '*' || text[k] == '_') && !jsSpace(text[k-1]) {
				after := k + 1
				if after == len(text) || !(isWordRune(text[after]) || text[after] == '*') {
					return emphasisEnd{content: text[a:k], next: after}, true
				}
			}
		}
		return emphasisEnd{}, false
	}
	if i == 0 {
		if e, ok := body(0); ok {
			return nil, e, true
		}
	}
	if i < len(text) && !isWordRune(text[i]) && text[i] != '*' {
		if e, ok := body(i + 1); ok {
			return text[i : i+1], e, true
		}
	}
	return nil, emphasisEnd{}, false
}

// compile-time use of utf16 for documentation of the unit convention.
var _ = utf16.IsSurrogate
