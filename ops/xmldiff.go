package ops

import (
	"slices"
	"strconv"
	"strings"
)

const (
	XMLDiffInvalidOld = "invalid_old"
	XMLDiffInvalidNew = "invalid_new"
)

var XMLDiffProblems = []string{XMLDiffInvalidOld, XMLDiffInvalidNew}

type XMLDiffResult struct {
	Patch   string
	Problem string
}

// DiffXML writes the RFC 5261 patch that turns old into new. Every operation's selector is evaluated against
// the document as the operations before it left it: a parent's children are patched from the last to the
// first, so the positions of the siblings before a child never change before its own operations.
func DiffXML(old, new string, ignoreSpace bool) XMLDiffResult {
	a, err := parseXML(old)
	if err != nil {
		return XMLDiffResult{Problem: XMLDiffInvalidOld}
	}
	b, err := parseXML(new)
	if err != nil {
		return XMLDiffResult{Problem: XMLDiffInvalidNew}
	}
	d := &xmlDiffer{ignoreSpace: ignoreSpace, keys: map[*xnode]string{}, prefix: map[string]string{}, declared: map[string][]string{}}
	d.collectPrefixes(a)
	d.collectPrefixes(b)
	d.document(a, b)
	var out strings.Builder
	out.WriteString("<diff")
	for _, u := range d.uris {
		out.WriteString(" xmlns:" + d.prefix[u] + `="`)
		out.WriteString(attrEscaper.Replace(u))
		out.WriteByte('"')
	}
	if len(d.ops) == 0 {
		return XMLDiffResult{Patch: "<diff/>"}
	}
	out.WriteString(">\n")
	for _, op := range d.ops {
		out.WriteString(op)
		out.WriteByte('\n')
	}
	out.WriteString("</diff>")
	return XMLDiffResult{Patch: out.String()}
}

type xmlDiffer struct {
	ignoreSpace bool
	keys        map[*xnode]string
	ops         []string
	prefix      map[string]string
	uris        []string
	declared    map[string][]string
}

func (d *xmlDiffer) collectPrefixes(n *xnode) {
	for _, a := range n.attrs {
		if a.isDecl() && a.declared() != "" && !slices.Contains(d.declared[a.declared()], a.value) {
			d.declared[a.declared()] = append(d.declared[a.declared()], a.value)
		}
	}
	for _, k := range n.kids {
		d.collectPrefixes(k)
	}
}

func (d *xmlDiffer) patchPrefix(uri string) string {
	if uri == xmlNamespace {
		return "xml"
	}
	if p, ok := d.prefix[uri]; ok {
		return p
	}
	taken := func(p string) bool {
		for _, q := range d.prefix {
			if q == p {
				return true
			}
		}
		return false
	}
	p := ""
	for q, us := range d.declared {
		if len(us) == 1 && us[0] == uri && !taken(q) && (p == "" || q < p) {
			p = q
		}
	}
	for i := 1; p == ""; i++ {
		q := "ns" + strconv.Itoa(i)
		if _, ok := d.declared[q]; !ok && !taken(q) {
			p = q
		}
	}
	d.prefix[uri] = p
	return p
}

func (d *xmlDiffer) use(uris ...string) {
	for _, u := range uris {
		if u != "" && u != xmlNamespace && !slices.Contains(d.uris, u) {
			d.uris = append(d.uris, u)
		}
	}
}

type path struct {
	s    string
	uris []string
}

func (p path) child(step, uri string) path {
	if p.s != "" {
		step = p.s + "/" + step
	}
	return path{step, append(slices.Clone(p.uris), uri)}
}

func (d *xmlDiffer) name(uri, local string) string {
	if uri == "" {
		return local
	}
	return d.patchPrefix(uri) + ":" + local
}

func (d *xmlDiffer) compared(n *xnode) bool {
	switch n.kind {
	case kindElement, kindComment, kindPI:
		return true
	case kindText:
		return !d.ignoreSpace || !xmlSpace(n.text)
	}
	return false
}

