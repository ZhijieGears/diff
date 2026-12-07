package diff

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// referenceFile holds another implementation's output on the cases of one case file (launchpad
// docs/platform/gears.md section 2.4, differential checks kept as tests). Only its outputs are stored: it needs
// another runtime. Each entry names its case by note and holds what the reference gave (a patched document, a list
// of changes, or the error it raised); skip is a case the reference cannot express, differs one where its output is
// known to differ; both say why. The reference's error texts are not this Gear's problem codes, so an error agrees
// with any problem. diff-match-patch's outputs in tests/sources/diff-match-patch are not here: tests/make writes
// every one of them into diff-text.json as a case.
type referenceFile struct {
	Reference struct {
		Name     string `json:"name"`
		Version  string `json:"version"`
		Runtime  string `json:"runtime"`
		Settings string `json:"settings"`
	} `json:"reference"`
	Cases   string           `json:"cases"`
	Entries []referenceEntry `json:"entries"`
}

type referenceEntry struct {
	Note     string   `json:"note"`
	Document string   `json:"document"`
	Actions  []string `json:"actions"`
	Error    string   `json:"error"`
	Differs  string   `json:"differs"`
	Skip     string   `json:"skip"`
}

func (e referenceEntry) hasOutput() bool {
	return e.Document != "" || e.Actions != nil || e.Error != ""
}

// referenceAgrees says, per reference, whether its output agrees with a case.
var referenceAgrees = map[string]func(e referenceEntry, c map[string]any) (bool, error){
	// dnault/xml-patch writes the patched document in its own way (an XML declaration, "<a />"), so documents are
	// compared as XML, not as text.
	"dnault/xml-patch": func(e referenceEntry, c map[string]any) (bool, error) {
		if e.Error != "" || c["ok"] != true {
			return e.Error != "" && c["ok"] == false, nil
		}
		want, _ := c["document"].(string)
		return sameXML(e.Document, want)
	},
	// xmldiff gives its own list of changes, not an RFC 5261 patch: what is compared is whether the documents
	// differ, which is whether the case's patch holds any operation.
	"xmldiff": func(e referenceEntry, c map[string]any) (bool, error) {
		if _, problem := c["problem"]; e.Error != "" || problem {
			return e.Error != "" && problem, nil
		}
		if e.Actions == nil {
			return false, errors.New("neither actions nor an error")
		}
		return (len(e.Actions) == 0) == (c["patch"] == "<diff/>"), nil
	},
}

func readReference(t *testing.T, path string) referenceFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f referenceFile
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	r := f.Reference
	if r.Name == "" || r.Version == "" || r.Runtime == "" || r.Settings == "" || f.Cases == "" {
		t.Fatalf("%s: the reference's name, version, runtime, settings and case file must be given", path)
	}
	return f
}

func TestReferenceOutputs(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("tests", "sources", "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no reference outputs in tests/sources: %v", err)
	}
	for _, path := range paths {
		f := readReference(t, path)
		agrees, ok := referenceAgrees[f.Reference.Name]
		if !ok {
			t.Errorf("%s: no comparison for the reference %q", path, f.Reference.Name)
			continue
		}
		byNote := map[string]map[string]any{}
		for _, c := range readCases(t, filepath.Join("tests", "cases", f.Cases)).Cases {
			note, _ := c["note"].(string)
			byNote[note] = c
		}
		seen := map[string]bool{}
		for _, e := range f.Entries {
			c, ok := byNote[e.Note]
			switch {
			case seen[e.Note]:
				t.Errorf("%s: %q is listed twice", path, e.Note)
				continue
			case !ok:
				t.Errorf("%s: %q is no case of %s", path, e.Note, f.Cases)
				continue
			}
			seen[e.Note] = true
			if e.Skip != "" {
				if e.hasOutput() || e.Differs != "" {
					t.Errorf("%s: %q is skipped, so it holds no output and no difference", path, e.Note)
				}
				continue
			}
			if !e.hasOutput() {
				t.Errorf("%s: %q has no output and no reason to skip it", path, e.Note)
				continue
			}
			same, err := agrees(e, c)
			switch {
			case err != nil:
				t.Errorf("%s: %q: %v", path, e.Note, err)
			case same && e.Differs != "":
				t.Errorf("%s: %q is marked differs (%s) but agrees: drop the mark", path, e.Note, e.Differs)
			case !same && e.Differs == "":
				t.Errorf("%s: %q: %s %s disagrees with the case (error %q)", path, e.Note, f.Reference.Name, f.Reference.Version, e.Error)
			}
		}
		for note := range byNote {
			if !seen[note] {
				t.Errorf("%s: case %q has no entry", path, note)
			}
		}
	}
}

