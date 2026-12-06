package compare

import (
	"slices"
	"strings"

	udiff "github.com/aymanbagabas/go-udiff"
	"github.com/pmezard/go-difflib/difflib"
	"github.com/sergi/go-diff/diffmatchpatch"

	"github.com/ZhijieGears/diff/v2/gen"
	"github.com/ZhijieGears/diff/v2/ops"
)

func options(c map[string]any) ops.TextOptions {
	o := ops.TextOptions{
		Granularity: gen.TextDiffRequestGranularityChar,
		Whitespace:  gen.TextDiffRequestWhitespaceExact,
	}
	if g, ok := param(c, "granularity").(string); ok {
		o.Granularity = gen.TextDiffRequestGranularity(g)
	}
	if w, ok := param(c, "whitespace").(string); ok {
		o.Whitespace = gen.TextDiffRequestWhitespace(w)
	}
	o.IgnoreCase, _ = param(c, "ignore_case").(bool)
	o.IgnoreWidth, _ = param(c, "ignore_width").(bool)
	return o
}

func OwnText(o ops.TextOptions, old, new string) []segment {
	r := ops.DiffText(o, old, new)
	out := make([]segment, len(r.Segments))
	for i, s := range r.Segments {
		out[i] = segment{Op: string(s.Op), Text: s.Text}
		if v, ok := s.OldText.Get(); ok {
			out[i].OldText = &v
		}
	}
	return out
}

func ownSegments(c map[string]any) []segment {
	return OwnText(options(c), str(req(c)["old"]), str(req(c)["new"]))
}

func ownExact(c map[string]any) string { return exact(ownSegments(c)) }

func ownEdits(split func(string) []string) func(map[string]any) string {
	return func(c map[string]any) string {
		return edits(split, str(req(c)["old"]), str(req(c)["new"]), ownSegments(c))
	}
}

var dmpOps = map[diffmatchpatch.Operation]string{
	diffmatchpatch.DiffDelete: "delete", diffmatchpatch.DiffEqual: "equal", diffmatchpatch.DiffInsert: "insert",
}

func newDMP() *diffmatchpatch.DiffMatchPatch {
	d := diffmatchpatch.New()
	d.DiffTimeout = 0
	return d
}

func SergiChars(old, new string) []segment {
	d := newDMP()
	diffs := d.DiffCleanupSemantic(d.DiffMain(old, new, true))
	out := make([]segment, len(diffs))
	for i, x := range diffs {
		out[i] = segment{Op: dmpOps[x.Type], Text: x.Text}
	}
	return merged(out)
}

func SergiTokens(split func(string) []string, old, new string) []segment {
	ids := map[string]rune{}
	var toks []string
	encode := func(t string) []rune {
		var out []rune
		for _, tok := range split(t) {
			id, ok := ids[tok]
			if !ok {
				id = rune(len(toks) + 1)
				ids[tok] = id
				toks = append(toks, tok)
			}
			out = append(out, id)
		}
		return out
	}
	a, b := encode(old), encode(new)
	diffs := newDMP().DiffMainRunes(a, b, false)
	out := make([]segment, len(diffs))
	for i, x := range diffs {
		var sb strings.Builder
		for _, id := range x.Text {
			sb.WriteString(toks[id-1])
		}
		out[i] = segment{Op: dmpOps[x.Type], Text: sb.String()}
	}
	return out
}

func Difflib(split func(string) []string, old, new string) []segment {
	a, b := split(old), split(new)
	var out []segment
	for _, oc := range difflib.NewMatcher(a, b).GetOpCodes() {
		switch oc.Tag {
		case 'e':
			out = append(out, segment{Op: "equal", Text: strings.Join(b[oc.J1:oc.J2], "")})
		case 'd', 'r', 'i':
			out = append(out, segment{Op: "delete", Text: strings.Join(a[oc.I1:oc.I2], "")},
				segment{Op: "insert", Text: strings.Join(b[oc.J1:oc.J2], "")})
		}
	}
	return merged(out)
}

func fromEdits(old string, es []udiff.Edit) []segment {
	var out []segment
	pos := 0
	for _, e := range es {
		out = append(out, segment{Op: "equal", Text: old[pos:e.Start]},
			segment{Op: "delete", Text: old[e.Start:e.End]}, segment{Op: "insert", Text: e.New})
		pos = e.End
	}
	return merged(append(out, segment{Op: "equal", Text: old[pos:]}))
}

func UdiffLines(old, new string) []segment { return fromEdits(old, udiff.Lines(old, new)) }

func UdiffChars(old, new string) []segment { return fromEdits(old, udiff.Strings(old, new)) }

func onPair(f func(old, new string) []segment, result func(c map[string]any, segs []segment) string) func(map[string]any) string {
	return func(c map[string]any) string { return result(c, f(str(req(c)["old"]), str(req(c)["new"]))) }
}

func asExact(_ map[string]any, segs []segment) string { return exact(segs) }

func asEdits(split func(string) []string) func(map[string]any, []segment) string {
	return func(c map[string]any, segs []segment) string {
		return edits(split, str(req(c)["old"]), str(req(c)["new"]), segs)
	}
}

func tokensWith(split func(string) []string, f func(func(string) []string, string, string) []segment) func(old, new string) []segment {
	return func(old, new string) []segment { return f(split, old, new) }
}

func paragraphCandidates() []Candidate {
	result := asEdits(ops.Paragraphs)
	return []Candidate{
		{Own, ownEdits(ops.Paragraphs), "own"},
		{"sergi/go-diff", onPair(tokensWith(ops.Paragraphs, SergiTokens), result), "sergi-go-diff"},
		{"pmezard/go-difflib", onPair(tokensWith(ops.Paragraphs, Difflib), result), "go-difflib"},
		{"aymanbagabas/go-udiff", onPair(UdiffLines, result), "go-udiff"},
	}
}

func wordCandidates() []Candidate {
	result := asEdits(ops.Words)
	return []Candidate{
		{Own, ownEdits(ops.Words), "own"},
		{"sergi/go-diff", onPair(tokensWith(ops.Words, SergiTokens), result), "sergi-go-diff"},
		{"pmezard/go-difflib", onPair(tokensWith(ops.Words, Difflib), result), "go-difflib"},
	}
}

func charCandidates() []Candidate {
	return []Candidate{
		{Own, ownExact, "own"},
		{"sergi/go-diff", onPair(SergiChars, asExact), "sergi-go-diff"},
		{"aymanbagabas/go-udiff", onPair(UdiffChars, asExact), "go-udiff"},
	}
}

var textParts = []Part{
	{"段落级比对", "tests/cases/diff-text.json", granularity("paragraph"), minimal(ops.Paragraphs), paragraphCandidates(), nil},
	{"词级比对", "tests/cases/diff-text.json", granularity("word"), minimal(ops.Words), wordCandidates(), nil},
	{"字级比对", "tests/cases/diff-text.json", granularity("char"), wantExact, charCandidates(), nil},
	{"忽略空白、大小写与全半角", "tests/cases/diff-text.json", ignores, wantExact, []Candidate{{Own, ownExact, "own"}}, nil},
	{"长文档的段落级比对", "tests/cases/diff-text-long.json", granularity("paragraph"), minimal(ops.Paragraphs), paragraphCandidates(), nil},
	{"长文档的词级比对", "tests/cases/diff-text-long.json", granularity("word"), minimal(ops.Words), wordCandidates(), nil},
	{"长文档的字级比对", "tests/cases/diff-text-long.json", granularity("char"), wantExact, charCandidates(), nil},
}

var Parts = slices.Concat(textParts, jsonParts, xmlParts)
