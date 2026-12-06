package main

import (
	"github.com/ZhijieGears/diff/v2/bench/compare"
	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		if _, ok := r["old"]; ok {
			compare.GomodulesPatch(r["old"], r["new"])
		}
	})
}
