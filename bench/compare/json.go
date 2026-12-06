package compare

import (
	"github.com/ZhijieGears/diff/v2/bench/adapt/evanphx"
	"github.com/ZhijieGears/diff/v2/bench/adapt/gomodules"
	"github.com/ZhijieGears/diff/v2/bench/adapt/own"
	"github.com/ZhijieGears/diff/v2/bench/adapt/wi2l"
	"github.com/ZhijieGears/diff/v2/bench/kit"
	"github.com/ZhijieGears/diff/v2/internal/casejson"
)

func sameJSON(got string, want any) bool {
	var g any
	if err := casejson.Decode([]byte(got), &g); err != nil {
		return false
	}
	var w any
	if err := casejson.Decode(kit.Raw(want), &w); err != nil {
		return false
	}
	return casejson.Same(g, w)
}

func request(k map[string]any) (old []byte, new any) {
	r := kit.Request(k)
	return kit.Raw(r["old"]), r["new"]
}

func checkJSONPatch(got any, k map[string]any) bool {
	old, new := request(k)
	return sameJSON(own.ApplyPatchTo(old, []byte(kit.Str(got))), new)
}

func checkMergePatch(got any, k map[string]any) bool {
	if p, ok := k["problem"].(string); ok {
		return got == p
	}
	old, new := request(k)
	return sameJSON(own.ApplyMergeTo(old, []byte(kit.Str(got))), new)
}

func checkPatched(got any, k map[string]any) bool {
	if k["ok"] == false {
		return got == kit.Failed
	}
	return sameJSON(kit.Str(got), k["document"])
}

func fp(candidate, part string) string {
	if part == "" {
		return ""
	}
	return candidate + part
}

func jsonPatchCandidates(footprint string) []Candidate {
	return []Candidate{
		{Name: Own, Footprint: fp("own-", footprint), Prepare: own.PreparePair, Run: own.JSONPatch},
		{Name: "wI2L/jsondiff", Footprint: fp("wi2l-", footprint), Prepare: own.PreparePair, Run: wi2l.Patch},
		{Name: "wI2L/jsondiff LCS", Footprint: fp("wi2l-lcs-", footprint), Prepare: own.PreparePair, Run: wi2l.PatchLCS},
		{Name: "gomodules.xyz/jsonpatch", Footprint: fp("gomodules-", footprint), Prepare: own.PreparePair, Run: gomodules.Patch},
	}
}

func applyPatchCandidates(footprint string) []Candidate {
	return []Candidate{
		{Name: Own, Footprint: fp("own-", footprint), Prepare: own.PrepareApplyPatch, Run: own.ApplyPatch},
		{Name: "evanphx/json-patch", Footprint: fp("evanphx-", footprint), Prepare: own.PrepareApplyPatch, Run: evanphx.ApplyPatch},
	}
}

func mergePatchCandidates(footprint string) []Candidate {
	return []Candidate{
		{Name: Own, Footprint: fp("own-", footprint), Prepare: own.PreparePair, Run: own.MergePatch},
		{Name: "evanphx/json-patch", Footprint: fp("evanphx-", footprint), Prepare: own.PreparePair, Run: evanphx.MergePatch},
	}
}

func applyMergeCandidates(footprint string) []Candidate {
	return []Candidate{
		{Name: Own, Footprint: fp("own-", footprint), Prepare: own.PrepareApplyMerge, Run: own.ApplyMerge},
		{Name: "evanphx/json-patch", Footprint: fp("evanphx-", footprint), Prepare: own.PrepareApplyMerge, Run: evanphx.ApplyMerge},
	}
}

var jsonParts = []Part{
	{Name: "JSON Patch 的生成", Candidates: jsonPatchCandidates("json-patch"), Check: checkJSONPatch},
	{Name: "JSON Patch 的应用", Candidates: applyPatchCandidates(""), Check: checkPatched},
	{Name: "JSON Merge Patch 的生成", Candidates: mergePatchCandidates(""), Check: checkMergePatch},
	{Name: "JSON Merge Patch 的应用", Candidates: applyMergeCandidates("apply-merge-patch"), Check: checkPatched},
	{Name: "长 JSON 文档的 JSON Patch 生成", Candidates: jsonPatchCandidates("long-json-patch"), Check: checkJSONPatch},
	{Name: "长 JSON 文档的 JSON Patch 应用", Candidates: applyPatchCandidates("long-apply-json-patch"), Check: checkPatched},
	{Name: "长 JSON 文档的 Merge Patch 生成", Candidates: mergePatchCandidates("long-merge-patch"), Check: checkMergePatch},
	{Name: "长 JSON 文档的 Merge Patch 应用", Candidates: applyMergeCandidates("long-apply-merge-patch"), Check: checkPatched},
}
