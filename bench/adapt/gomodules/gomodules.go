package gomodules

import (
	"gomodules.xyz/jsonpatch/v2"

	"github.com/ZhijieGears/diff/v2/bench/kit"
)

func Patch(in any) any {
	p := kit.PairOf(in)
	d, err := jsonpatch.CreatePatch(p.A, p.B)
	if err != nil {
		return kit.Failed
	}
	return string(kit.Raw(d))
}
