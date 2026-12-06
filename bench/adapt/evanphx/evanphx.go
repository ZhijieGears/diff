package evanphx

import (
	jsonpatch "github.com/evanphx/json-patch/v5"

	"github.com/ZhijieGears/diff/v2/bench/kit"
)

func ApplyPatch(in any) any {
	p := kit.PairOf(in)
	patch, err := jsonpatch.DecodePatch(p.B)
	if err != nil {
		return kit.Failed
	}
	out, err := patch.Apply(p.A)
	if err != nil {
		return kit.Failed
	}
	return string(out)
}

func MergePatch(in any) any {
	p := kit.PairOf(in)
	out, err := jsonpatch.CreateMergePatch(p.A, p.B)
	if err != nil {
		return kit.Failed
	}
	return string(out)
}

func ApplyMerge(in any) any {
	p := kit.PairOf(in)
	out, err := jsonpatch.MergePatch(p.A, p.B)
	if err != nil {
		return kit.Failed
	}
	return string(out)
}
