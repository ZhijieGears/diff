package compare

import "github.com/ZhijieGears/diff/v2/bench/adapt/own"

var xmlParts = []Part{
	{Name: "XML 的语义差异", Candidates: []Candidate{{Name: Own, Prepare: own.PrepareXMLDiff, Run: own.XMLDiff}}},
	{Name: "XML 补丁的应用", Candidates: []Candidate{{Name: Own, Prepare: own.PrepareXMLPatch, Run: own.XMLPatch}}},
}
