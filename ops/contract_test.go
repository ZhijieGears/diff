package ops

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func extensibleEnum(t *testing.T, schema, property string) []string {
	t.Helper()
	b, err := os.ReadFile("../contract/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\n    "+schema+":\n")
	if i < 0 {
		t.Fatalf("contract has no schema %s", schema)
	}
	if property != "" {
		j := strings.Index(s[i:], "\n        "+property+":")
		if j < 0 {
			t.Fatalf("schema %s has no property %s", schema, property)
		}
		i += j
	}
	m := regexp.MustCompile(`x-extensible-enum: \[([^\]]*)\]`).FindStringSubmatch(s[i:])
	if m == nil {
		t.Fatalf("schema %s has no x-extensible-enum", schema)
	}
	var out []string
	for _, v := range strings.Split(m[1], ",") {
		out = append(out, strings.TrimSpace(v))
	}
	return out
}

func TestProblemsMatchContract(t *testing.T) {
	for field, got := range map[[2]string][]string{
		{"JsonPatchResult", "problem"}: PatchProblems,
		{"JsonDiffResult", "problem"}:  DiffProblems,
		{"XmlDiffResult", "problem"}:   XMLDiffProblems,
		{"XmlPatchResult", "problem"}:  XMLPatchProblems,
	} {
		if want := extensibleEnum(t, field[0], field[1]); !slices.Equal(got, want) {
			t.Errorf("%s %s = %v, contract lists %v", field[0], field[1], got, want)
		}
	}
}
