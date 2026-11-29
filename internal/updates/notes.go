package updates

import (
	"net/url"
	"strings"
)

type BlockKind uint8

const (
	Heading BlockKind = iota
	Paragraph
	Item
)

type Block struct {
	Kind BlockKind
	// Level is a heading's, 1 to 3.
	Level int
	Spans []Span
}

type SpanKind uint8

const (
	Text SpanKind = iota
	Code
	Link
)

type Span struct {
	Kind SpanKind
	Text string
	// Href is https only. Anything else becomes Text.
	Href string
}

// Notes parses release notes, pure: "#" to "###" headings, "-", "*" or
// "1." list items and paragraphs, with `code` and [text](https://...)
// spans. Everything else, raw HTML included, is Text.
func Notes(markdown string) []Block {
	var out []Block
	var open *Block
	var text []string
	flush := func() {
		if open != nil {
			open.Spans = spans(strings.Join(text, " "))
			out = append(out, *open)
		}
		open, text = nil, nil
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flush()
			continue
		}
		if level, rest, ok := heading(trimmed); ok {
			flush()
			out = append(out, Block{Kind: Heading, Level: level, Spans: spans(rest)})
			continue
		}
		if rest, ok := item(trimmed); ok {
			flush()
			open, text = &Block{Kind: Item}, []string{rest}
			continue
		}
		if open == nil {
			open = &Block{Kind: Paragraph}
		}
		text = append(text, trimmed)
	}
	flush()
	return out
}

func heading(line string) (level int, text string, ok bool) {
	hashes := len(line) - len(strings.TrimLeft(line, "#"))
	rest, spaced := strings.CutPrefix(line[hashes:], " ")
	if hashes == 0 || hashes > 3 || !spaced {
		return 0, "", false
	}
	return hashes, strings.TrimSpace(rest), true
}

func item(line string) (string, bool) {
	for _, bullet := range []string{"- ", "* "} {
		if rest, ok := strings.CutPrefix(line, bullet); ok {
			return strings.TrimSpace(rest), true
		}
	}
	digits := len(line) - len(strings.TrimLeft(line, "0123456789"))
	if rest, ok := strings.CutPrefix(line[digits:], ". "); digits > 0 && ok {
		return strings.TrimSpace(rest), true
	}
	return "", false
}

func spans(s string) []Span {
	var out []Span
	text := func(t string) {
		if t == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Kind == Text {
			out[n-1].Text += t
			return
		}
		out = append(out, Span{Kind: Text, Text: t})
	}
	for s != "" {
		i := strings.IndexAny(s, "`[")
		if i < 0 {
			text(s)
			break
		}
		text(s[:i])
		s = s[i:]
		if s[0] == '`' {
			if end := strings.IndexByte(s[1:], '`'); end > 0 {
				out = append(out, Span{Kind: Code, Text: s[1 : 1+end]})
				s = s[end+2:]
				continue
			}
		} else if label, href, rest, ok := link(s); ok {
			if u, err := url.Parse(href); err == nil && u.Scheme == "https" && u.Host != "" {
				out = append(out, Span{Kind: Link, Text: label, Href: href})
			} else {
				text(label)
			}
			s = rest
			continue
		}
		text(s[:1])
		s = s[1:]
	}
	return out
}

// link reads "[label](href)" at the start of s.
func link(s string) (label, href, rest string, ok bool) {
	end := strings.Index(s, "](")
	if end < 1 || strings.ContainsAny(s[1:end], "[]") {
		return "", "", "", false
	}
	closing := strings.IndexByte(s[end+2:], ')')
	if closing < 0 {
		return "", "", "", false
	}
	return s[1:end], s[end+2 : end+2+closing], s[end+3+closing:], true
}
