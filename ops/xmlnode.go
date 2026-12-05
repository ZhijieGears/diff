package ops

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// Namespaces in XML 1.0 (Third Edition) section 3: the xml prefix is bound to this name without a declaration.
const xmlNamespace = "http://www.w3.org/XML/1998/namespace"

const (
	kindDocument = 'd'
	kindElement  = 'e'
	kindText     = 't'
	kindComment  = 'c'
	kindPI       = 'p'
	// XPath 1.0 section 5: the XML declaration, the document type declaration and white space outside the root
	// element are no nodes; they are kept to be written back.
	kindProlog = 'x'
)

type xattr struct{ prefix, local, value string }

func (a xattr) isDecl() bool { return a.prefix == "xmlns" || a.prefix == "" && a.local == "xmlns" }

func (a xattr) declared() string {
	if a.prefix == "xmlns" {
		return a.local
	}
	return ""
}

func (a xattr) qname() string { return qname(a.prefix, a.local) }

type xnode struct {
	kind          byte
	parent        *xnode
	prefix, local string
	attrs         []xattr
	kids          []*xnode
	text          string
}

func qname(prefix, local string) string {
	if prefix == "" {
		return local
	}
	return prefix + ":" + local
}

func (n *xnode) lookup(prefix string) (string, bool) {
	if prefix == "xml" {
		return xmlNamespace, true
	}
	for e := n; e != nil; e = e.parent {
		for _, a := range e.attrs {
			if a.isDecl() && a.declared() == prefix {
				return a.value, true
			}
		}
	}
	return "", prefix == ""
}

func (n *xnode) uri() string {
	u, _ := n.lookup(n.prefix)
	return u
}

func (n *xnode) attrURI(a xattr) string {
	if a.prefix == "" {
		return ""
	}
	u, _ := n.lookup(a.prefix)
	return u
}

func (n *xnode) index() int {
	for i, k := range n.parent.kids {
		if k == n {
			return i
		}
	}
	return -1
}

// stringValue is the XPath 1.0 string-value: the text of all descendant text nodes in document order.
func (n *xnode) stringValue() string {
	if n.kind != kindElement && n.kind != kindDocument {
		return n.text
	}
	var b strings.Builder
	var walk func(*xnode)
	walk = func(e *xnode) {
		for _, k := range e.kids {
			switch k.kind {
			case kindText:
				b.WriteString(k.text)
			case kindElement:
				walk(k)
			}
		}
	}
	walk(n)
	return b.String()
}

// XML 1.0 production 3 (S): white space is space, tab, carriage return and line feed.
func xmlSpace(s string) bool { return strings.Trim(s, " \t\r\n") == "" }

var errNotWellFormed = errors.New("not a well-formed XML document")

func parseXML(s string) (*xnode, error) {
	d := xml.NewDecoder(strings.NewReader(s))
	d.Strict = true
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	doc := &xnode{kind: kindDocument}
	cur, root := doc, false
	for {
		t, err := d.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if cur == doc && root {
				return nil, errNotWellFormed
			}
			e := &xnode{kind: kindElement, parent: cur, prefix: t.Name.Space, local: t.Name.Local}
			for _, a := range t.Attr {
				e.attrs = append(e.attrs, xattr{a.Name.Space, a.Name.Local, a.Value})
			}
			cur.kids = append(cur.kids, e)
			cur, root = e, true
		case xml.EndElement:
			if cur == doc || t.Name.Space != cur.prefix || t.Name.Local != cur.local {
				return nil, errNotWellFormed
			}
			if err := checkNamespaces(cur); err != nil {
				return nil, err
			}
			cur = cur.parent
		case xml.CharData:
			if cur == doc {
				if !xmlSpace(string(t)) {
					return nil, errNotWellFormed
				}
				doc.kids = append(doc.kids, &xnode{kind: kindProlog, parent: doc, text: string(t)})
			} else {
				appendText(cur, string(t))
			}
		case xml.Comment:
			cur.kids = append(cur.kids, &xnode{kind: kindComment, parent: cur, text: string(t)})
		case xml.ProcInst:
			if t.Target == "xml" {
				if len(doc.kids) > 0 || root {
					return nil, errNotWellFormed
				}
				doc.kids = append(doc.kids, &xnode{kind: kindProlog, parent: doc, text: "<?xml " + string(t.Inst) + "?>"})
				continue
			}
			cur.kids = append(cur.kids, &xnode{kind: kindPI, parent: cur, local: t.Target, text: string(t.Inst)})
		case xml.Directive:
			if cur != doc || root {
				return nil, errNotWellFormed
			}
			doc.kids = append(doc.kids, &xnode{kind: kindProlog, parent: doc, text: "<!" + string(t) + ">"})
		}
	}
	if cur != doc || !root {
		return nil, errNotWellFormed
	}
	return doc, nil
}

