package main

import (
	"github.com/ZhijieGears/diff/ops"

	"github.com/ZhijieGears/diff/bench/compare"
	"github.com/ZhijieGears/diff/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		old, new := r.Text("old"), r.Text("new")
		compare.SergiTokens(ops.Paragraphs, old, new)
		compare.SergiTokens(ops.Words, old, new)
		compare.SergiChars(old, new)
	})
}
