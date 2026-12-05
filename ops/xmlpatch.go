package ops

import (
	"errors"
	"slices"
	"strings"
)

// The error elements of RFC 5261 section 5.1 that this Gear reports, and invalid_document.
const (
	XMLPatchInvalidDocument             = "invalid_document"
	XMLPatchInvalidDiffFormat           = "invalid_diff_format"
	XMLPatchInvalidPatchDirective       = "invalid_patch_directive"
	XMLPatchInvalidAttributeValue       = "invalid_attribute_value"
	XMLPatchUnlocatedNode               = "unlocated_node"
	XMLPatchInvalidNodeTypes            = "invalid_node_types"
	XMLPatchInvalidNamespacePrefix      = "invalid_namespace_prefix"
	XMLPatchInvalidNamespaceURI         = "invalid_namespace_uri"
	XMLPatchInvalidRootElementOperation = "invalid_root_element_operation"
	XMLPatchInvalidWhitespaceDirective  = "invalid_whitespace_directive"
)

var XMLPatchProblems = []string{
	XMLPatchInvalidDocument, XMLPatchInvalidDiffFormat, XMLPatchInvalidPatchDirective, XMLPatchInvalidAttributeValue,
	XMLPatchUnlocatedNode, XMLPatchInvalidNodeTypes, XMLPatchInvalidNamespacePrefix, XMLPatchInvalidNamespaceURI,
	XMLPatchInvalidRootElementOperation, XMLPatchInvalidWhitespaceDirective,
}

type XMLPatchResult struct {
	Document string
	Index    int
	Problem  string
}

func ApplyXMLPatch(document, patch string) XMLPatchResult {
	doc, err := parseXML(document)
	if err != nil {
		return XMLPatchResult{Index: -1, Problem: XMLPatchInvalidDocument}
	}
	p, err := parseXML(patch)
	if err != nil {
		return XMLPatchResult{Index: -1, Problem: XMLPatchInvalidDiffFormat}
	}
	var ops []*xnode
	for _, k := range rootElement(p).kids {
		switch {
		case k.kind == kindElement:
			ops = append(ops, k)
		case k.kind == kindText && !xmlSpace(k.text):
			return XMLPatchResult{Index: -1, Problem: XMLPatchInvalidDiffFormat}
		}
	}
	for i, op := range ops {
		var pe patchError
		if err := applyXMLOp(doc, op); errors.As(err, &pe) {
			return XMLPatchResult{Index: i, Problem: string(pe)}
		}
	}
	return XMLPatchResult{Document: encodeXML(doc), Index: -1}
}

func rootElement(doc *xnode) *xnode {
	for _, k := range doc.kids {
		if k.kind == kindElement {
			return k
		}
	}
	return nil
}

// opAttribute reports whether attr is an attribute of the patch operation op (RFC 5261 sections 4.3 to 4.5).
func opAttribute(op, attr string) bool {
	switch op {
	case "add":
		return attr == "sel" || attr == "pos" || attr == "type"
	case "replace":
		return attr == "sel"
	}
	return attr == "sel" || attr == "ws"
}

func applyXMLOp(doc, op *xnode) error {
	if op.local != "add" && op.local != "replace" && op.local != "remove" {
		return patchError(XMLPatchInvalidPatchDirective)
	}
	at := map[string]string{}
	for _, a := range op.attrs {
		if a.isDecl() {
			continue
		}
		if a.prefix != "" || !opAttribute(op.local, a.local) {
			return patchError(XMLPatchInvalidDiffFormat)
		}
		at[a.local] = a.value
	}
	sel, ok := at["sel"]
	if !ok {
		return patchError(XMLPatchInvalidDiffFormat)
	}
	switch op.local {
	case "add":
		return xmlAdd(doc, op, sel, at)
	case "replace":
		return xmlReplace(doc, op, sel)
	}
	return xmlRemove(doc, op, sel, at)
}

// textContent is the content of an operation that must be text (RFC 5261 sections 4.3 and 4.4).
func textContent(op *xnode) (string, error) {
	var b strings.Builder
	for _, k := range op.kids {
		if k.kind != kindText {
			return "", patchError(XMLPatchInvalidNodeTypes)
		}
		b.WriteString(k.text)
	}
	return b.String(), nil
}

