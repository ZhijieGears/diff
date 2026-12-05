package diff

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	h, err := Handler(New())
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "diff", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	var b []byte
	if s, ok := body.(string); ok {
		b = []byte(s)
	} else {
		b, _ = json.Marshal(body)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

type caseFile struct {
	Operation string `json:"operation"`
	Cases     []struct {
		Comment string         `json:"comment"`
		Request map[string]any `json:"request"`
		Result  map[string]any `json:"result"`
	} `json:"cases"`
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: diff\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestCasesOverHTTP(t *testing.T) {
	s := testServer(t)
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	ops := map[string]bool{}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f caseFile
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		ops[f.Operation] = true
		for _, c := range f.Cases {
			req, want := c.Request, c.Result
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			var got map[string]any
			if err := json.Unmarshal(body, &got); code != 200 || err != nil {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s %v:\n got  %v\n want %v", f.Operation, c.Comment, req, got, want)
			}
		}
	}
	for op := range paths {
		if !ops[op] {
			t.Errorf("no cases for %s", op)
		}
	}
}

type segment struct {
	Op      string  `json:"op"`
	Text    string  `json:"text"`
	OldText *string `json:"old_text"`
}

func sides(segs []segment) (old, new string) {
	var o, n strings.Builder
	for _, s := range segs {
		switch s.Op {
		case "equal":
			n.WriteString(s.Text)
			if s.OldText != nil {
				o.WriteString(*s.OldText)
			} else {
				o.WriteString(s.Text)
			}
		case "delete":
			o.WriteString(s.Text)
		case "insert":
			n.WriteString(s.Text)
		}
	}
	return o.String(), n.String()
}

func diffText(t *testing.T, s *httptest.Server, req map[string]any) []segment {
	t.Helper()
	code, _, body := post(t, s.URL+"/text/diff", req)
	var got struct{ Segments []segment }
	if err := json.Unmarshal(body, &got); code != 200 || err != nil {
		t.Fatalf("status %d %s", code, body)
	}
	return got.Segments
}

func TestTextSegmentsGiveBackBothTexts(t *testing.T) {
	s := testServer(t)
	texts := []string{"", " ", "a", "  Total  Amount:\t１００ 元\r\n\r\n第二段  \n", "total amount: 100元\n第二段\n\n", "日本語 テキスト。 "}
	for _, g := range []string{"paragraph", "word", "char"} {
		for _, ws := range []string{"exact", "collapse", "ignore"} {
			for _, old := range texts {
				for _, new := range texts {
					req := map[string]any{"old": old, "new": new, "granularity": g, "whitespace": ws, "ignore_case": true, "ignore_width": true}
					if o, n := sides(diffText(t, s, req)); o != old || n != new {
						t.Errorf("%v: sides %q %q", req, o, n)
					}
				}
			}
		}
	}
}

func TestLongReplacementStopsAtTheEditStepLimit(t *testing.T) {
	s := testServer(t)
	old := strings.Repeat("a", 5000) + "z"
	new := "z" + strings.Repeat("b", 5000)
	got := diffText(t, s, map[string]any{"old": old, "new": new, "granularity": "char"})
	if want := []segment{{Op: "delete", Text: old}, {Op: "insert", Text: new}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %d segments, want the whole texts deleted and inserted", len(got))
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	cases := []struct {
		name, path string
		body       any
	}{
		{"no new", "/text/diff", map[string]any{"old": "a"}},
		{"too long", "/text/diff", map[string]any{"old": strings.Repeat("a", 1000001), "new": ""}},
		{"unknown granularity", "/text/diff", map[string]any{"old": "a", "new": "b", "granularity": "sentence"}},
		{"unknown whitespace", "/text/diff", map[string]any{"old": "a", "new": "b", "whitespace": "trim"}},
		{"not json", "/text/diff", "{"},
		{"no document", "/json/patch", map[string]any{"patch": []any{}}},
		{"patch not an array", "/json/patch", map[string]any{"document": 1, "patch": map[string]any{}}},
		{"too many operations", "/json/patch", map[string]any{"document": 1, "patch": make([]any, 10001)}},
		{"no new", "/json/diff", map[string]any{"old": 1}},
		{"unknown format", "/json/diff", map[string]any{"old": 1, "new": 2, "format": "xml-patch"}},
		{"no patch", "/json/merge", map[string]any{"document": 1}},
		{"no new", "/xml/diff", map[string]any{"old": "<a/>"}},
		{"too long", "/xml/diff", map[string]any{"old": strings.Repeat("a", 1000001), "new": "<a/>"}},
		{"unknown whitespace", "/xml/diff", map[string]any{"old": "<a/>", "new": "<a/>", "whitespace": "collapse"}},
		{"document not a string", "/xml/patch", map[string]any{"document": map[string]any{}, "patch": "<diff/>"}},
		{"no patch", "/xml/patch", map[string]any{"document": "<a/>"}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestPatchedObjectsKeepTheirMemberOrder(t *testing.T) {
	s := testServer(t)
	for _, c := range []struct{ path, body, want string }{
		{"/json/patch", `{"document":{"b":1,"a":2},"patch":[{"op":"add","path":"/c","value":3},{"op":"replace","path":"/b","value":0}]}`, `{"ok":true,"document":{"b":0,"a":2,"c":3}}`},
		{"/json/merge", `{"document":{"b":1,"a":2},"patch":{"c":3,"b":0}}`, `{"document":{"b":0,"a":2,"c":3}}`},
	} {
		if code, _, body := post(t, s.URL+c.path, c.body); code != 200 || string(body) != c.want {
			t.Errorf("%s: %d %s, want %s", c.path, code, body, c.want)
		}
	}
}
