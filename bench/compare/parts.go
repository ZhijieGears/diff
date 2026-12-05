package compare

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Candidate struct {
	Name      string
	Run       func(c map[string]any) string
	Footprint string
}

const Own = "自己写"

type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Want       func(c map[string]any) string
	Candidates []Candidate
	Check      func(c map[string]any, out string) string
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func req(c map[string]any) map[string]any {
	r, _ := c["request"].(map[string]any)
	return r
}

func res(c map[string]any) map[string]any {
	r, _ := c["result"].(map[string]any)
	return r
}

func rawOf(c map[string]any, k string) []byte {
	r, _ := c["raw"].(map[string][]byte)
	return r[k]
}

func param(c map[string]any, k string) any { return req(c)[k] }

func granularity(g string) func(map[string]any) bool {
	return func(c map[string]any) bool {
		want := param(c, "granularity")
		if want == nil {
			want = "char"
		}
		return want == g && !ignores(c)
	}
}

func ignores(c map[string]any) bool {
	p := req(c)
	return p["whitespace"] != nil || p["ignore_case"] != nil || p["ignore_width"] != nil
}

type segment struct {
	Op      string  `json:"op"`
	Text    string  `json:"text"`
	OldText *string `json:"old_text,omitempty"`
}

func expected(c map[string]any) []segment {
	b, _ := json.Marshal(res(c)["segments"])
	var out []segment
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

func exact(segs []segment) string {
	b, err := json.Marshal(segs)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func wantExact(c map[string]any) string { return exact(expected(c)) }

func edits(split func(string) []string, old, new string, segs []segment) string {
	a, b := split(old), split(new)
	ai, bi, n := 0, 0, 0
	take := func(toks []string, i *int, text string) int {
		k := 0
		for text != "" {
			if *i >= len(toks) || !strings.HasPrefix(text, toks[*i]) {
				return -1
			}
			text = text[len(toks[*i]):]
			*i++
			k++
		}
		return k
	}
	for _, s := range segs {
		switch s.Op {
		case "equal":
			if take(a, &ai, s.Text) < 0 || take(b, &bi, s.Text) < 0 {
				return "invalid"
			}
		case "delete", "insert":
			toks, i := a, &ai
			if s.Op == "insert" {
				toks, i = b, &bi
			}
			k := take(toks, i, s.Text)
			if k < 0 {
				return "invalid"
			}
			n += k
		}
	}
	if ai != len(a) || bi != len(b) {
		return "invalid"
	}
	return strconv.Itoa(n)
}

func minimal(split func(string) []string) func(map[string]any) string {
	return func(c map[string]any) string {
		return edits(split, str(req(c)["old"]), str(req(c)["new"]), expected(c))
	}
}

func merged(segs []segment) []segment {
	out := []segment{}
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

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}
