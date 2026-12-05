package ops

import (
	"errors"
	"strconv"
	"strings"
)

// ogen v1.27.0 generates no constants for an x-extensible-enum.
const (
	PatchInvalidOperation = "invalid_operation"
	PatchInvalidPointer   = "invalid_pointer"
	PatchPathMissing      = "path_missing"
	PatchIndexOutOfRange  = "index_out_of_range"
	PatchMoveIntoChild    = "move_into_child"
	PatchTestFailed       = "test_failed"
)

var PatchProblems = []string{
	PatchInvalidOperation, PatchInvalidPointer, PatchPathMissing, PatchIndexOutOfRange, PatchMoveIntoChild, PatchTestFailed,
}

type patchError string

func (e patchError) Error() string { return string(e) }

func parsePointer(p string) ([]string, error) {
	if p == "" {
		return nil, nil
	}
	if p[0] != '/' {
		return nil, patchError(PatchInvalidPointer)
	}
	toks := strings.Split(p[1:], "/")
	for i, t := range toks {
		if !strings.Contains(t, "~") {
			continue
		}
		var b strings.Builder
		for j := 0; j < len(t); j++ {
			if t[j] != '~' {
				b.WriteByte(t[j])
				continue
			}
			if j+1 == len(t) || t[j+1] != '0' && t[j+1] != '1' {
				return nil, patchError(PatchInvalidPointer)
			}
			b.WriteByte("~/"[t[j+1]-'0'])
			j++
		}
		toks[i] = b.String()
	}
	return toks, nil
}

func arrayIndex(tok string, n int, adding bool) (int, error) {
	if tok == "-" {
		if adding {
			return n, nil
		}
		return 0, patchError(PatchIndexOutOfRange)
	}
	if tok == "" || len(tok) > 1 && tok[0] == '0' || strings.TrimLeft(tok, "0123456789") != "" {
		return 0, patchError(PatchInvalidPointer)
	}
	i, err := strconv.Atoi(tok)
	if err != nil || i > n || i == n && !adding {
		return 0, patchError(PatchIndexOutOfRange)
	}
	return i, nil
}

func child(v any, tok string) (any, error) {
	switch x := v.(type) {
	case *object:
		if c, ok := x.get(tok); ok {
			return c, nil
		}
	case []any:
		i, err := arrayIndex(tok, len(x), false)
		if err != nil {
			return nil, err
		}
		return x[i], nil
	}
	return nil, patchError(PatchPathMissing)
}

func lookup(doc any, toks []string) (any, error) {
	for _, t := range toks {
		var err error
		if doc, err = child(doc, t); err != nil {
			return nil, err
		}
	}
	return doc, nil
}

// update replaces the value at toks with f of it, and gives back the new document.
func update(doc any, toks []string, f func(parent any, tok string) (any, error)) (any, error) {
	if len(toks) == 1 {
		return f(doc, toks[0])
	}
	c, err := child(doc, toks[0])
	if err != nil {
		return nil, err
	}
	nc, err := update(c, toks[1:], f)
	if err != nil {
		return nil, err
	}
	switch x := doc.(type) {
	case *object:
		x.vals[toks[0]] = nc
	case []any:
		i, _ := arrayIndex(toks[0], len(x), false)
		x[i] = nc
	}
	return doc, nil
}

func add(doc any, toks []string, v any) (any, error) {
	if len(toks) == 0 {
		return v, nil
	}
	return update(doc, toks, func(parent any, tok string) (any, error) {
		switch x := parent.(type) {
		case *object:
			x.set(tok, v)
			return x, nil
		case []any:
			i, err := arrayIndex(tok, len(x), true)
			if err != nil {
				return nil, err
			}
			x = append(x, nil)
			copy(x[i+1:], x[i:])
			x[i] = v
			return x, nil
		}
		return nil, patchError(PatchPathMissing)
	})
}

