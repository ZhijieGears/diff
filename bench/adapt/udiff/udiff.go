package udiff

import (
	udiff "github.com/aymanbagabas/go-udiff"

	"github.com/ZhijieGears/diff/v2/bench/kit"
)

func fromEdits(old string, es []udiff.Edit) any {
	var out []kit.Segment
	pos := 0
	for _, e := range es {
		out = append(out, kit.Segment{Op: "equal", Text: old[pos:e.Start]},
			kit.Segment{Op: "delete", Text: old[e.Start:e.End]}, kit.Segment{Op: "insert", Text: e.New})
		pos = e.End
	}
	return map[string]any{"segments": kit.Merged(append(out, kit.Segment{Op: "equal", Text: old[pos:]}))}
}

func Lines(in any) any {
	t := kit.TextsOf(in)
	return fromEdits(t.Old, udiff.Lines(t.Old, t.New))
}

func Chars(in any) any {
	t := kit.TextsOf(in)
	return fromEdits(t.Old, udiff.Strings(t.Old, t.New))
}