// sameXML compares two documents the way Canonical XML with comments does (https://www.w3.org/TR/xml-c14n11/):
// the XML declaration and the document type declaration are left out, so is white space outside the root element;
// attributes and namespace declarations in any order, an empty element written either way, CDATA as text and
// character references as the characters are the same.
func sameXML(a, b string) (bool, error) {
	ta, err := canonicalTokens(a)
	if err != nil {
		return false, fmt.Errorf("the reference's document: %w", err)
	}
	tb, err := canonicalTokens(b)
	if err != nil {
		return false, fmt.Errorf("the case's document: %w", err)
	}
	return slices.Equal(ta, tb), nil
}

func canonicalTokens(doc string) ([]string, error) {
	d := xml.NewDecoder(strings.NewReader(doc))
	var out []string
	var text strings.Builder
	depth := 0
	flush := func() {
		if text.Len() > 0 && (depth > 0 || strings.TrimSpace(text.String()) != "") {
			out = append(out, "text "+text.String())
		}
		text.Reset()
	}
	for {
		tok, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			if depth != 0 {
				return nil, errors.New("an element is not closed")
			}
			flush()
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		switch x := tok.(type) {
		case xml.CharData:
			text.Write(x)
			continue
		case xml.Directive:
			continue
		case xml.ProcInst:
			if x.Target == "xml" {
				continue
			}
		}
		flush()
		switch x := tok.(type) {
		case xml.StartElement:
			depth++
			attrs := make([]string, len(x.Attr))
			for i, at := range x.Attr {
				attrs[i] = fmt.Sprintf("%s:%s=%q", at.Name.Space, at.Name.Local, at.Value)
			}
			slices.Sort(attrs)
			out = append(out, fmt.Sprintf("start %s:%s %v", x.Name.Space, x.Name.Local, attrs))
		case xml.EndElement:
			depth--
			out = append(out, fmt.Sprintf("end %s:%s", x.Name.Space, x.Name.Local))
		case xml.Comment:
			out = append(out, "comment "+string(x))
		case xml.ProcInst:
			out = append(out, fmt.Sprintf("pi %s %s", x.Target, x.Inst))
		}
	}
}

func TestSameXML(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"<?xml version=\"1.0\"?>\n<a y='2' x=\"1\" />\n", `<a x="1" y="2"></a>`, true},
		{"<!--c--><a><![CDATA[<x>]]>&#65;</a>", "<!--c-->\n<a>&lt;x&gt;A</a>", true},
		{`<a xmlns:p="urn:p" k="1"/>`, `<a k="1" xmlns:p="urn:p"/>`, true},
		{`<a> </a>`, `<a/>`, false},
		{`<a x="1"/>`, `<a x="2"/>`, false},
		{`<p:a xmlns:p="urn:p"/>`, `<q:a xmlns:q="urn:p"/>`, false},
		{`<a><!--c--></a>`, `<a/>`, false},
		{`<?pi x?><a/>`, `<a/>`, false},
	} {
		got, err := sameXML(c.a, c.b)
		if err != nil || got != c.want {
			t.Errorf("sameXML(%q, %q) = %v, %v; want %v", c.a, c.b, got, err, c.want)
		}
	}
	if _, err := sameXML("<a>", "<a/>"); err == nil {
		t.Error("a document that is not well-formed compared")
	}
}
