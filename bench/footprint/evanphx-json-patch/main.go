package main

import (
	jsonpatch "github.com/evanphx/json-patch/v5"

	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		if _, ok := r["old"]; ok {
			_, _ = jsonpatch.CreateMergePatch(r["old"], r["new"])
		}
		if _, ok := r["document"]; ok {
			if p, err := jsonpatch.DecodePatch(r["patch"]); err == nil {
				_, _ = p.Apply(r["document"])
			}
			_, _ = jsonpatch.MergePatch(r["document"], r["patch"])
		}
	})
}
