package main

import (
	"github.com/ZhijieGears/diff/v2/bench/adapt/evanphx"
	"github.com/ZhijieGears/diff/v2/bench/adapt/own"
	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() {
	measure.Run("长 JSON 文档的 Merge Patch 应用", own.PrepareApplyMerge, evanphx.ApplyMerge)
}
