package ops

import (
	"strconv"
	"strings"
	"unicode"
)

// A selector is the XPath subset of RFC 5261 section 8 (types xpath and xpath-add).
type selector struct {
	id    *string
	steps []step
}

type step struct {
	kind          byte
	any           bool
	prefix, local string
	preds         []pred
}

type pred struct {
	kind          byte
	n             int
	prefix, local string
	value         string
}

func nameStart(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func nameChar(r rune) bool {
	return nameStart(r) || unicode.IsDigit(r) || r == '-' || r == '.' || r == '·' || unicode.In(r, unicode.Mn, unicode.Mc)
}

type selParser struct {
	s string
	i int
}

func (p *selParser) eat(t string) bool {
	if strings.HasPrefix(p.s[p.i:], t) {
		p.i += len(t)
		return true
	}
	return false
}

func (p *selParser) ncname() (string, bool) {
	j := p.i
	for k, r := range p.s[p.i:] {
		if k == 0 && !nameStart(r) || k > 0 && !nameChar(r) {
			break
		}
		j = p.i + k + len(string(r))
	}
	if j == p.i {
		return "", false
	}
	n := p.s[p.i:j]
	p.i = j
	return n, true
}

func (p *selParser) qname() (string, string, bool) {
	a, ok := p.ncname()
	if !ok {
		return "", "", false
	}
	if p.i+1 < len(p.s) && p.s[p.i] == ':' && p.s[p.i+1] != ':' {
		p.i++
		b, ok := p.ncname()
		return a, b, ok
	}
	return "", a, true
}

// quoted reads a literal in ' or "; RFC 5261 allows any character inside, so the literal ends at the quote
// that closes the predicate.
func (p *selParser) quoted(end string) (string, bool) {
	if p.i >= len(p.s) || p.s[p.i] != '\'' && p.s[p.i] != '"' {
		return "", false
	}
	q := p.s[p.i]
	j := strings.Index(p.s[p.i+1:], string(q)+end)
	if j < 0 {
		return "", false
	}
	v := p.s[p.i+1 : p.i+1+j]
	p.i += j + 2 + len(end)
	return v, true
}

func (p *selParser) position() (int, bool) {
	j := p.i
	for j < len(p.s) && p.s[j] >= '0' && p.s[j] <= '9' {
		j++
	}
	if j == p.i || !strings.HasPrefix(p.s[j:], "]") {
		return 0, false
	}
	n, err := strconv.Atoi(p.s[p.i:j])
	if err != nil {
		return 0, false
	}
	p.i = j + 1
	return n, true
}

func (p *selParser) predicates(onlyPosition bool) ([]pred, bool) {
	var out []pred
	for p.eat("[") {
		if n, ok := p.position(); ok {
			out = append(out, pred{kind: 'n', n: n})
			continue
		}
		if onlyPosition {
			return nil, false
		}
		var q pred
		switch {
		case p.eat("@"):
			q.kind = '@'
		case p.eat("."):
			q.kind = '.'
		default:
			q.kind = 'c'
		}
		if q.kind != '.' {
			var ok bool
			if q.prefix, q.local, ok = p.qname(); !ok {
				return nil, false
			}
		}
		var ok bool
		if !p.eat("=") {
			return nil, false
		}
		if q.value, ok = p.quoted("]"); !ok {
			return nil, false
		}
		out = append(out, q)
	}
	return out, true
}

func (p *selParser) step() (step, bool) {
	var s step
	var ok bool
	switch {
	case p.eat("text()"):
		s.kind = kindText
	case p.eat("comment()"):
		s.kind = kindComment
	case p.eat("processing-instruction("):
		s.kind = kindPI
		if p.eat(")") {
			s.any = true
			break
		}
		if s.local, ok = p.quoted(")"); !ok || !validNCName(s.local) {
			return s, false
		}
	case p.eat("@"):
		s.kind = '@'
		s.prefix, s.local, ok = p.qname()
		return s, ok
	case p.eat("namespace::"):
		s.kind = 'n'
		s.local, ok = p.ncname()
		return s, ok
	case p.eat("*"):
		s.kind, s.any = kindElement, true
	default:
		s.kind = kindElement
		if s.prefix, s.local, ok = p.qname(); !ok {
			return s, false
		}
	}
	s.preds, ok = p.predicates(s.kind != kindElement)
	return s, ok
}

func validNCName(s string) bool {
	p := selParser{s: s}
	n, ok := p.ncname()
	return ok && n == s
}

func parseSelector(s string, forAdd bool) (selector, error) {
	bad := patchError(XMLPatchInvalidAttributeValue)
	p := selParser{s: s}
	p.eat("/")
	var sel selector
	if p.eat("id(") {
		id := ""
		if !p.eat(")") {
			v, ok := p.quoted(")")
			if !ok || !validNCName(v) {
				return sel, bad
			}
			id = v
		}
		sel.id = &id
		if p.i == len(s) {
			return sel, nil
		}
		if !p.eat("/") {
			return sel, bad
		}
	}
	for {
		st, ok := p.step()
		if !ok {
			return sel, bad
		}
		sel.steps = append(sel.steps, st)
		if p.i == len(s) {
			break
		}
		if st.kind != kindElement || !p.eat("/") {
			return sel, bad
		}
	}
	if last := sel.steps[len(sel.steps)-1].kind; forAdd && (last == '@' || last == 'n') {
		return sel, bad
	}
	return sel, nil
}

type target struct {
	node *xnode
	attr int
	kind byte
}

// resolve gives the namespace of a name in a selector or a type attribute, from the patch operation's
// declarations (RFC 5261 section 4.2.1); an unprefixed attribute has none.
func resolve(op *xnode, prefix string, attr bool) (string, error) {
	if attr && prefix == "" {
		return "", nil
	}
	u, ok := op.lookup(prefix)
	if !ok {
		return "", patchError(XMLPatchInvalidNamespacePrefix)
	}
	return u, nil
}

func (s step) matches(op, n *xnode) (bool, error) {
	if n.kind != s.kind {
		return false, nil
	}
	switch {
	case s.any:
		return true, nil
	case s.kind == kindPI:
		return n.local == s.local, nil
	case s.kind != kindElement:
		return true, nil
	}
	u, err := resolve(op, s.prefix, false)
	return err == nil && n.local == s.local && n.uri() == u, err
}

func attrIndex(e *xnode, uri, local string) int {
	for i, a := range e.attrs {
		if !a.isDecl() && a.local == local && e.attrURI(a) == uri {
			return i
		}
	}
	return -1
}

func (q pred) holds(op, n *xnode) (bool, error) {
	switch q.kind {
	case '.':
		return n.stringValue() == q.value, nil
	case '@':
		u, err := resolve(op, q.prefix, true)
		i := attrIndex(n, u, q.local)
		return err == nil && i >= 0 && n.attrs[i].value == q.value, err
	}
	test := step{kind: kindElement, prefix: q.prefix, local: q.local}
	for _, k := range n.kids {
		ok, err := test.matches(op, k)
		if err != nil {
			return false, err
		}
		if ok && k.stringValue() == q.value {
			return true, nil
		}
	}
	return false, nil
}

func elementsWithID(n *xnode, id string, out []*xnode) []*xnode {
	for _, k := range n.kids {
		if k.kind != kindElement {
			continue
		}
		if i := attrIndex(k, xmlNamespace, "id"); i >= 0 && k.attrs[i].value == id {
			out = append(out, k)
		}
		out = elementsWithID(k, id, out)
	}
	return out
}

func locate(doc, op *xnode, sel selector) (target, error) {
	ctx := []*xnode{doc}
	if sel.id != nil {
		ctx = elementsWithID(doc, *sel.id, nil)
	}
	var found []target
	for si, s := range sel.steps {
		last := si == len(sel.steps)-1
		var next []*xnode
		for _, c := range ctx {
			if s.kind == '@' || s.kind == 'n' {
				if c.kind != kindElement {
					continue
				}
				for i, a := range c.attrs {
					if s.kind == 'n' && a.isDecl() && a.prefix == "xmlns" && a.local == s.local {
						found = append(found, target{c, i, 'n'})
					}
				}
				if s.kind == '@' {
					u, err := resolve(op, s.prefix, true)
					if err != nil {
						return target{}, err
					}
					if i := attrIndex(c, u, s.local); i >= 0 {
						found = append(found, target{c, i, '@'})
					}
				}
				continue
			}
			var set []*xnode
			for _, k := range c.kids {
				ok, err := s.matches(op, k)
				if err != nil {
					return target{}, err
				}
				if ok {
					set = append(set, k)
				}
			}
			for _, q := range s.preds {
				var kept []*xnode
				for i, k := range set {
					ok := q.kind == 'n' && q.n == i+1
					if q.kind != 'n' {
						var err error
						if ok, err = q.holds(op, k); err != nil {
							return target{}, err
						}
					}
					if ok {
						kept = append(kept, k)
					}
				}
				set = kept
			}
			next = append(next, set...)
		}
		if last && s.kind != '@' && s.kind != 'n' {
			for _, n := range next {
				found = append(found, target{n, -1, n.kind})
			}
		}
		ctx = next
	}
	if len(sel.steps) == 0 {
		for _, n := range ctx {
			found = append(found, target{n, -1, n.kind})
		}
	}
	if len(found) != 1 {
		return target{}, patchError(XMLPatchUnlocatedNode)
	}
	return found[0], nil
}
