package kit

import "encoding/json"

type Segment struct {
	Op      string  `json:"op"`
	Text    string  `json:"text"`
	OldText *string `json:"old_text,omitempty"`
}

type Texts struct {
	Request     map[string]any
	Old, New    string
	Granularity string
}

func Request(c map[string]any) map[string]any {
	r, _ := c["request"].(map[string]any)
	return r
}

func Str(v any) string {
	s, _ := v.(string)
	return s
}

func PrepareTexts(c map[string]any) any {
	r := Request(c)
	g := Str(r["granularity"])
	if g == "" {
		g = "char"
	}
	return Texts{Request: r, Old: Str(r["old"]), New: Str(r["new"]), Granularity: g}
}

func TextsOf(in any) Texts {
	t, _ := in.(Texts)
	return t
}

func Merged(segs []Segment) []Segment {
	out := []Segment{}
	for _, s := range segs {
		if s.Text == "" && s.OldText == nil {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Op == s.Op && s.OldText == nil && out[n-1].OldText == nil {
			out[n-1].Text += s.Text
			continue
		}
		out = append(out, s)
	}
	return out
}

func Raw(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func Fields(c map[string]any, names ...string) [][]byte {
	r := Request(c)
	out := make([][]byte, len(names))
	for i, n := range names {
		out[i] = Raw(r[n])
	}
	return out
}

type Pair struct{ A, B []byte }

func PreparePair(a, b string) func(c map[string]any) any {
	return func(c map[string]any) any {
		f := Fields(c, a, b)
		return Pair{f[0], f[1]}
	}
}

func PairOf(in any) Pair {
	p, _ := in.(Pair)
	return p
}

const Failed = "error"
