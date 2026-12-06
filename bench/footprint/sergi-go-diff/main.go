package main

import (
	"github.com/ZhijieGears/diff/v2/ops"

	"github.com/ZhijieGears/diff/v2/bench/compare"
	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		old, new := r.Text("old"), r.Text("new")
		compare.SergiTokens(ops.Paragraphs, old, new)
		compare.SergiTokens(ops.Words, old, new)
		compare.SergiChars(old, new)
	})
}
