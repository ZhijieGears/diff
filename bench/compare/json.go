package compare

import (
	"encoding/json"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/wI2L/jsondiff"
	gomodules "gomodules.xyz/jsonpatch/v2"

	"github.com/ZhijieGears/diff/v2/ops"
)

func raw(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func decoded(b []byte) any {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "invalid"
	}
	return v
}

func canonical(v any) string { return string(raw(v)) }

// OwnPatched applies an RFC 6902 patch with the Gear's own code: "error" when it does not apply.
func OwnPatched(doc, patch []byte) string {
	var operations []json.RawMessage
	if err := json.Unmarshal(patch, &operations); err != nil {
		return "invalid"
	}
	list := make([][]byte, len(operations))
	for i, o := range operations {
		list[i] = o
	}
	r, err := ops.ApplyJSONPatch(doc, list)
	if err != nil || r.Problem != "" {
		return "error"
	}
	return canonical(decoded(r.Document))
}

func patchedWant(c map[string]any) string {
	if res(c)["ok"] == false {
		return "error"
	}
	return canonical(res(c)["document"])
}

func isMerge(c map[string]any) bool { return req(c)["format"] == "merge-patch" }

func newWant(c map[string]any) string {
	if p, ok := res(c)["problem"].(string); ok {
		return p
	}
	return canonical(req(c)["new"])
}

func OwnJSONPatch(old, new []byte) []byte {
	r, err := ops.DiffJSON(old, new, false)
	if err != nil {
		panic(err)
	}
	return r.Patch
}

func WI2LPatch(old, new []byte) []byte {
	p, err := jsondiff.CompareJSON(old, new)
	if err != nil {
		panic(err)
	}
	return raw(p)
}

func WI2LPatchLCS(old, new []byte) []byte {
	p, err := jsondiff.CompareJSON(old, new, jsondiff.LCS())
	if err != nil {
		panic(err)
	}
	return raw(p)
}

func GomodulesPatch(old, new []byte) []byte {
	p, err := gomodules.CreatePatch(old, new)
	if err != nil {
		panic(err)
	}
	return raw(p)
}

func generated(f func(old, new []byte) []byte) func(map[string]any) string {
	return func(c map[string]any) string { return string(f(rawOf(c, "old"), rawOf(c, "new"))) }
}

func checkPatch(c map[string]any, out string) string { return OwnPatched(rawOf(c, "old"), []byte(out)) }

func ownMergeGenerated(c map[string]any) string {
	r, err := ops.DiffJSON(rawOf(c, "old"), rawOf(c, "new"), true)
	if err != nil {
		panic(err)
	}
	if r.Problem != "" {
		return r.Problem
	}
	return string(r.Patch)
}

func evanphxMergeGenerated(c map[string]any) string {
	p, err := jsonpatch.CreateMergePatch(rawOf(c, "old"), rawOf(c, "new"))
	if err != nil {
		return "error"
	}
	return string(p)
}

func checkMerge(c map[string]any, out string) string {
	if out == ops.DiffNullValue || out == "error" {
		return out
	}
	return OwnMerged(rawOf(c, "old"), []byte(out))
}

func ownApplied(c map[string]any) string {
	var list [][]byte
	var items []json.RawMessage
	_ = json.Unmarshal(rawOf(c, "patch"), &items)
	for _, it := range items {
		list = append(list, it)
	}
	r, err := ops.ApplyJSONPatch(rawOf(c, "document"), list)
	if err != nil || r.Problem != "" {
		return "error"
	}
	return string(r.Document)
}

func evanphxApplied(c map[string]any) string {
	p, err := jsonpatch.DecodePatch(rawOf(c, "patch"))
	if err != nil {
		return "error"
	}
	out, err := p.Apply(rawOf(c, "document"))
	if err != nil {
		return "error"
	}
	return string(out)
}

func ownMergeApplied(c map[string]any) string {
	out, err := ops.ApplyMergePatch(rawOf(c, "document"), rawOf(c, "patch"))
	if err != nil {
		return "error"
	}
	return string(out)
}

func evanphxMergeApplied(c map[string]any) string {
	out, err := jsonpatch.MergePatch(rawOf(c, "document"), rawOf(c, "patch"))
	if err != nil {
		return "error"
	}
	return string(out)
}

