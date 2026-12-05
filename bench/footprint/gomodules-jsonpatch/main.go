package main

import (
	"github.com/ZhijieGears/diff/bench/compare"
	"github.com/ZhijieGears/diff/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		if _, ok := r["old"]; ok {
			compare.GomodulesPatch(r["old"], r["new"])
		}
	})
}
