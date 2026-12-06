package cases

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/diff/v2/internal/casejson"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

var Sources = map[string]Source{
	"段落级比对":                     {File: "diff-text.json", Select: text("paragraph", short)},
	"词级比对":                      {File: "diff-text.json", Select: text("word", short)},
	"字级比对":                      {File: "diff-text.json", Select: text("char", short)},
	"忽略空白、大小写与全半角":              {File: "diff-text.json", Select: ignores},
	"长文档的段落级比对":                 {File: "diff-text.json", Select: text("paragraph", all)},
	"长文档的词级比对":                  {File: "diff-text.json", Select: text("word", all)},
	"长文档的字级比对":                  {File: "diff-text.json", Select: text("char", all)},
	"JSON Patch 的生成":            {File: "diff-json.json", Select: func(c map[string]any) bool { return !mergeFormat(c) }},
	"JSON Patch 的应用":            {File: "apply-json-patch.json"},
	"JSON Merge Patch 的生成":      {File: "diff-json.json", Select: mergeFormat},
	"JSON Merge Patch 的应用":      {File: "apply-merge-patch.json"},
	"长 JSON 文档的 JSON Patch 生成":  {Generate: func() []map[string]any { return []map[string]any{LongJSON().Diff(false)} }},
	"长 JSON 文档的 JSON Patch 应用":  {Generate: func() []map[string]any { return []map[string]any{LongJSON().ApplyPatch()} }},
	"长 JSON 文档的 Merge Patch 生成": {Generate: func() []map[string]any { return []map[string]any{LongJSON().Diff(true)} }},
	"长 JSON 文档的 Merge Patch 应用": {Generate: func() []map[string]any { return []map[string]any{LongJSON().ApplyMerge()} }},
	"XML 的语义差异":                 {File: "diff-xml.json"},
	"XML 补丁的应用":                 {File: "apply-xml-patch.json"},
}

const longNote = "long document"

func request(c map[string]any) map[string]any {
	r, _ := c["request"].(map[string]any)
	return r
}

func ignores(c map[string]any) bool {
	r := request(c)
	return r["whitespace"] != nil || r["ignore_case"] != nil || r["ignore_width"] != nil
}

func short(c map[string]any) bool { return c["note"] != longNote }

func all(map[string]any) bool { return true }

func text(granularity string, which func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool {
		g, _ := request(c)["granularity"].(string)
		if g == "" {
			g = "char"
		}
		return g == granularity && !ignores(c) && which(c)
	}
}

func mergeFormat(c map[string]any) bool { return request(c)["format"] == "merge-patch" }

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}