func (d *xmlDiffer) key(n *xnode) string {
	if k, ok := d.keys[n]; ok {
		return k
	}
	var b []byte
	switch n.kind {
	case kindElement:
		b = append(b, 'E')
		b = strconv.AppendQuote(b, n.uri())
		b = strconv.AppendQuote(b, n.local)
		var attrs []string
		for _, a := range n.attrs {
			if !a.isDecl() {
				attrs = append(attrs, strconv.Quote(n.attrURI(a))+strconv.Quote(a.local)+strconv.Quote(a.value))
			}
		}
		slices.Sort(attrs)
		b = append(b, strings.Join(attrs, "")...)
		b = append(b, '(')
		for _, k := range n.kids {
			if d.compared(k) {
				b = append(b, d.key(k)...)
			}
		}
		b = append(b, ')')
	case kindText:
		b = strconv.AppendQuote(append(b, 'T'), n.text)
	case kindComment:
		b = strconv.AppendQuote(append(b, 'C'), n.text)
	case kindPI:
		b = strconv.AppendQuote(strconv.AppendQuote(append(b, 'P'), n.local), n.text)
	}
	d.keys[n] = string(b)
	return string(b)
}

func test(n *xnode) string {
	switch n.kind {
	case kindElement:
		return "E" + strconv.Quote(n.uri()) + n.local
	case kindPI:
		return "P" + n.local
	}
	return string(n.kind)
}

type siblings struct {
	sel   path
	node  *xnode
	total map[string]int
}

func (d *xmlDiffer) step(s *siblings, i, added int) path {
	n := s.node.kids[i]
	t := test(n)
	var st string
	switch n.kind {
	case kindElement:
		st = d.name(n.uri(), n.local)
	case kindText:
		st = "text()"
	case kindComment:
		st = "comment()"
	case kindPI:
		st = "processing-instruction('" + n.local + "')"
	}
	if s.total[t] > 1 {
		k := added + 1
		for _, b := range s.node.kids[:i] {
			if b.kind != kindProlog && test(b) == t {
				k++
			}
		}
		st += "[" + strconv.Itoa(k) + "]"
	}
	if n.kind == kindElement {
		return s.sel.child(st, n.uri())
	}
	return s.sel.child(st, "")
}

func (d *xmlDiffer) emit(op string, sel path, attrs, content string) {
	d.use(sel.uris...)
	var b strings.Builder
	b.WriteString("<" + op + ` sel="`)
	b.WriteString(attrEscaper.Replace(sel.s))
	b.WriteString(`"` + attrs)
	if content == "" {
		b.WriteString("/>")
	} else {
		b.WriteString(">" + content + "</" + op + ">")
	}
	d.ops = append(d.ops, b.String())
}

func newSiblings(sel path, n *xnode) *siblings {
	s := &siblings{sel: sel, node: n, total: map[string]int{}}
	for _, k := range n.kids {
		if k.kind != kindProlog {
			s.total[test(k)]++
		}
	}
	return s
}

func (d *xmlDiffer) document(a, b *xnode) {
	s := newSiblings(path{}, a)
	ra, rb := rootElement(a), rootElement(b)
	ia, ib := ra.index(), rb.index()
	d.sequence(s, ia+1, len(a.kids), d.comparedOf(b.kids[ib+1:]))
	d.sequence(s, 0, ia, d.comparedOf(b.kids[:ib]))
	if ra.uri() != rb.uri() || ra.local != rb.local {
		d.emit("replace", d.step(s, ia, 0), "", d.content([]*xnode{rb}))
	} else {
		d.element(d.step(s, ia, 0), ra, rb)
	}
}

func (d *xmlDiffer) comparedOf(ns []*xnode) []*xnode {
	var out []*xnode
	for _, n := range ns {
		if d.compared(n) {
			out = append(out, n)
		}
	}
	return out
}