func appendText(e *xnode, s string) {
	if s == "" {
		return
	}
	if n := len(e.kids); n > 0 && e.kids[n-1].kind == kindText {
		e.kids[n-1].text += s
		return
	}
	e.kids = append(e.kids, &xnode{kind: kindText, parent: e, text: s})
}

// checkNamespaces applies Namespaces in XML 1.0 sections 3 to 6: every prefix is declared, a prefixed
// declaration is not empty, xml and xmlns keep their own names, no two attributes share an expanded name.
func checkNamespaces(e *xnode) error {
	if _, ok := e.lookup(e.prefix); !ok || e.prefix == "xmlns" {
		return errNotWellFormed
	}
	seen := map[[2]string]bool{}
	for _, a := range e.attrs {
		if a.isDecl() {
			p := a.declared()
			if p != "" && a.value == "" || p == "xmlns" || a.value == xmlNamespace && p != "xml" || p == "xml" && a.value != xmlNamespace {
				return errNotWellFormed
			}
			if seen[[2]string{"xmlns", p}] {
				return errNotWellFormed
			}
			seen[[2]string{"xmlns", p}] = true
			continue
		}
		u, ok := e.lookup(a.prefix)
		if !ok {
			return errNotWellFormed
		}
		if a.prefix == "" {
			u = ""
		}
		if seen[[2]string{u, a.local}] {
			return errNotWellFormed
		}
		seen[[2]string{u, a.local}] = true
	}
	return nil
}

// escapeText and escapeAttr escape the characters Canonical XML 1.0 section 2.3 escapes in text and in attribute
// values. They are switches rather than package-level strings.Replacer values, which allocate at package init
// (launchpad docs/platform/performance.md section 2).
func escapeText(s string) string { return escapeXML(s, false) }

func escapeAttr(s string) string { return escapeXML(s, true) }

func xmlEscape(c byte, attr bool) string {
	switch c {
	case '&':
		return "&amp;"
	case '<':
		return "&lt;"
	case '\r':
		return "&#xD;"
	case '>':
		if !attr {
			return "&gt;"
		}
	case '"':
		if attr {
			return "&quot;"
		}
	case '\t':
		if attr {
			return "&#x9;"
		}
	case '\n':
		if attr {
			return "&#xA;"
		}
	}
	return ""
}

func escapeXML(s string, attr bool) string {
	i := 0
	for i < len(s) && xmlEscape(s[i], attr) == "" {
		i++
	}
	if i == len(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 8)
	b.WriteString(s[:i])
	for ; i < len(s); i++ {
		if r := xmlEscape(s[i], attr); r != "" {
			b.WriteString(r)
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func writeXML(b *strings.Builder, n *xnode) {
	switch n.kind {
	case kindDocument:
		for _, k := range n.kids {
			writeXML(b, k)
		}
	case kindElement:
		b.WriteByte('<')
		b.WriteString(qname(n.prefix, n.local))
		for _, a := range n.attrs {
			b.WriteByte(' ')
			b.WriteString(a.qname())
			b.WriteString(`="`)
			b.WriteString(escapeAttr(a.value))
			b.WriteByte('"')
		}
		if len(n.kids) == 0 {
			b.WriteString("/>")
			return
		}
		b.WriteByte('>')
		for _, k := range n.kids {
			writeXML(b, k)
		}
		b.WriteString("</")
		b.WriteString(qname(n.prefix, n.local))
		b.WriteByte('>')
	case kindText:
		b.WriteString(escapeText(n.text))
	case kindComment:
		b.WriteString("<!--")
		b.WriteString(n.text)
		b.WriteString("-->")
	case kindPI:
		b.WriteString("<?")
		b.WriteString(n.local)
		if n.text != "" {
			b.WriteByte(' ')
			b.WriteString(n.text)
		}
		b.WriteString("?>")
	case kindProlog:
		b.WriteString(n.text)
	}
}

func encodeXML(n *xnode) string {
	var b strings.Builder
	writeXML(&b, n)
	return b.String()
}
