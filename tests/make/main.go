// Command make writes tests/cases/diff-text.json: go run ./tests/make <dir> writes cases/diff-text.json under dir
// (go run ./tests/make tests from the repository root to update it).
//
// The cases without ignore options are the outputs of diff-match-patch 20241021 (Python,
// https://github.com/diff-match-patch-python/diff-match-patch) stored in tests/sources/diff-match-patch: each file
// names the reference, its version, the runtime and the settings it ran with, and every entry becomes one case. The
// cases with ignore options, the one with \r breaks and the ones past the 4096-step limit are written by hand here
// from the contract; none is taken from the implementation (launchpad docs/platform/gears.md section 2.4).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type segment struct {
	Op      string  `json:"op"`
	Text    string  `json:"text"`
	OldText *string `json:"old_text,omitempty"`
}

type request struct {
	Granularity string `json:"granularity,omitempty"`
	Whitespace  string `json:"whitespace,omitempty"`
	IgnoreCase  bool   `json:"ignore_case,omitempty"`
	IgnoreWidth bool   `json:"ignore_width,omitempty"`
	Old         string `json:"old"`
	New         string `json:"new"`
}

type textCase struct {
	Note     string    `json:"note,omitempty"`
	Source   string    `json:"source"`
	Request  request   `json:"request"`
	Segments []segment `json:"segments"`
}

type vectors struct {
	Reference struct {
		Name     string `json:"name"`
		Version  string `json:"version"`
		Runtime  string `json:"runtime"`
		Settings string `json:"settings"`
	} `json:"reference"`
	Entries []struct {
		Granularity string    `json:"granularity"`
		Old         string    `json:"old"`
		New         string    `json:"new"`
		Segments    []segment `json:"segments"`
	} `json:"entries"`
}

const (
	Long      = "long document"
	StepLimit = "past the 4096-step limit"
)

func eq(text string, old ...string) segment {
	s := segment{Op: "equal", Text: text}
	if len(old) == 1 {
		s.OldText = &old[0]
	}
	return s
}

func del(text string) segment { return segment{Op: "delete", Text: text} }

func ins(text string) segment { return segment{Op: "insert", Text: text} }

func byHand(note string, r request, segs ...segment) textCase {
	return textCase{Note: note, Source: "reference", Request: r, Segments: segs}
}

func ignoring() []textCase {
	ws := func(w, old, new string) request { return request{Whitespace: w, Old: old, New: new} }
	return []textCase{
		byHand("", ws("collapse", "a  b\tc ", "a b c"), eq("a b c", "a  b\tc ")),
		byHand("", ws("collapse", "ab", "a b"), eq("a"), ins(" "), eq("b")),
		byHand("", ws("collapse", "  a", "a"), del("  "), eq("a")),
		byHand("", ws("ignore", "合同 编号", "合同编号"), eq("合同编号", "合同 编号")),
		byHand("", ws("ignore", "price: 100", "price:120"), eq("price:1", "price: 1"), del("0"), ins("2"), eq("0")),
		byHand("", ws("ignore", "   ", "abc"), eq("", "   "), ins("abc")),
		byHand("", ws("ignore", "abc", "  "), eq("  ", ""), del("abc")),
		byHand("", ws("ignore", " ", "\t"), eq("\t", " ")),
		byHand("", request{IgnoreCase: true, Old: "Total Amount", New: "total amount"}, eq("total amount", "Total Amount")),
		byHand("", request{IgnoreCase: true, Old: "K", New: "k"}, eq("k", "K")),
		byHand("", request{IgnoreWidth: true, Old: "ＡＢＣ１２３　中文", New: "ABC123 中文"}, eq("ABC123 中文", "ＡＢＣ１２３　中文")),
		byHand("", request{IgnoreCase: true, IgnoreWidth: true, Old: "ＨＥＬＬＯ", New: "hello"}, eq("hello", "ＨＥＬＬＯ")),
		byHand("", request{Granularity: "paragraph", Whitespace: "collapse", Old: "Hello  world \nBye\n", New: "Hello world\nBye!\n"},
			eq("Hello world\n", "Hello  world \n"), del("Bye\n"), ins("Bye!\n")),
		byHand("", request{Granularity: "paragraph", Whitespace: "collapse", Old: "a\r\nb\r\n", New: "a\nb\n"}, eq("a\nb\n", "a\r\nb\r\n")),
		byHand("", request{Granularity: "word", Whitespace: "ignore", Old: "The  cat sat.", New: "The cat  sat"},
			eq("The cat  sat", "The  cat sat"), del(".")),
		byHand("", request{IgnoreWidth: true, Old: "！a～", New: "!a~"}, eq("!a~", "！a～")),
		byHand("", ws("collapse", "a\r\nb", "a\nb"), eq("a\nb", "a\r\nb")),
		byHand("", request{Granularity: "paragraph", Whitespace: "collapse", Old: "a b\n", New: "ab\n"}, del("a b\n"), ins("ab\n")),
		byHand("", request{Granularity: "paragraph", Whitespace: "collapse", Old: "a  b \nc", New: "a b\nc "}, eq("a b\nc ", "a  b \nc")),
		byHand("", request{Granularity: "word", Whitespace: "collapse", Old: "a  \nb", New: "a\nb"}, eq("a\nb", "a  \nb")),
		byHand("", request{Granularity: "word", Whitespace: "collapse", Old: "甲 乙", New: "甲乙"}, eq("甲"), del(" "), eq("乙")),
	}
}

