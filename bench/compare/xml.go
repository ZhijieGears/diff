package compare

import (
	"strconv"

	"github.com/ZhijieGears/diff/v2/ops"
)

func xmlDiffWant(c map[string]any) string {
	if p, ok := res(c)["problem"].(string); ok {
		return p
	}
	return str(res(c)["patch"])
}

func ownXMLDiff(c map[string]any) string {
	r := ops.DiffXML(str(param(c, "old")), str(param(c, "new")), param(c, "whitespace") == "ignore")
	if r.Problem != "" {
		return r.Problem
	}
	return r.Patch
}

func xmlPatchWant(c map[string]any) string {
	if res(c)["ok"] == true {
		return str(res(c)["document"])
	}
	i, ok := res(c)["index"].(float64)
	if !ok {
		i = -1
	}
	return str(res(c)["problem"]) + "@" + strconv.Itoa(int(i))
}

func ownXMLPatch(c map[string]any) string {
	r := ops.ApplyXMLPatch(str(param(c, "document")), str(param(c, "patch")))
	if r.Problem != "" {
		return r.Problem + "@" + strconv.Itoa(r.Index)
	}
	return r.Document
}

var xmlParts = []Part{
	{"XML 的语义差异", "tests/cases/diff-xml.json", all, xmlDiffWant, []Candidate{{Own, ownXMLDiff, "own"}}, nil},
	{"XML 补丁的应用", "tests/cases/apply-xml-patch.json", all, xmlPatchWant, []Candidate{{Own, ownXMLPatch, "own"}}, nil},
}