func checkDocument(_ map[string]any, out string) string {
	if out == "error" {
		return out
	}
	return canonical(decoded([]byte(out)))
}

var jsonParts = []Part{
	{"JSON Patch 的生成", "tests/cases/diff-json.json", not(isMerge), newWant, []Candidate{
		{Own, generated(OwnJSONPatch), "own"},
		{"wI2L/jsondiff", generated(WI2LPatch), "wi2l-jsondiff"},
		{"wI2L/jsondiff LCS", generated(WI2LPatchLCS), "wi2l-jsondiff"},
		{"gomodules.xyz/jsonpatch", generated(GomodulesPatch), "gomodules-jsonpatch"},
	}, checkPatch},
	{"JSON Patch 的应用", "tests/cases/apply-json-patch.json", all, patchedWant, []Candidate{
		{Own, ownApplied, "own"},
		{"evanphx/json-patch", evanphxApplied, "evanphx-json-patch"},
	}, checkDocument},
	{"JSON Merge Patch 的生成", "tests/cases/diff-json.json", isMerge, newWant, []Candidate{
		{Own, ownMergeGenerated, "own"},
		{"evanphx/json-patch", evanphxMergeGenerated, "evanphx-json-patch"},
	}, checkMerge},
	{"JSON Merge Patch 的应用", "tests/cases/apply-merge-patch.json", all, func(c map[string]any) string { return canonical(res(c)["document"]) }, []Candidate{
		{Own, ownMergeApplied, "own"},
		{"evanphx/json-patch", evanphxMergeApplied, "evanphx-json-patch"},
	}, checkDocument},
	{"长 JSON 文档的 JSON Patch 生成", "bench/inputs/json-long.json", both(operation("diffJson"), not(isMerge)), newWant, []Candidate{
		{Own, generated(OwnJSONPatch), "own"},
		{"wI2L/jsondiff", generated(WI2LPatch), "wi2l-jsondiff"},
		{"wI2L/jsondiff LCS", generated(WI2LPatchLCS), "wi2l-jsondiff"},
		{"gomodules.xyz/jsonpatch", generated(GomodulesPatch), "gomodules-jsonpatch"},
	}, checkPatch},
	{"长 JSON 文档的 JSON Patch 应用", "bench/inputs/json-long.json", operation("applyJsonPatch"), patchedWant, []Candidate{
		{Own, ownApplied, "own"},
		{"evanphx/json-patch", evanphxApplied, "evanphx-json-patch"},
	}, checkDocument},
	{"长 JSON 文档的 Merge Patch 生成", "bench/inputs/json-long.json", both(operation("diffJson"), isMerge), newWant, []Candidate{
		{Own, ownMergeGenerated, "own"},
		{"evanphx/json-patch", evanphxMergeGenerated, "evanphx-json-patch"},
	}, checkMerge},
	{"长 JSON 文档的 Merge Patch 应用", "bench/inputs/json-long.json", operation("applyMergePatch"), func(c map[string]any) string { return canonical(res(c)["document"]) }, []Candidate{
		{Own, ownMergeApplied, "own"},
		{"evanphx/json-patch", evanphxMergeApplied, "evanphx-json-patch"},
	}, checkDocument},
}

func both(f, g func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return f(c) && g(c) }
}

func all(map[string]any) bool { return true }

func operation(name string) func(map[string]any) bool {
	return func(c map[string]any) bool { return c["operation"] == name }
}

func inputCases(b []byte) ([]map[string]any, error) {
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, err
	}
	old, new := raw["old"], raw["new"]
	return []map[string]any{
		{"operation": "diffJson", "request": map[string]any{"old": old, "new": new}},
		{"operation": "diffJson", "request": map[string]any{"old": old, "new": new, "format": "merge-patch"}},
		{"operation": "applyJsonPatch", "request": map[string]any{"document": old, "patch": raw["json_patch"]}, "result": map[string]any{"ok": true, "document": new}},
		{"operation": "applyMergePatch", "request": map[string]any{"document": old, "patch": raw["merge_patch"]}, "result": map[string]any{"document": new}},
	}, nil
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func OwnMerged(doc, patch []byte) string {
	out, err := ops.ApplyMergePatch(doc, patch)
	if err != nil {
		return "error"
	}
	return canonical(decoded(out))
}
