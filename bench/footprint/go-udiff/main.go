package main

import (
	"github.com/ZhijieGears/diff/bench/compare"
	"github.com/ZhijieGears/diff/bench/footprint/measure"
)

func main() {
	measure.Run(func(old, new string) {
		compare.UdiffLines(old, new)
		compare.UdiffChars(old, new)
	})
}
