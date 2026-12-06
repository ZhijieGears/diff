package compare

import (
	"strings"

	"github.com/ZhijieGears/diff/v2/bench/adapt/difflib"
	"github.com/ZhijieGears/diff/v2/bench/adapt/own"
	"github.com/ZhijieGears/diff/v2/bench/adapt/sergi"
	"github.com/ZhijieGears/diff/v2/bench/adapt/udiff"
	"github.com/ZhijieGears/diff/v2/bench/kit"
	"github.com/ZhijieGears/diff/v2/internal/casejson"
	"github.com/ZhijieGears/diff/v2/ops"
)

func segments(v any) []kit.Segment {
	var out struct{ Segments []kit.Segment }
	b := kit.Raw(v)
	if err := casejson.Decode(b, &out); err != nil {
		return nil
	}
	return out.Segments
}

func edits(split func(string) []string, old, new string, segs []kit.Segment) int {
	a, b := split(old), split(new)
	ai, bi, n := 0, 0, 0
	take := func(toks []string, i *int, text string) int {
		k := 0
		for text != "" {
			if *i >= len(toks) || !strings.HasPrefix(text, toks[*i]) {
				return -1
			}
			text = text[len(toks[*i]):]
			*i++
			k++
		}
		return k
	}
	for _, s := range segs {
		switch s.Op {
		case "equal":
			if take(a, &ai, s.Text) < 0 || take(b, &bi, s.Text) < 0 {
				return -1
			}
		case "delete", "insert":
			toks, i := a, &ai
			if s.Op == "insert" {
				toks, i = b, &bi
			}
			k := take(toks, i, s.Text)
			if k < 0 {
				return -1
			}
			n += k
		}
	}
	if ai != len(a) || bi != len(b) {
		return -1
	}
	return n
}

func sameEdits(split func(string) []string) func(got any, k map[string]any) bool {
	return func(got any, k map[string]any) bool {
		r := kit.Request(k)
		old, new := kit.Str(r["old"]), kit.Str(r["new"])
		want := edits(split, old, new, segments(map[string]any{"segments": k["segments"]}))
		return want >= 0 && edits(split, old, new, segments(got)) == want
	}
}

func paragraphCandidates() []Candidate {
	return []Candidate{
		{Name: Own, Prepare: own.PrepareText, Run: own.Text},
		{Name: "sergi/go-diff", Prepare: kit.PrepareTexts, Run: sergi.Paragraph},
		{Name: "pmezard/go-difflib", Prepare: kit.PrepareTexts, Run: difflib.Paragraph},
		{Name: "aymanbagabas/go-udiff", Prepare: kit.PrepareTexts, Run: udiff.Lines},
	}
}

func wordCandidates() []Candidate {
	return []Candidate{
		{Name: Own, Prepare: own.PrepareText, Run: own.Text},
		{Name: "sergi/go-diff", Prepare: kit.PrepareTexts, Run: sergi.Word},
		{Name: "pmezard/go-difflib", Prepare: kit.PrepareTexts, Run: difflib.Word},
	}
}

func charCandidates() []Candidate {
	return []Candidate{
		{Name: Own, Prepare: own.PrepareText, Run: own.Text},
		{Name: "sergi/go-diff", Prepare: kit.PrepareTexts, Run: sergi.Char},
		{Name: "aymanbagabas/go-udiff", Prepare: kit.PrepareTexts, Run: udiff.Chars},
	}
}

var textParts = []Part{
	{Name: "段落级比对", Candidates: paragraphCandidates(), Check: sameEdits(ops.Paragraphs)},
	{Name: "词级比对", Candidates: wordCandidates(), Check: sameEdits(ops.Words)},
	{Name: "字级比对", Candidates: charCandidates()},
	{Name: "忽略空白、大小写与全半角", Candidates: []Candidate{{Name: Own, Prepare: own.PrepareText, Run: own.Text}}},
	{Name: "长文档的段落级比对", Candidates: paragraphCandidates(), Check: sameEdits(ops.Paragraphs)},
	{Name: "长文档的词级比对", Candidates: wordCandidates(), Check: sameEdits(ops.Words)},
	{Name: "长文档的字级比对", Candidates: charCandidates()},
}
