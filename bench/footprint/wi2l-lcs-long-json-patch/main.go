package main

import (
	"github.com/ZhijieGears/diff/v2/bench/adapt/own"
	"github.com/ZhijieGears/diff/v2/bench/adapt/wi2l"
	"github.com/ZhijieGears/diff/v2/bench/footprint/measure"
)

func main() { measure.Run("长 JSON 文档的 JSON Patch 生成", own.PreparePair, wi2l.PatchLCS) }