func xmlAdd(doc, op *xnode, sel string, at map[string]string) error {
	s, err := parseSelector(sel, true)
	if err != nil {
		return err
	}
	typ, hasType := at["type"]
	pos, hasPos := at["pos"]
	if hasType && hasPos || hasPos && pos != "before" && pos != "after" && pos != "prepend" {
		return patchError(XMLPatchInvalidAttributeValue)
	}
	if hasType {
		return addAttribute(doc, op, s, typ)
	}
	t, err := locate(doc, op, s)
	if err != nil {
		return err
	}
	parent, i := t.node, len(t.node.kids)
	switch pos {
	case "before", "after":
		parent, i = t.node.parent, t.node.index()
		if pos == "after" {
			i++
		}
	case "prepend":
		i = 0
	}
	if parent.kind != kindElement && parent.kind != kindDocument {
		return patchError(XMLPatchInvalidNodeTypes)
	}
	var nodes []*xnode
	for _, k := range op.kids {
		if parent.kind == kindDocument && k.kind != kindComment && k.kind != kindPI {
			return patchError(XMLPatchInvalidRootElementOperation)
		}
		n, err := adopt(k, op, parent, parent)
		if err != nil {
			return err
		}
		nodes = append(nodes, n)
	}
	parent.kids = slices.Insert(parent.kids, i, nodes...)
	joinTexts(parent, i+len(nodes))
	joinTexts(parent, i)
	return nil
}

func addAttribute(doc, op *xnode, s selector, typ string) error {
	p := selParser{s: typ}
	st, ok := p.step()
	if !ok || p.i != len(typ) || st.kind != '@' && st.kind != 'n' {
		return patchError(XMLPatchInvalidAttributeValue)
	}
	t, err := locate(doc, op, s)
	if err != nil {
		return err
	}
	e := t.node
	if e.kind != kindElement {
		return patchError(XMLPatchInvalidNodeTypes)
	}
	value, err := textContent(op)
	if err != nil {
		return err
	}
	if st.kind == 'n' {
		if st.local == "xml" || st.local == "xmlns" || declares(e, st.local) {
			return patchError(XMLPatchInvalidNamespacePrefix)
		}
		if value == "" {
			return patchError(XMLPatchInvalidNamespaceURI)
		}
		declare(e, xattr{"xmlns", st.local, value})
		return nil
	}
	u, err := resolve(op, st.prefix, true)
	if err != nil {
		return err
	}
	if attrIndex(e, u, st.local) >= 0 {
		return patchError(XMLPatchInvalidAttributeValue)
	}
	prefix := ""
	if u != "" {
		if prefix, err = prefixFor(e, e, u, st.prefix, e, true); err != nil {
			return err
		}
	}
	e.attrs = append(e.attrs, xattr{prefix, st.local, value})
	return nil
}

func declare(e *xnode, d xattr) {
	i := 0
	for j, a := range e.attrs {
		if a.isDecl() {
			i = j + 1
		}
	}
	e.attrs = slices.Insert(e.attrs, i, d)
}

func declares(e *xnode, prefix string) bool {
	return slices.ContainsFunc(e.attrs, func(a xattr) bool { return a.isDecl() && a.declared() == prefix })
}

// prefixFor gives the prefix for namespace uri in the scope of e, which a patch wrote with prefix p, by the
// rules of RFC 5261 section 4.2.3 with ctx as the evaluation context node. When no prefix in scope stands for
// uri, e declares p for it, as the target document must then have the declaration; element owner must not
// declare p already.
func prefixFor(e, owner *xnode, uri, p string, ctx *xnode, attr bool) (string, error) {
	if uri == xmlNamespace {
		return "xml", nil
	}
	seen := map[string]bool{}
	var bound []string
	for n := e; n != nil; n = n.parent {
		for _, a := range n.attrs {
			q := a.declared()
			if !a.isDecl() || seen[q] {
				continue
			}
			seen[q] = true
			if a.value == uri && (!attr || q != "") {
				bound = append(bound, q)
			}
		}
	}
	if len(bound) == 0 {
		if declares(e, p) || declares(owner, p) {
			return "", patchError(XMLPatchInvalidNamespacePrefix)
		}
		if p == "" {
			declare(e, xattr{"", "xmlns", uri})
		} else {
			declare(e, xattr{"xmlns", p, uri})
		}
		return p, nil
	}
	slices.Sort(bound)
	if slices.Contains(bound, p) {
		return p, nil
	}
	if ctx.kind == kindElement && ctx.uri() == uri && slices.Contains(bound, ctx.prefix) {
		return ctx.prefix, nil
	}
	chosen := bound[0]
	for _, q := range bound {
		if q < p {
			chosen = q
		}
	}
	return chosen, nil
}

func declaredWithin(n, stop *xnode, prefix string) bool {
	if prefix == "xml" {
		return true
	}
	for ; n != stop; n = n.parent {
		if declares(n, prefix) {
			return true
		}
	}
	return false
}