func (d *xmlDiffer) element(sel path, a, b *xnode) {
	for _, x := range a.attrs {
		if x.isDecl() {
			continue
		}
		u := a.attrURI(x)
		at := sel.child("@"+d.name(u, x.local), u)
		if i := attrIndex(b, u, x.local); i < 0 {
			d.emit("remove", at, "", "")
		} else if v := b.attrs[i].value; v != x.value {
			d.emit("replace", at, "", textEscaper.Replace(v))
		}
	}
	for _, x := range b.attrs {
		if x.isDecl() {
			continue
		}
		u := b.attrURI(x)
		if attrIndex(a, u, x.local) < 0 {
			d.use(u)
			d.emit("add", sel, ` type="`+attrEscaper.Replace("@"+d.name(u, x.local))+`"`, textEscaper.Replace(x.value))
		}
	}
	d.sequence(newSiblings(sel, a), 0, len(a.kids), d.comparedOf(b.kids))
}

func (d *xmlDiffer) sequence(s *siblings, lo, hi int, nb []*xnode) {
	var oa []int
	for i := lo; i < hi; i++ {
		if d.compared(s.node.kids[i]) {
			oa = append(oa, i)
		}
	}
	ids := tokenIDs{}
	ka, kb := make([]rune, len(oa)), make([]rune, len(nb))
	for i, x := range oa {
		ka[i] = ids.of(d.key(s.node.kids[x]))
	}
	for i, n := range nb {
		kb[i] = ids.of(d.key(n))
	}
	type run struct{ a0, a1, b0, b1 int }
	var runs []run
	ai, bi := 0, 0
	for _, e := range diffMain(ka, kb, false) {
		n := len(e.text)
		switch e.op {
		case opEqual:
			ai += n
			bi += n
			continue
		case opDelete:
			if len(runs) > 0 && runs[len(runs)-1].a1 == ai && runs[len(runs)-1].b1 == bi {
				runs[len(runs)-1].a1 += n
			} else {
				runs = append(runs, run{ai, ai + n, bi, bi})
			}
			ai += n
		case opInsert:
			if len(runs) > 0 && runs[len(runs)-1].a1 == ai && runs[len(runs)-1].b1 == bi {
				runs[len(runs)-1].b1 += n
			} else {
				runs = append(runs, run{ai, ai, bi, bi + n})
			}
			bi += n
		}
	}
	bound := func(k, edge int) int {
		if k < 0 || k >= len(oa) {
			return edge
		}
		return oa[k]
	}
	for _, r := range slices.Backward(runs) {
		d.run(s, bound(r.a0-1, lo-1)+1, bound(r.a1, hi), oa[r.a0:r.a1], nb[r.b0:r.b1])
	}
}

func (d *xmlDiffer) run(s *siblings, lo, hi int, oa []int, nb []*xnode) {
	shallow := func(n *xnode) string {
		if n.kind == kindElement && n.parent.kind == kindDocument {
			return "root"
		}
		return test(n)
	}
	ids := tokenIDs{}
	ka, kb := make([]rune, len(oa)), make([]rune, len(nb))
	for i, x := range oa {
		ka[i] = ids.of(shallow(s.node.kids[x]))
	}
	for i, n := range nb {
		kb[i] = ids.of(shallow(n))
	}
	type item struct {
		pair     bool
		a0, a1   int
		b0, b1   int
		lo, hi   int
		old, new int
	}
	var items []item
	ai, bi, last := 0, 0, lo
	open := func() *item {
		if len(items) == 0 || items[len(items)-1].pair {
			items = append(items, item{a0: ai, a1: ai, b0: bi, b1: bi, lo: last})
		}
		return &items[len(items)-1]
	}
	for _, e := range diffMain(ka, kb, false) {
		n := len(e.text)
		switch e.op {
		case opEqual:
			for range n {
				if len(items) > 0 && !items[len(items)-1].pair {
					items[len(items)-1].hi = oa[ai]
				}
				items = append(items, item{pair: true, old: oa[ai], new: bi})
				last = oa[ai] + 1
				ai++
				bi++
			}
		case opDelete:
			it := open()
			ai += n
			it.a1 = ai
		case opInsert:
			it := open()
			bi += n
			it.b1 = bi
		}
	}
	if len(items) > 0 && !items[len(items)-1].pair {
		items[len(items)-1].hi = hi
	}
	for _, it := range slices.Backward(items) {
		if it.pair {
			d.pair(s, it.old, nb[it.new])
		} else {
			d.replaceNodes(s, it.lo, it.hi, it.a1 > it.a0, nb[it.b0:it.b1])
		}
	}
}

