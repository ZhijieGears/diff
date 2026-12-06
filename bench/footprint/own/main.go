package main

import (
	"github.com/ZhijieGears/diff/v2/gen"
	"github.com/ZhijieGears/diff/v2/ops"

	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		if len(r["old"]) > 0 && r["old"][0] == '"' {
			for _, g := range gen.TextDiffRequestGranularity("").AllValues() {
				for _, w := range gen.TextDiffRequestWhitespace("").AllValues() {
					ops.DiffText(ops.TextOptions{Granularity: g, Whitespace: w, IgnoreCase: true, IgnoreWidth: true}, r.Text("old"), r.Text("new"))
				}
			}
		}
		if _, ok := r["old"]; ok {
			_, _ = ops.DiffJSON(r["old"], r["new"], false)
			_, _ = ops.DiffJSON(r["old"], r["new"], true)
		}
		if _, ok := r["document"]; ok {
			_, _ = ops.ApplyMergePatch(r["document"], r["patch"])
			var list [][]byte
			_ = measure.Each(r["patch"], func(b []byte) { list = append(list, b) })
			_, _ = ops.ApplyJSONPatch(r["document"], list)
		}
	})
}