// adopt copies content node n of patch operation op to the target under parent; names whose namespace the
// patch declares outside the content are given the target's prefixes (RFC 5261 section 4.2.3).
func adopt(n, op, parent, ctx *xnode) (*xnode, error) {
	c := &xnode{kind: n.kind, parent: parent, prefix: n.prefix, local: n.local, text: n.text}
	if n.kind != kindElement {
		return c, nil
	}
	c.attrs = slices.Clone(n.attrs)
	pending := &xnode{kind: kindElement, parent: c}
	if !declaredWithin(n, op, n.prefix) {
		u, _ := n.lookup(n.prefix)
		if u == "" {
			if inherited, _ := parent.lookup(""); inherited != "" {
				declare(pending, xattr{"", "xmlns", ""})
			}
		} else {
			p, err := prefixFor(pending, c, u, n.prefix, ctx, false)
			if err != nil {
				return nil, err
			}
			c.prefix = p
		}
	}
	for i, a := range n.attrs {
		if a.isDecl() || a.prefix == "" || declaredWithin(n, op, a.prefix) {
			continue
		}
		u, _ := n.lookup(a.prefix)
		p, err := prefixFor(pending, c, u, a.prefix, ctx, true)
		if err != nil {
			return nil, err
		}
		c.attrs[i].prefix = p
	}
	for _, d := range pending.attrs {
		declare(c, d)
	}
	for _, k := range n.kids {
		ck, err := adopt(k, op, c, ctx)
		if err != nil {
			return nil, err
		}
		c.kids = append(c.kids, ck)
	}
	return c, nil
}

// joinTexts merges the text nodes on both sides of position i: XPath 1.0 section 5.7 has no two text nodes
// side by side, and RFC 5261 sections 4.3.5 and 4.5.6 combine them.
func joinTexts(e *xnode, i int) {
	if i <= 0 || i >= len(e.kids) || e.kids[i-1].kind != kindText || e.kids[i].kind != kindText {
		return
	}
	e.kids[i-1].text += e.kids[i].text
	e.kids = slices.Delete(e.kids, i, i+1)
}

func onlyNode(op *xnode, kind byte) (*xnode, error) {
	if len(op.kids) != 1 || op.kids[0].kind != kind {
		return nil, patchError(XMLPatchInvalidNodeTypes)
	}
	return op.kids[0], nil
}

func xmlReplace(doc, op *xnode, sel string) error {
	s, err := parseSelector(sel, false)
	if err != nil {
		return err
	}
	t, err := locate(doc, op, s)
	if err != nil {
		return err
	}
	n := t.node
	switch t.kind {
	case '@', 'n':
		v, err := textContent(op)
		if err != nil {
			return err
		}
		if t.kind == 'n' && v == "" {
			return patchError(XMLPatchInvalidNamespaceURI)
		}
		n.attrs[t.attr].value = v
	case kindText:
		v, err := textContent(op)
		if err != nil {
			return err
		}
		if v == "" {
			n.parent.kids = slices.Delete(n.parent.kids, n.index(), n.index()+1)
		} else {
			n.text = v
		}
	default:
		c, err := onlyNode(op, n.kind)
		if err != nil {
			return err
		}
		r, err := adopt(c, op, n.parent, n.parent)
		if err != nil {
			return err
		}
		n.parent.kids[n.index()] = r
	}
	return nil
}

func spaceAt(e *xnode, i int) bool {
	return i >= 0 && i < len(e.kids) && e.kids[i].kind == kindText && xmlSpace(e.kids[i].text)
}

func xmlRemove(doc, op *xnode, sel string, at map[string]string) error {
	ws, hasWS := at["ws"]
	if hasWS && ws != "before" && ws != "after" && ws != "both" {
		return patchError(XMLPatchInvalidAttributeValue)
	}
	s, err := parseSelector(sel, false)
	if err != nil {
		return err
	}
	t, err := locate(doc, op, s)
	if err != nil {
		return err
	}
	n := t.node
	switch t.kind {
	case '@', 'n', kindText:
		if hasWS {
			return patchError(XMLPatchInvalidPatchDirective)
		}
	}
	switch t.kind {
	case '@':
		n.attrs = slices.Delete(n.attrs, t.attr, t.attr+1)
		return nil
	case 'n':
		if prefixUsed(n, n.attrs[t.attr].local) {
			return patchError(XMLPatchInvalidNamespacePrefix)
		}
		n.attrs = slices.Delete(n.attrs, t.attr, t.attr+1)
		return nil
	case kindElement:
		if n.parent.kind == kindDocument {
			return patchError(XMLPatchInvalidRootElementOperation)
		}
	}
	p, i := n.parent, n.index()
	from, to := i, i+1
	if ws == "before" || ws == "both" {
		if !spaceAt(p, i-1) {
			return patchError(XMLPatchInvalidWhitespaceDirective)
		}
		from--
	}
	if ws == "after" || ws == "both" {
		if !spaceAt(p, i+1) {
			return patchError(XMLPatchInvalidWhitespaceDirective)
		}
		to++
	}
	p.kids = slices.Delete(p.kids, from, to)
	joinTexts(p, from)
	return nil
}

func prefixUsed(e *xnode, prefix string) bool {
	if e.prefix == prefix || slices.ContainsFunc(e.attrs, func(a xattr) bool { return !a.isDecl() && a.prefix == prefix }) {
		return true
	}
	for _, k := range e.kids {
		if k.kind == kindElement && !declares(k, prefix) && prefixUsed(k, prefix) {
			return true
		}
	}
	return false
}
