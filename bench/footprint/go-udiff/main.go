package main

import (
	"github.com/ZhijieGears/diff/v2/bench/compare"
	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run(func(r measure.Request) {
		old, new := r.Text("old"), r.Text("new")
		compare.UdiffLines(old, new)
		compare.UdiffChars(old, new)
	})
}
