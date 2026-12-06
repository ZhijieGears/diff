package cases

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
)

// Long is two versions of a generated JSON document of 200 order records (about 50 KB), with the JSON Patch and
// the Merge Patch that turn one into the other written as the changes are made: about 2% of the records removed,
// 2% added, 8% with another status, 4% with a line added and 2% with a field added.
type Long struct {
	Old, New, JSONPatch, MergePatch any
}

var words = strings.Fields("order invoice customer supplier amount tax total paid open closed shipped returned draft")

var LongJSON = sync.OnceValue(func() Long {
	r := rand.New(rand.NewPCG(20261205, 0))
	pick := func() string { return words[r.IntN(len(words))] }
	item := func() map[string]any {
		return map[string]any{
			"sku": fmt.Sprintf("SKU-%d", 1000+r.IntN(9000)), "qty": 1 + r.IntN(50),
			"price": fmt.Sprintf("%.2f", float64(1+r.IntN(99999))/100),
		}
	}
	record := func(i int) map[string]any {
		lines := make([]any, 1+r.IntN(5))
		for k := range lines {
			lines[k] = item()
		}
		tags := make([]any, r.IntN(4))
		for k := range tags {
			tags[k] = pick()
		}
		rec := map[string]any{
			"id": i, "status": pick(), "lines": lines, "tags": tags,
			"customer": map[string]any{"name": strings.ToUpper(pick()[:1]) + pick()[1:], "country": []string{"CN", "ES", "DE", "US"}[r.IntN(4)]},
		}
		if r.Float64() < 0.7 {
			rec["note"] = strings.Join([]string{pick(), pick(), pick()}, " ")
		}
		return rec
	}
	var old []map[string]any
	for i := range 200 {
		old = append(old, record(i))
	}
	ops := []any{map[string]any{"op": "replace", "path": "/version", "value": 2}}
	var nu []any
	for _, o := range old {
		x := r.Float64()
		at := fmt.Sprintf("/records/%d", len(nu))
		if x < 0.02 {
			ops = append(ops, map[string]any{"op": "remove", "path": at})
			continue
		}
		rec := clone(o)
		switch {
		case x < 0.04:
			added := record(1000 + len(nu))
			ops = append(ops, map[string]any{"op": "add", "path": at, "value": added})
			nu = append(nu, added)
		case x < 0.12:
			rec["status"] = pick()
			ops = append(ops, map[string]any{"op": "replace", "path": at + "/status", "value": rec["status"]})
		case x < 0.16:
			it := item()
			lines, _ := rec["lines"].([]any)
			rec["lines"] = append(lines, it)
			ops = append(ops, map[string]any{"op": "add", "path": at + "/lines/-", "value": it})
		case x < 0.18:
			vat := fmt.Sprintf("X%d", 10_000_000+r.IntN(90_000_000))
			customer, _ := rec["customer"].(map[string]any)
			customer["vat"] = vat
			ops = append(ops, map[string]any{"op": "add", "path": at + "/customer/vat", "value": vat})
		}
		nu = append(nu, rec)
	}
	n := map[string]any{"version": 2, "records": nu}
	return Long{
		Old: asJSON(map[string]any{"version": 1, "records": old}), New: asJSON(n), JSONPatch: asJSON(ops), MergePatch: asJSON(n),
	}
})

func clone(v map[string]any) map[string]any {
	var out map[string]any
	decode(v, &out)
	return out
}

func decode(v, out any) {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.UseNumber()
	if err := d.Decode(out); err != nil {
		panic(err)
	}
}

func asJSON(v any) any {
	var out any
	decode(v, &out)
	return out
}

func (l Long) Diff(merge bool) map[string]any {
	r := map[string]any{"old": l.Old, "new": l.New}
	if merge {
		r["format"] = "merge-patch"
	}
	return map[string]any{"note": "long JSON document", "request": r}
}

func (l Long) ApplyPatch() map[string]any {
	return map[string]any{"note": "long JSON document", "request": map[string]any{"document": l.Old, "patch": l.JSONPatch}, "ok": true, "document": l.New}
}

func (l Long) ApplyMerge() map[string]any {
	return map[string]any{"note": "long JSON document", "request": map[string]any{"document": l.Old, "patch": l.MergePatch}, "document": l.New}
}
