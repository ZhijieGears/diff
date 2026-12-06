package difflib

import (
	"strings"

	"github.com/pmezard/go-difflib/difflib"

	"github.com/ZhijieGears/diff/v2/bench/kit"
	"github.com/ZhijieGears/diff/v2/ops"
)

func tokens(split func(string) []string, old, new string) any {
	a, b := split(old), split(new)
	var out []kit.Segment
	for _, oc := range difflib.NewMatcher(a, b).GetOpCodes() {
		switch oc.Tag {
		case 'e':
			out = append(out, kit.Segment{Op: "equal", Text: strings.Join(b[oc.J1:oc.J2], "")})
		case 'd', 'r', 'i':
			out = append(out, kit.Segment{Op: "delete", Text: strings.Join(a[oc.I1:oc.I2], "")},
				kit.Segment{Op: "insert", Text: strings.Join(b[oc.J1:oc.J2], "")})
		}
	}
	return map[string]any{"segments": kit.Merged(out)}
}

func Paragraph(in any) any {
	t := kit.TextsOf(in)
	return tokens(ops.Paragraphs, t.Old, t.New)
}

func Word(in any) any {
	t := kit.TextsOf(in)
	return tokens(ops.Words, t.Old, t.New)
}
