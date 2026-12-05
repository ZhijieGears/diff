package main

import (
	"github.com/ZhijieGears/diff/gen"
	"github.com/ZhijieGears/diff/ops"

	"github.com/ZhijieGears/diff/bench/footprint/measure"
)

func main() {
	measure.Run(func(old, new string) {
		for _, g := range gen.TextDiffRequestGranularity("").AllValues() {
			for _, w := range gen.TextDiffRequestWhitespace("").AllValues() {
				ops.DiffText(ops.TextOptions{Granularity: g, Whitespace: w, IgnoreCase: true, IgnoreWidth: true}, old, new)
			}
		}
	})
}
