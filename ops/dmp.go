package ops

import (
	"slices"
	"unicode"
)

// A port of diff-match-patch 20241021 (https://github.com/google/diff-match-patch, Python version) on rune slices,
// with Diff_Timeout 0, under which diff_halfMatch is not used; its time limit is replaced by bisectLimit.

type op int8

const (
	opDelete op = -1
	opEqual  op = 0
	opInsert op = 1
)

type edit struct {
	op   op
	text []rune
}

const bisectLimit = 4096

func cat(a, b []rune) []rune {
	out := make([]rune, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}

func commonPrefix(a, b []rune) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func commonSuffix(a, b []rune) int {
	n := min(len(a), len(b))
	for i := 1; i <= n; i++ {
		if a[len(a)-i] != b[len(b)-i] {
			return i - 1
		}
	}
	return n
}

func index(hay, needle []rune) int {
	n := len(needle)
	switch {
	case n == 0:
		return 0
	case n > len(hay):
		return -1
	}
	const base = 16777619
	var hn, hh, pow uint32 = 0, 0, 1
	for i := range n {
		hn = hn*base + uint32(needle[i]) //nolint:gosec // a hash: wrapping is intended
		hh = hh*base + uint32(hay[i])    //nolint:gosec // a hash: wrapping is intended
		if i > 0 {
			pow *= base
		}
	}
	for i := 0; ; i++ {
		if hh == hn && slices.Equal(hay[i:i+n], needle) {
			return i
		}
		if i+n >= len(hay) {
			return -1
		}
		hh = (hh-uint32(hay[i])*pow)*base + uint32(hay[i+n]) //nolint:gosec // a hash: wrapping is intended
	}
}

func diffMain(a, b []rune, checklines bool) []edit {
	if slices.Equal(a, b) {
		if len(a) > 0 {
			return []edit{{opEqual, a}}
		}
		return nil
	}
	p := commonPrefix(a, b)
	prefix := a[:p]
	a, b = a[p:], b[p:]
	s := commonSuffix(a, b)
	suffix := a[len(a)-s:]
	a, b = a[:len(a)-s], b[:len(b)-s]
	diffs := compute(a, b, checklines)
	if len(prefix) > 0 {
		diffs = slices.Insert(diffs, 0, edit{opEqual, prefix})
	}
	if len(suffix) > 0 {
		diffs = append(diffs, edit{opEqual, suffix})
	}
	return cleanupMerge(diffs)
}

func compute(a, b []rune, checklines bool) []edit {
	if len(a) == 0 {
		return []edit{{opInsert, b}}
	}
	if len(b) == 0 {
		return []edit{{opDelete, a}}
	}
	long, short, o := b, a, opInsert
	if len(a) > len(b) {
		long, short, o = a, b, opDelete
	}
	if i := index(long, short); i >= 0 {
		return []edit{{o, long[:i]}, {opEqual, short}, {o, long[i+len(short):]}}
	}
	if len(short) == 1 {
		return []edit{{opDelete, a}, {opInsert, b}}
	}
	if checklines && len(a) > 100 && len(b) > 100 {
		return lineMode(a, b)
	}
	return bisect(a, b)
}

type lineTable struct {
	ids   map[string]rune
	lines [][]rune
}

func (t *lineTable) encode(text []rune) []rune {
	var out []rune
	for start := 0; start < len(text); {
		end := start
		for end < len(text) && text[end] != '\n' {
			end++
		}
		if end < len(text) {
			end++
		}
		line := text[start:end]
		k := string(line)
		id, ok := t.ids[k]
		if !ok {
			id = rune(len(t.lines)) //nolint:gosec // at most one line per character of a text the contract limits
			t.ids[k] = id
			t.lines = append(t.lines, line)
		}
		out = append(out, id)
		start = end
	}
	return out
}

func (t *lineTable) decode(diffs []edit) {
	for i, d := range diffs {
		var text []rune
		for _, id := range d.text {
			text = append(text, t.lines[id]...)
		}
		diffs[i].text = text
	}
}

func lineMode(a, b []rune) []edit {
	t := &lineTable{ids: map[string]rune{}, lines: [][]rune{nil}}
	ea, eb := t.encode(a), t.encode(b)
	diffs := diffMain(ea, eb, false)
	t.decode(diffs)
	diffs = cleanupSemantic(diffs)

	diffs = append(diffs, edit{opEqual, nil})
	var out, pending []edit
	var del, ins []rune
	nd, ni := 0, 0
	for _, d := range diffs {
		switch d.op {
		case opInsert:
			ni++
			ins = cat(ins, d.text)
			pending = append(pending, d)
			continue
		case opDelete:
			nd++
			del = cat(del, d.text)
			pending = append(pending, d)
			continue
		case opEqual:
		}
		if nd >= 1 && ni >= 1 {
			out = append(out, diffMain(del, ins, false)...)
		} else {
			out = append(out, pending...)
		}
		nd, ni, del, ins, pending = 0, 0, nil, nil, nil
		out = append(out, d)
	}
	return out[:len(out)-1]
}

func bisect(a, b []rune) []edit {
	n, m := len(a), len(b)
	maxD := (n + m + 1) / 2
	off := maxD
	vlen := 2 * maxD
	v1 := make([]int, vlen)
	v2 := make([]int, vlen)
	for i := range v1 {
		v1[i], v2[i] = -1, -1
	}
	v1[off+1], v2[off+1] = 0, 0
	delta := n - m
	front := delta%2 != 0
	k1start, k1end, k2start, k2end := 0, 0, 0, 0
	for d := 0; d < maxD && d < bisectLimit; d++ {
		for k1 := -d + k1start; k1 <= d-k1end; k1 += 2 {
			k1off := off + k1
			var x1 int
			if k1 == -d || (k1 != d && v1[k1off-1] < v1[k1off+1]) {
				x1 = v1[k1off+1]
			} else {
				x1 = v1[k1off-1] + 1
			}
			y1 := x1 - k1
			for x1 < n && y1 < m && a[x1] == b[y1] {
				x1++
				y1++
			}
			v1[k1off] = x1
			switch {
			case x1 > n:
				k1end += 2
			case y1 > m:
				k1start += 2
			case front:
				k2off := off + delta - k1
				if k2off >= 0 && k2off < vlen && v2[k2off] != -1 && x1 >= n-v2[k2off] {
					return bisectSplit(a, b, x1, y1)
				}
			}
		}
		for k2 := -d + k2start; k2 <= d-k2end; k2 += 2 {
			k2off := off + k2
			var x2 int
			if k2 == -d || (k2 != d && v2[k2off-1] < v2[k2off+1]) {
				x2 = v2[k2off+1]
			} else {
				x2 = v2[k2off-1] + 1
			}
			y2 := x2 - k2
			for x2 < n && y2 < m && a[n-x2-1] == b[m-y2-1] {
				x2++
				y2++
			}
			v2[k2off] = x2
			switch {
			case x2 > n:
				k2end += 2
			case y2 > m:
				k2start += 2
			case !front:
				k1off := off + delta - k2
				if k1off >= 0 && k1off < vlen && v1[k1off] != -1 {
					x1 := v1[k1off]
					y1 := off + x1 - k1off
					if x1 >= n-x2 {
						return bisectSplit(a, b, x1, y1)
					}
				}
			}
		}
	}
	return []edit{{opDelete, a}, {opInsert, b}}
}

func bisectSplit(a, b []rune, x, y int) []edit {
	return append(diffMain(a[:x], b[:y], false), diffMain(a[x:], b[y:], false)...)
}

func cleanupMerge(diffs []edit) []edit {
	diffs = append(diffs, edit{opEqual, nil})
	p := 0
	nd, ni := 0, 0
	for p < len(diffs) {
		switch diffs[p].op {
		case opInsert:
			ni++
			p++
			continue
		case opDelete:
			nd++
			p++
			continue
		case opEqual:
		}
		switch {
		case nd+ni > 1:
			del, ins := joined(diffs[p-nd-ni:p], opDelete), joined(diffs[p-nd-ni:p], opInsert)
			if nd != 0 && ni != 0 {
				if c := commonPrefix(ins, del); c != 0 {
					x := p - nd - ni - 1
					if x >= 0 && diffs[x].op == opEqual {
						diffs[x].text = cat(diffs[x].text, ins[:c])
					} else {
						diffs = slices.Insert(diffs, 0, edit{opEqual, ins[:c]})
						p++
					}
					ins, del = ins[c:], del[c:]
				}
				if c := commonSuffix(ins, del); c != 0 {
					diffs[p].text = cat(ins[len(ins)-c:], diffs[p].text)
					ins, del = ins[:len(ins)-c], del[:len(del)-c]
				}
			}
			var repl []edit
			if len(del) != 0 {
				repl = append(repl, edit{opDelete, del})
			}
			if len(ins) != 0 {
				repl = append(repl, edit{opInsert, ins})
			}
			p -= nd + ni
			diffs = slices.Replace(diffs, p, p+nd+ni, repl...)
			p += len(repl) + 1
		case p != 0 && diffs[p-1].op == opEqual:
			diffs[p-1].text = cat(diffs[p-1].text, diffs[p].text)
			diffs = slices.Delete(diffs, p, p+1)
		default:
			p++
		}
		nd, ni = 0, 0
	}
	if len(diffs[len(diffs)-1].text) == 0 {
		diffs = diffs[:len(diffs)-1]
	}

	changes := false
	for p = 1; p < len(diffs)-1; p++ {
		prev, cur, next := diffs[p-1], diffs[p], diffs[p+1]
		if prev.op != opEqual || next.op != opEqual {
			continue
		}
		switch {
		case hasSuffix(cur.text, prev.text):
			if len(prev.text) != 0 {
				diffs[p].text = cat(prev.text, cur.text[:len(cur.text)-len(prev.text)])
				diffs[p+1].text = cat(prev.text, next.text)
			}
			diffs = slices.Delete(diffs, p-1, p)
			changes = true
		case hasPrefix(cur.text, next.text):
			diffs[p-1].text = cat(prev.text, next.text)
			diffs[p].text = cat(cur.text[len(next.text):], next.text)
			diffs = slices.Delete(diffs, p+1, p+2)
			changes = true
		}
	}
	if changes {
		return cleanupMerge(diffs)
	}
	return diffs
}

func joined(run []edit, o op) []rune {
	n, k := 0, 0
	for _, e := range run {
		if e.op == o {
			n += len(e.text)
			k++
		}
	}
	if k == 1 {
		for _, e := range run {
			if e.op == o {
				return e.text
			}
		}
	}
	out := make([]rune, 0, n)
	for _, e := range run {
		if e.op == o {
			out = append(out, e.text...)
		}
	}
	return out
}

func hasPrefix(s, p []rune) bool { return len(s) >= len(p) && slices.Equal(s[:len(p)], p) }
func hasSuffix(s, p []rune) bool { return len(s) >= len(p) && slices.Equal(s[len(s)-len(p):], p) }

func cleanupSemantic(diffs []edit) []edit {
	changes := false
	var equalities []int
	var lastEquality []rune
	hasLast := false
	ins1, del1, ins2, del2 := 0, 0, 0, 0
	for p := 0; p < len(diffs); p++ {
		if diffs[p].op == opEqual {
			equalities = append(equalities, p)
			ins1, ins2 = ins2, 0
			del1, del2 = del2, 0
			lastEquality, hasLast = diffs[p].text, true
			continue
		}
		if diffs[p].op == opInsert {
			ins2 += len(diffs[p].text)
		} else {
			del2 += len(diffs[p].text)
		}
		if hasLast && len(lastEquality) > 0 && len(lastEquality) <= max(ins1, del1) && len(lastEquality) <= max(ins2, del2) {
			e := equalities[len(equalities)-1]
			diffs = slices.Insert(diffs, e, edit{opDelete, lastEquality})
			diffs[e+1].op = opInsert
			equalities = equalities[:len(equalities)-1]
			if len(equalities) > 0 {
				equalities = equalities[:len(equalities)-1]
			}
			if len(equalities) > 0 {
				p = equalities[len(equalities)-1]
			} else {
				p = -1
			}
			ins1, del1, ins2, del2 = 0, 0, 0, 0
			lastEquality, hasLast = nil, false
			changes = true
		}
	}
	if changes {
		diffs = cleanupMerge(diffs)
	}
	diffs = cleanupSemanticLossless(diffs)

	for p := 1; p < len(diffs); p++ {
		if diffs[p-1].op != opDelete || diffs[p].op != opInsert {
			continue
		}
		del, ins := diffs[p-1].text, diffs[p].text
		o1, o2 := commonOverlap(del, ins), commonOverlap(ins, del)
		if o1 >= o2 {
			if 2*o1 >= len(del) || 2*o1 >= len(ins) {
				diffs = slices.Insert(diffs, p, edit{opEqual, ins[:o1]})
				diffs[p-1].text = del[:len(del)-o1]
				diffs[p+1].text = ins[o1:]
				p++
			}
		} else if 2*o2 >= len(del) || 2*o2 >= len(ins) {
			diffs = slices.Insert(diffs, p, edit{opEqual, del[:o2]})
			diffs[p-1] = edit{opInsert, ins[:len(ins)-o2]}
			diffs[p+1] = edit{opDelete, del[o2:]}
			p++
		}
		p++
	}
	return diffs
}

func commonOverlap(a, b []rune) int {
	la, lb := len(a), len(b)
	if la == 0 || lb == 0 {
		return 0
	}
	if la > lb {
		a = a[la-lb:]
	} else if la < lb {
		b = b[:la]
	}
	n := min(la, lb)
	if slices.Equal(a, b) {
		return n
	}
	best := 0
	for length := 1; ; {
		found := index(b, a[n-length:])
		if found == -1 {
			return best
		}
		length += found
		if found == 0 || slices.Equal(a[n-length:], b[:length]) {
			best = length
			length++
		}
	}
}

func isAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

func blankLineEnd(s []rune) bool {
	n := len(s)
	return n >= 2 && s[n-1] == '\n' && (s[n-2] == '\n' || n >= 3 && s[n-2] == '\r' && s[n-3] == '\n')
}

func blankLineStart(s []rune) bool {
	i := 0
	for range 2 {
		if i < len(s) && s[i] == '\r' {
			i++
		}
		if i >= len(s) || s[i] != '\n' {
			return false
		}
		i++
	}
	return true
}

func semanticScore(one, two []rune) int {
	if len(one) == 0 || len(two) == 0 {
		return 6
	}
	c1, c2 := one[len(one)-1], two[0]
	nonAlnum1, nonAlnum2 := !isAlnum(c1), !isAlnum(c2)
	space1 := nonAlnum1 && unicode.IsSpace(c1)
	space2 := nonAlnum2 && unicode.IsSpace(c2)
	break1 := space1 && (c1 == '\r' || c1 == '\n')
	break2 := space2 && (c2 == '\r' || c2 == '\n')
	switch {
	case break1 && blankLineEnd(one), break2 && blankLineStart(two):
		return 5
	case break1 || break2:
		return 4
	case nonAlnum1 && !space1 && space2:
		return 3
	case space1 || space2:
		return 2
	case nonAlnum1 || nonAlnum2:
		return 1
	}
	return 0
}

func cleanupSemanticLossless(diffs []edit) []edit {
	for p := 1; p < len(diffs)-1; p++ {
		if diffs[p-1].op != opEqual || diffs[p+1].op != opEqual {
			continue
		}
		eq1, ed, eq2 := diffs[p-1].text, diffs[p].text, diffs[p+1].text
		if c := commonSuffix(eq1, ed); c != 0 {
			common := ed[len(ed)-c:]
			eq1 = eq1[:len(eq1)-c]
			ed = cat(common, ed[:len(ed)-c])
			eq2 = cat(common, eq2)
		}
		best1, bestEd, best2 := eq1, ed, eq2
		bestScore := semanticScore(eq1, ed) + semanticScore(ed, eq2)
		for len(ed) > 0 && len(eq2) > 0 && ed[0] == eq2[0] {
			eq1 = cat(eq1, ed[:1])
			ed = cat(ed[1:], eq2[:1])
			eq2 = eq2[1:]
			if score := semanticScore(eq1, ed) + semanticScore(ed, eq2); score >= bestScore {
				bestScore, best1, bestEd, best2 = score, eq1, ed, eq2
			}
		}
		if slices.Equal(diffs[p-1].text, best1) {
			continue
		}
		if len(best1) > 0 {
			diffs[p-1].text = best1
		} else {
			diffs = slices.Delete(diffs, p-1, p)
			p--
		}
		diffs[p].text = bestEd
		if len(best2) > 0 {
			diffs[p+1].text = best2
		} else {
			diffs = slices.Delete(diffs, p+1, p+2)
			p--
		}
	}
	return diffs
}
