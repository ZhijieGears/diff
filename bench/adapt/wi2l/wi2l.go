package wi2l

import (
	"github.com/wI2L/jsondiff"

	"github.com/ZhijieGears/diff/v2/bench/kit"
)

func Patch(in any) any {
	p := kit.PairOf(in)
	d, err := jsondiff.CompareJSON(p.A, p.B)
	if err != nil {
		return kit.Failed
	}
	return string(kit.Raw(d))
}

func PatchLCS(in any) any {
	p := kit.PairOf(in)
	d, err := jsondiff.CompareJSON(p.A, p.B, jsondiff.LCS())
	if err != nil {
		return kit.Failed
	}
	return string(kit.Raw(d))
}
