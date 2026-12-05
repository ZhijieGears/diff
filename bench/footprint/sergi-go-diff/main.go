package main

import (
	"github.com/ZhijieGears/diff/ops"

	"github.com/ZhijieGears/diff/bench/compare"
	"github.com/ZhijieGears/diff/bench/footprint/measure"
)

func main() {
	measure.Run(func(old, new string) {
		compare.SergiTokens(ops.Paragraphs, old, new)
		compare.SergiTokens(ops.Words, old, new)
		compare.SergiChars(old, new)
	})
}
