package ops

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"

	"github.com/ZhijieGears/diff/gen"
)

type TextOptions struct {
	Granularity gen.TextDiffRequestGranularity
	Whitespace  gen.TextDiffRequestWhitespace
	IgnoreCase  bool
	IgnoreWidth bool
}

// side is one text cut into the units that are compared: unit i is text[starts[i]:starts[i+1]] and compares as
// keys[i]. Ignored whitespace belongs to the unit before it, or to the first unit.
type side struct {
	text   string
	keys   []rune
	starts []int
}

func (s *side) add(key rune, start int) {
	if len(s.keys) == 0 {
		start = 0
	}
	s.keys = append(s.keys, key)
	s.starts = append(s.starts, start)
}

func (s *side) finish() { s.starts = append(s.starts, len(s.text)) }

func isBreak(r rune) bool { return r == '\n' || r == '\r' }

func isSpace(r rune) bool { return unicode.IsSpace(r) && !isBreak(r) }

func caseKey(r rune) rune {
	k := r
	for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
		k = min(k, f)
	}
	return k
}

func (o TextOptions) fold(r rune) rune {
	if o.IgnoreWidth {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			r -= 0xFEE0
		case r == 0x3000:
			r = ' '
		}
	}
	if o.IgnoreCase {
		r = caseKey(r)
	}
	return r
}

func (o TextOptions) exact() bool { return o.Whitespace == gen.TextDiffRequestWhitespaceExact }

// breakLen is the length in bytes of the break at the start of s, or 0.
func breakLen(s string) int {
	switch {
	case strings.HasPrefix(s, "\r\n"):
		return 2
	case s != "" && isBreak(rune(s[0])):
		return 1
	}
	return 0
}

// spaceRun is the length in bytes of the whitespace, after folding, at the start of s.
func (o TextOptions) spaceRun(s string) int {
	n := 0
	for n < len(s) {
		r, size := utf8.DecodeRuneInString(s[n:])
		if !isSpace(o.fold(r)) {
			break
		}
		n += size
	}
	return n
}

func (o TextOptions) chars(text string) side {
	s := side{text: text}
	for i := 0; i < len(text); {
		if !o.exact() {
			if n := breakLen(text[i:]); n > 0 {
				s.add('\n', i)
				i += n
				continue
			}
			if n := o.spaceRun(text[i:]); n > 0 {
				if o.Whitespace == gen.TextDiffRequestWhitespaceCollapse && i+n < len(text) && breakLen(text[i+n:]) == 0 {
					s.add(' ', i)
				}
				i += n
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		s.add(o.fold(r), i)
		i += size
	}
	s.finish()
	return s
}

// key is how a paragraph or a word compares; "" when nothing of it is compared.
func (o TextOptions) key(tok string, last bool) string {
	var b strings.Builder
	for i := 0; i < len(tok); {
		if !o.exact() {
			if n := breakLen(tok[i:]); n > 0 {
				b.WriteByte('\n')
				i += n
				continue
			}
			if n := o.spaceRun(tok[i:]); n > 0 {
				end := i + n
				trailing := end == len(tok) && last || end < len(tok) && breakLen(tok[end:]) > 0
				if o.Whitespace == gen.TextDiffRequestWhitespaceCollapse && !trailing {
					b.WriteByte(' ')
				}
				i = end
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(tok[i:])
		b.WriteRune(o.fold(r))
		i += size
	}
	return b.String()
}

type tokenIDs map[string]rune

func (ids tokenIDs) of(k string) rune {
	id, ok := ids[k]
	if !ok {
		id = rune(len(ids))
		ids[k] = id
	}
	return id
}

func paragraphs(text string) []string {
	var out []string
	for len(text) > 0 {
		i := strings.IndexAny(text, "\r\n")
		if i < 0 {
			return append(out, text)
		}
		i += max(breakLen(text[i:]), 1)
		out = append(out, text[:i])
		text = text[i:]
	}
	return out
}

func words(text string) []string {
	var out []string
	state := -1
	for len(text) > 0 {
		var w string
		w, text, state = uniseg.FirstWordInString(text, state)
		out = append(out, w)
	}
	return out
}

func (o TextOptions) tokens(text string, ids tokenIDs) side {
	var toks []string
	if o.Granularity == gen.TextDiffRequestGranularityParagraph {
		toks = paragraphs(text)
	} else {
		toks = words(text)
	}
	s := side{text: text}
	pos := 0
	for i, t := range toks {
		// A word that is only whitespace is trailing when a break or the end of the text follows it.
		last := i == len(toks)-1 || o.Granularity == gen.TextDiffRequestGranularityWord && breakLen(toks[i+1]) > 0
		if k := o.key(t, last); k != "" {
			s.add(ids.of(k), pos)
		}
		pos += len(t)
	}
	s.finish()
	return s
}

func DiffText(o TextOptions, old, new string) gen.TextDiffResult {
	var a, b side
	var diffs []edit
	if o.Granularity == gen.TextDiffRequestGranularityChar {
		a, b = o.chars(old), o.chars(new)
		diffs = cleanupSemantic(diffMain(a.keys, b.keys, true))
	} else {
		ids := tokenIDs{}
		a, b = o.tokens(old, ids), o.tokens(new, ids)
		diffs = diffMain(a.keys, b.keys, false)
	}
	return gen.TextDiffResult{Segments: segments(a, b, diffs)}
}

func equalSegment(text, old string) gen.TextSegment {
	s := gen.TextSegment{Op: gen.TextSegmentOpEqual, Text: text}
	if old != text {
		s.OldText = gen.NewOptString(old)
	}
	return s
}

func segments(a, b side, diffs []edit) []gen.TextSegment {
	out := []gen.TextSegment{}
	switch {
	case len(a.keys) == 0 && len(b.keys) == 0:
		if a.text != "" || b.text != "" {
			out = append(out, equalSegment(b.text, a.text))
		}
		return out
	case len(a.keys) == 0 && a.text != "":
		out = append(out, equalSegment("", a.text))
	case len(b.keys) == 0 && b.text != "":
		out = append(out, equalSegment(b.text, ""))
	}
	oi, ni := 0, 0
	for _, d := range diffs {
		n := len(d.text)
		switch d.op {
		case opEqual:
			out = append(out, equalSegment(b.text[b.starts[ni]:b.starts[ni+n]], a.text[a.starts[oi]:a.starts[oi+n]]))
			oi += n
			ni += n
		case opDelete:
			out = append(out, gen.TextSegment{Op: gen.TextSegmentOpDelete, Text: a.text[a.starts[oi]:a.starts[oi+n]]})
			oi += n
		case opInsert:
			out = append(out, gen.TextSegment{Op: gen.TextSegmentOpInsert, Text: b.text[b.starts[ni]:b.starts[ni+n]]})
			ni += n
		}
	}
	return out
}