// stepLimit gives, for each granularity, two texts whose fewest edits (100 a replaced by 100 b, 200 m kept, 100 c
// replaced by 9000 d) take a search of more than 4096 edit steps; the contract then reports the replaced stretch
// deleted and inserted whole, as diff-match-patch does when its time limit runs out (diff_bisect, "Diff took too
// long", https://github.com/google/diff-match-patch). The 200 m are more than the 100 edits before them, so its
// semantic cleanup keeps them in the fewest edits, and they are neither the end of the deletion nor the start of
// the insertion, so the cleanup's overlap step cannot find them again in the whole replacement.
func stepLimit() []textCase {
	var out []textCase
	for _, g := range []struct{ granularity, a, b, m, c, d string }{
		{"paragraph", "a\n", "b\n", "m\n", "c\n", "d\n"},
		{"word", "甲", "乙", "丙", "丁", "戊"},
		{"char", "a", "b", "m", "c", "d"},
	} {
		m := strings.Repeat(g.m, 200)
		old := strings.Repeat(g.a, 100) + m + strings.Repeat(g.c, 100)
		new := strings.Repeat(g.b, 100) + m + strings.Repeat(g.d, 9000)
		out = append(out, byHand(StepLimit, request{Granularity: g.granularity, Old: old, New: new}, del(old), ins(new)))
	}
	return out
}

func fromVectors(file, note string) ([]textCase, error) {
	root, err := os.OpenRoot(filepath.Join("tests", "sources", "diff-match-patch"))
	if err != nil {
		return nil, err
	}
	b, err := root.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var vs vectors
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&vs); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if r := vs.Reference; r.Name == "" || r.Version == "" || r.Runtime == "" || r.Settings == "" {
		return nil, fmt.Errorf("%s: the reference's name, version, runtime and settings must be given", file)
	}
	out := make([]textCase, len(vs.Entries))
	seen := map[request]bool{}
	for i, v := range vs.Entries {
		r := request{Granularity: v.Granularity, Old: v.Old, New: v.New}
		if seen[r] {
			return nil, fmt.Errorf("%s: entry %d repeats the texts of an earlier entry at granularity %q", file, i, v.Granularity)
		}
		seen[r] = true
		out[i] = textCase{Note: note, Source: "reference", Request: r, Segments: v.Segments}
	}
	return out, nil
}

// asWords writes short.json's paragraph case "A\nB\nC\nA\nB\nB\nA\n" with each paragraph as one Han character,
// which is a word of its own (UAX #29, https://www.unicode.org/reports/tr29/): diff-match-patch compares the units by
// identity only, so its segments are the same ones.
func asWords(short []textCase) (textCase, error) {
	han := strings.NewReplacer("A\n", "甲", "B\n", "乙", "C\n", "丙")
	for _, c := range short {
		if c.Request.Granularity == "paragraph" && c.Request.Old == "A\nB\nC\nA\nB\nB\nA\n" {
			w := textCase{
				Note: "paragraphs as words", Source: "reference",
				Request: request{Granularity: "word", Old: han.Replace(c.Request.Old), New: han.Replace(c.Request.New)},
			}
			for _, s := range c.Segments {
				w.Segments = append(w.Segments, segment{Op: s.Op, Text: han.Replace(s.Text)})
			}
			return w, nil
		}
	}
	return textCase{}, fmt.Errorf("short.json has no paragraph case A B C A B B A")
}

func diffText() (map[string]any, error) {
	short, err := fromVectors("short.json", "")
	if err != nil {
		return nil, err
	}
	long, err := fromVectors("long.json", Long)
	if err != nil {
		return nil, err
	}
	cases := append(short, ignoring()...)
	cases = append(cases, byHand("a break first", request{Granularity: "paragraph", Old: "\nx\ny", New: "\nx\nz"},
		eq("\nx\n"), del("y"), ins("z")))
	cases = append(cases, byHand("\\r alone is a paragraph break", request{Granularity: "paragraph", Old: "a\rb\rc", New: "a\rX\rc"},
		eq("a\r"), del("b\r"), ins("X\r"), eq("c")))
	words, err := asWords(short)
	if err != nil {
		return nil, err
	}
	cases = append(cases, words)
	cases = append(cases, stepLimit()...)
	cases = append(cases, long...)
	return map[string]any{
		"operation": "diffText",
		"note": "Without ignore options the segments are those of diff-match-patch 20241021 with Diff_Timeout 0: char is diff_main(old, new, True) " +
			"followed by diff_cleanupSemantic; paragraph and word are diff_main(..., False) on the texts with each paragraph or word replaced by one " +
			"character, as diff_linesToChars does. The first 17 pairs are the texts of its testDiffMain, the next 10 the old and new texts of the diff " +
			"lists of its testDiffCleanupSemantic. The long documents are two versions of a generated text of 200 paragraphs, Chinese and English, about " +
			"3% of the paragraphs dropped, 3% added and 9% edited. The cases with ignore options, \\r breaks and the step limit follow the contract.",
		"echo":  []string{},
		"cases": cases,
	}, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tests/make <dir>")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func write(dir string) error {
	f, err := diffText()
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	if err := root.MkdirAll("cases", 0o750); err != nil {
		return err
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	if err := e.Encode(f); err != nil {
		return err
	}
	return root.WriteFile(path.Join("cases", "diff-text.json"), b.Bytes(), 0o600)
}
