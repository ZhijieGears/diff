package own

import (
	"encoding/json"

	"github.com/ZhijieGears/diff/v2/bench/kit"
	"github.com/ZhijieGears/diff/v2/gen"
	"github.com/ZhijieGears/diff/v2/ops"
)

type text struct {
	o        ops.TextOptions
	old, new string
}

func PrepareText(c map[string]any) any {
	t := kit.TextsOf(kit.PrepareTexts(c))
	o := ops.TextOptions{Granularity: gen.TextDiffRequestGranularity(t.Granularity), Whitespace: gen.TextDiffRequestWhitespaceExact}
	if w := kit.Str(t.Request["whitespace"]); w != "" {
		o.Whitespace = gen.TextDiffRequestWhitespace(w)
	}
	o.IgnoreCase, _ = t.Request["ignore_case"].(bool)
	o.IgnoreWidth, _ = t.Request["ignore_width"].(bool)
	return text{o, t.Old, t.New}
}

func Text(in any) any {
	t, _ := in.(text)
	r := ops.DiffText(t.o, t.old, t.new)
	out := make([]kit.Segment, len(r.Segments))
	for i, s := range r.Segments {
		out[i] = kit.Segment{Op: string(s.Op), Text: s.Text}
		if v, ok := s.OldText.Get(); ok {
			out[i].OldText = &v
		}
	}
	return map[string]any{"segments": out}
}

var PreparePair = kit.PreparePair("old", "new")

func JSONPatch(in any) any {
	p := kit.PairOf(in)
	r, err := ops.DiffJSON(p.A, p.B, false)
	if err != nil {
		return kit.Failed
	}
	return string(r.Patch)
}

func MergePatch(in any) any {
	p := kit.PairOf(in)
	r, err := ops.DiffJSON(p.A, p.B, true)
	if err != nil {
		return kit.Failed
	}
	if r.Problem != "" {
		return r.Problem
	}
	return string(r.Patch)
}

var PrepareApplyPatch = kit.PreparePair("document", "patch")

func ApplyPatch(in any) any {
	p := kit.PairOf(in)
	return ApplyPatchTo(p.A, p.B)
}

func ApplyPatchTo(doc, patch []byte) string {
	var items []json.RawMessage
	if err := json.Unmarshal(patch, &items); err != nil {
		return kit.Failed
	}
	operations := make([][]byte, len(items))
	for i, it := range items {
		operations[i] = it
	}
	r, err := ops.ApplyJSONPatch(doc, operations)
	if err != nil || r.Problem != "" {
		return kit.Failed
	}
	return string(r.Document)
}

var PrepareApplyMerge = kit.PreparePair("document", "patch")

func ApplyMerge(in any) any {
	p := kit.PairOf(in)
	out, err := ops.ApplyMergePatch(p.A, p.B)
	if err != nil {
		return kit.Failed
	}
	return string(out)
}

func ApplyMergeTo(doc, patch []byte) string { return kit.Str(ApplyMerge(kit.Pair{A: doc, B: patch})) }

type xml struct {
	a, b   string
	ignore bool
}

func PrepareXMLDiff(c map[string]any) any {
	r := kit.Request(c)
	return xml{kit.Str(r["old"]), kit.Str(r["new"]), r["whitespace"] == "ignore"}
}

func XMLDiff(in any) any {
	x, _ := in.(xml)
	r := ops.DiffXML(x.a, x.b, x.ignore)
	if r.Problem != "" {
		return map[string]any{"problem": r.Problem}
	}
	return map[string]any{"patch": r.Patch}
}

func PrepareXMLPatch(c map[string]any) any {
	r := kit.Request(c)
	return xml{a: kit.Str(r["document"]), b: kit.Str(r["patch"])}
}

func XMLPatch(in any) any {
	x, _ := in.(xml)
	r := ops.ApplyXMLPatch(x.a, x.b)
	if r.Problem == "" {
		return map[string]any{"ok": true, "document": r.Document}
	}
	out := map[string]any{"ok": false, "problem": r.Problem}
	if r.Index >= 0 {
		out["index"] = r.Index
	}
	return out
}