func (d *xmlDiffer) pair(s *siblings, i int, b *xnode) {
	a := s.node.kids[i]
	sel := d.step(s, i, 0)
	switch a.kind {
	case kindElement:
		if a.uri() != b.uri() || a.local != b.local {
			d.emit("replace", sel, "", d.content([]*xnode{b}))
			return
		}
		d.element(sel, a, b)
	case kindText:
		if a.text != b.text {
			d.emit("replace", sel, "", textEscaper.Replace(b.text))
		}
	default:
		if a.text != b.text {
			d.emit("replace", sel, "", d.content([]*xnode{b}))
		}
	}
}

// replaceNodes turns old children lo..hi of s into nodes. No two text nodes ever stand side by side, which
// would join them (RFC 5261 section 4.3.5): the old text nodes go first while the other old nodes still
// separate them, the new nodes come next to the old ones, and the other old nodes go last.
func (d *xmlDiffer) replaceNodes(s *siblings, lo, hi int, removing bool, nodes []*xnode) {
	kids := s.node.kids
	edgeText := len(nodes) > 0 && (nodes[0].kind == kindText || nodes[len(nodes)-1].kind == kindText)
	if removing || edgeText {
		for i := hi - 1; i >= lo; i-- {
			if kids[i].kind == kindText {
				d.emit("remove", d.step(s, i, 0), "", "")
				s.total[test(kids[i])]--
			}
		}
	}
	added := map[string]int{}
	if len(nodes) > 0 {
		left := -1
		for i := lo - 1; i >= 0 && left < 0; i-- {
			if kids[i].kind != kindProlog {
				left = i
			}
		}
		switch {
		case !removing && hi == len(kids) && s.node.kind == kindElement:
			d.emit("add", s.sel, "", d.content(nodes))
		case left >= 0:
			d.emit("add", d.step(s, left, 0), ` pos="after"`, d.content(nodes))
		case s.node.kind == kindElement:
			d.emit("add", s.sel, ` pos="prepend"`, d.content(nodes))
		default:
			first := lo
			for kids[first].kind == kindProlog {
				first++
			}
			d.emit("add", d.step(s, first, 0), ` pos="before"`, d.content(nodes))
		}
		for _, n := range nodes {
			s.total[test(n)]++
			added[test(n)]++
		}
	}
	if !removing {
		return
	}
	for i := hi - 1; i >= lo; i-- {
		if k := kids[i]; k.kind != kindText && k.kind != kindProlog {
			d.emit("remove", d.step(s, i, added[test(k)]), "", "")
			s.total[test(k)]--
		}
	}
}

// content writes nodes of new for an add or replace. A namespace declared inside them is written as it is;
// one declared outside goes by the patch's prefix, which the applying side maps to its own (RFC 5261 section
// 4.2.3).
func (d *xmlDiffer) content(nodes []*xnode) string {
	var b strings.Builder
	for _, n := range nodes {
		d.writeContent(&b, n, n.parent)
	}
	return b.String()
}

func (d *xmlDiffer) writeContent(b *strings.Builder, n, stop *xnode) {
	if n.kind != kindElement {
		writeXML(b, n)
		return
	}
	name := func(prefix, local string, attr bool) string {
		if declaredWithin(n, stop, prefix) || attr && prefix == "" {
			return qname(prefix, local)
		}
		u, _ := n.lookup(prefix)
		d.use(u)
		return d.name(u, local)
	}
	el := name(n.prefix, n.local, false)
	b.WriteString("<" + el)
	for _, a := range n.attrs {
		b.WriteByte(' ')
		if a.isDecl() {
			b.WriteString(a.qname())
		} else {
			b.WriteString(name(a.prefix, a.local, true))
		}
		b.WriteString(`="`)
		b.WriteString(attrEscaper.Replace(a.value))
		b.WriteByte('"')
	}
	if len(n.kids) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	for _, k := range n.kids {
		d.writeContent(b, k, stop)
	}
	b.WriteString("</" + el + ">")
}