func remove(doc any, toks []string) (any, any, error) {
	var removed any
	if len(toks) == 0 {
		return nil, doc, nil
	}
	doc, err := update(doc, toks, func(parent any, tok string) (any, error) {
		switch x := parent.(type) {
		case *object:
			v, ok := x.get(tok)
			if !ok {
				return nil, patchError(PatchPathMissing)
			}
			removed = v
			x.remove(tok)
			return x, nil
		case []any:
			i, err := arrayIndex(tok, len(x), false)
			if err != nil {
				return nil, err
			}
			removed = x[i]
			return append(x[:i:i], x[i+1:]...), nil
		}
		return nil, patchError(PatchPathMissing)
	})
	return doc, removed, err
}

type patchOp struct {
	op, path, from string
	value          any
	hasValue       bool
}

func parseOp(raw []byte) (patchOp, error) {
	v, err := parseJSON(raw)
	o, ok := v.(*object)
	if err != nil || !ok {
		return patchOp{}, patchError(PatchInvalidOperation)
	}
	var p patchOp
	str := func(k string) (string, bool) {
		s, ok := o.vals[k].(string)
		return s, ok
	}
	if p.op, ok = str("op"); !ok {
		return p, patchError(PatchInvalidOperation)
	}
	if p.path, ok = str("path"); !ok {
		return p, patchError(PatchInvalidOperation)
	}
	p.value, p.hasValue = o.get("value")
	switch p.op {
	case "add", "replace", "test":
		if !p.hasValue {
			return p, patchError(PatchInvalidOperation)
		}
	case "move", "copy":
		if p.from, ok = str("from"); !ok {
			return p, patchError(PatchInvalidOperation)
		}
	case "remove":
	default:
		return p, patchError(PatchInvalidOperation)
	}
	return p, nil
}

func applyOp(doc any, p patchOp) (any, error) {
	toks, err := parsePointer(p.path)
	if err != nil {
		return nil, err
	}
	var from []string
	if p.op == "move" || p.op == "copy" {
		if from, err = parsePointer(p.from); err != nil {
			return nil, err
		}
	}
	switch p.op {
	case "add":
		return add(doc, toks, clone(p.value))
	case "remove":
		doc, _, err = remove(doc, toks)
		return doc, err
	case "replace":
		if len(toks) == 0 {
			return clone(p.value), nil
		}
		return update(doc, toks, func(parent any, tok string) (any, error) {
			switch x := parent.(type) {
			case *object:
				if _, ok := x.get(tok); ok {
					x.vals[tok] = clone(p.value)
					return x, nil
				}
			case []any:
				i, err := arrayIndex(tok, len(x), false)
				if err != nil {
					return nil, err
				}
				x[i] = clone(p.value)
				return x, nil
			}
			return nil, patchError(PatchPathMissing)
		})
	case "move":
		if p.from == p.path {
			_, err := lookup(doc, from)
			return doc, err
		}
		if strings.HasPrefix(p.path, p.from+"/") {
			return nil, patchError(PatchMoveIntoChild)
		}
		doc, v, err := remove(doc, from)
		if err != nil {
			return nil, err
		}
		return add(doc, toks, v)
	case "copy":
		v, err := lookup(doc, from)
		if err != nil {
			return nil, err
		}
		return add(doc, toks, clone(v))
	}
	v, err := lookup(doc, toks)
	if err != nil {
		return nil, err
	}
	if !equalJSON(v, p.value) {
		return nil, patchError(PatchTestFailed)
	}
	return doc, nil
}

type PatchResult struct {
	Document []byte
	Index    int
	Problem  string
}

func ApplyJSONPatch(document []byte, ops [][]byte) (PatchResult, error) {
	doc, err := parseJSON(document)
	if err != nil {
		return PatchResult{}, err
	}
	doc = clone(doc)
	for i, raw := range ops {
		p, err := parseOp(raw)
		if err == nil {
			doc, err = applyOp(doc, p)
		}
		var pe patchError
		if errors.As(err, &pe) {
			return PatchResult{Index: i, Problem: string(pe)}, nil
		}
	}
	return PatchResult{Document: encodeJSON(doc)}, nil
}
