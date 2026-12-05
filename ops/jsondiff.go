package ops

import (
	"strconv"
	"strings"
)

const DiffNullValue = "null_value"

var DiffProblems = []string{DiffNullValue}

// escapePointer escapes a member name as a JSON Pointer reference token (RFC 6901 section 3).
func escapePointer(k string) string {
	if !strings.ContainsAny(k, "~/") {
		return k
	}
	var b strings.Builder
	b.Grow(len(k) + 2)
	for i := 0; i < len(k); i++ {
		switch k[i] {
		case '~':
			b.WriteString("~0")
		case '/':
			b.WriteString("~1")
		default:
			b.WriteByte(k[i])
		}
	}
	return b.String()
}

func patchOperation(op, path string, v any, withValue bool) *object {
	o := newObject()
	o.set("op", op)
	o.set("path", path)
	if withValue {
		o.set("value", v)
	}
	return o
}

func diffValues(path string, a, b any, out []any) []any {
	if equalJSON(a, b) {
		return out
	}
	oa, okA := a.(*object)
	ob, okB := b.(*object)
	if okA && okB {
		for _, k := range oa.keys {
			p := path + "/" + escapePointer(k)
			if w, ok := ob.vals[k]; ok {
				out = diffValues(p, oa.vals[k], w, out)
			} else {
				out = append(out, patchOperation("remove", p, nil, false))
			}
		}
		for _, k := range ob.keys {
			if _, ok := oa.vals[k]; !ok {
				out = append(out, patchOperation("add", path+"/"+escapePointer(k), ob.vals[k], true))
			}
		}
		return out
	}
	aa, okA := a.([]any)
	ab, okB := b.([]any)
	if okA && okB {
		return diffArrays(path, aa, ab, out)
	}
	return append(out, patchOperation("replace", path, b, true))
}

func diffArrays(path string, a, b []any, out []any) []any {
	ids := tokenIDs{}
	ka, kb := make([]rune, len(a)), make([]rune, len(b))
	for i, v := range a {
		ka[i] = ids.of(key(v))
	}
	for i, v := range b {
		kb[i] = ids.of(key(v))
	}
	at := func(i int) string { return path + "/" + strconv.Itoa(i) }
	idx, oi, ni, del, ins := 0, 0, 0, 0, 0
	flush := func() {
		pair := min(del, ins)
		for k := range pair {
			out = diffValues(at(idx), a[oi+k], b[ni+k], out)
			idx++
		}
		for range del - pair {
			out = append(out, patchOperation("remove", at(idx), nil, false))
		}
		for k := pair; k < ins; k++ {
			out = append(out, patchOperation("add", at(idx), b[ni+k], true))
			idx++
		}
		oi += del
		ni += ins
		del, ins = 0, 0
	}
	for _, e := range diffMain(ka, kb, false) {
		switch e.op {
		case opDelete:
			del += len(e.text)
		case opInsert:
			ins += len(e.text)
		case opEqual:
			flush()
			idx += len(e.text)
			oi += len(e.text)
			ni += len(e.text)
		}
	}
	flush()
	return out
}

func hasNullMember(v any) bool {
	o, ok := v.(*object)
	if !ok {
		return false
	}
	for _, k := range o.keys {
		if w := o.vals[k]; w == nil || hasNullMember(w) {
			return true
		}
	}
	return false
}

func mergeDiff(a, b any) (any, bool) {
	ob, okB := b.(*object)
	if !okB {
		return b, true
	}
	oa, okA := a.(*object)
	if !okA {
		return b, !hasNullMember(b)
	}
	p := newObject()
	for _, k := range oa.keys {
		if _, ok := ob.vals[k]; !ok {
			p.set(k, nil)
		}
	}
	for _, k := range ob.keys {
		w := ob.vals[k]
		v, had := oa.vals[k]
		switch {
		case had && equalJSON(v, w):
			continue
		case w == nil:
			return nil, false
		}
		if !had {
			v = nil
		}
		sub, ok := mergeDiff(v, w)
		if !ok {
			return nil, false
		}
		p.set(k, sub)
	}
	return p, true
}

type DiffResult struct {
	Patch   []byte
	Problem string
}

func DiffJSON(old, new []byte, merge bool) (DiffResult, error) {
	a, err := parseJSON(old)
	if err != nil {
		return DiffResult{}, err
	}
	b, err := parseJSON(new)
	if err != nil {
		return DiffResult{}, err
	}
	if !merge {
		return DiffResult{Patch: encodeJSON(diffValues("", a, b, []any{}))}, nil
	}
	p, ok := mergeDiff(a, b)
	if !ok {
		return DiffResult{Problem: DiffNullValue}, nil
	}
	return DiffResult{Patch: encodeJSON(p)}, nil
}

func mergePatch(target, patch any) any {
	p, ok := patch.(*object)
	if !ok {
		return patch
	}
	t, ok := target.(*object)
	if !ok {
		t = newObject()
	}
	for _, k := range p.keys {
		if v := p.vals[k]; v == nil {
			t.remove(k)
		} else {
			cur, _ := t.get(k)
			t.set(k, mergePatch(cur, v))
		}
	}
	return t
}

func ApplyMergePatch(document, patch []byte) ([]byte, error) {
	d, err := parseJSON(document)
	if err != nil {
		return nil, err
	}
	p, err := parseJSON(patch)
	if err != nil {
		return nil, err
	}
	return encodeJSON(mergePatch(d, p)), nil
}
