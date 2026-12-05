package ops

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func rnode(r *rand.Rand, depth int, b *strings.Builder) {
	switch x := r.IntN(10); {
	case x < 3:
		b.WriteString([]string{"a", "b", " ", "\n  ", "x&lt;y"}[r.IntN(5)])
	case x == 3:
		b.WriteString("<!--c" + string(rune('0'+r.IntN(2))) + "-->")
	case x == 4:
		b.WriteString("<?pi d" + string(rune('0'+r.IntN(2))) + "?>")
	default:
		names := []string{"e", "f", "p:e", "q:g", "z:g", "p:e"}
		n := names[r.IntN(len(names))]
		b.WriteString("<" + n)
		if r.IntN(2) == 0 {
			b.WriteString(` a="` + string(rune('0'+r.IntN(2))) + `"`)
		}
		if r.IntN(3) == 0 {
			b.WriteString(` p:b="1"`)
		}
		if r.IntN(4) == 0 {
			b.WriteString(` xmlns="urn:d` + string(rune('0'+r.IntN(2))) + `"`)
		} else if r.IntN(6) == 0 {
			b.WriteString(` xmlns=""`)
		}
		if r.IntN(6) == 0 {
			b.WriteString(` xmlns:p="urn:p` + string(rune('0'+r.IntN(2))) + `"`)
		}
		if r.IntN(8) == 0 {
			b.WriteString(` xmlns:z="urn:q"`)
		}
		b.WriteString(">")
		if depth > 0 {
			for range r.IntN(5) {
				rnode(r, depth-1, b)
			}
		}
		b.WriteString("</" + n + ">")
	}
}

func rdoc(r *rand.Rand) string {
	var b strings.Builder
	if r.IntN(2) == 0 {
		b.WriteString("<!--top-->")
	}
	root := []string{"r", "s", "q:r", "z:r"}[r.IntN(4)]
	b.WriteString("<" + root + ` xmlns:p="urn:p" xmlns:q="urn:q" xmlns:z="urn:q"`)
	if r.IntN(3) == 0 {
		b.WriteString(` xmlns="urn:d0"`)
	}
	b.WriteString(">")
	for range r.IntN(6) {
		rnode(r, 3, &b)
	}
	b.WriteString("</" + root + ">")
	if r.IntN(2) == 0 {
		b.WriteString("<?end?>")
	}
	return b.String()
}

func TestXMLPatchTurnsOldIntoNew(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 9))
	for range 5000 {
		a, b := rdoc(r), rdoc(r)
		for _, ignore := range []bool{false, true} {
			d := DiffXML(a, b, ignore)
			res := ApplyXMLPatch(a, d.Patch)
			if res.Problem != "" {
				t.Fatalf("old %s\nnew %s\npatch %s\napply: %s at %d", a, b, d.Patch, res.Problem, res.Index)
			}
			if rest := DiffXML(res.Document, b, ignore).Patch; rest != "<diff/>" {
				t.Fatalf("ignore %v\nold %s\nnew %s\npatch %s\npatched %s\nstill differs: %s", ignore, a, b, d.Patch, res.Document, rest)
			}
		}
	}
}
