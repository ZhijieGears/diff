package sergi

import (
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"

	"github.com/ZhijieGears/diff/v2/bench/kit"
	"github.com/ZhijieGears/diff/v2/ops"
)

var ops3 = map[diffmatchpatch.Operation]string{
	diffmatchpatch.DiffDelete: "delete", diffmatchpatch.DiffEqual: "equal", diffmatchpatch.DiffInsert: "insert",
}

// No time limit (DiffTimeout 0), as the contract's results depend only on the texts; sergi/go-diff v1.4.5 then has
// no limit on the search either.
func newDMP() *diffmatchpatch.DiffMatchPatch {
	d := diffmatchpatch.New()
	d.DiffTimeout = 0
	return d
}

func Char(in any) any {
	t := kit.TextsOf(in)
	d := newDMP()
	diffs := d.DiffCleanupSemantic(d.DiffMain(t.Old, t.New, true))
	out := make([]kit.Segment, len(diffs))
	for i, x := range diffs {
		out[i] = kit.Segment{Op: ops3[x.Type], Text: x.Text}
	}
	return map[string]any{"segments": kit.Merged(out)}
}

func tokens(split func(string) []string, old, new string) any {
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
	diffs := newDMP().DiffMainRunes(encode(old), encode(new), false)
	out := make([]kit.Segment, len(diffs))
	for i, x := range diffs {
		var sb strings.Builder
		for _, id := range x.Text {
			sb.WriteString(toks[id-1])
		}
		out[i] = kit.Segment{Op: ops3[x.Type], Text: sb.String()}
	}
	return map[string]any{"segments": out}
}

func Paragraph(in any) any {
	t := kit.TextsOf(in)
	return tokens(ops.Paragraphs, t.Old, t.New)
}

func Word(in any) any {
	t := kit.TextsOf(in)
	return tokens(ops.Words, t.Old, t.New)
}
