import json
import sys
import textwrap

from lxml import etree

D = sys.argv[1] + "/"
X = '<?xml version="1.0" encoding="UTF-8"?>\n'


def rfc(s):
    # RFC 5261 indents its figures by three spaces.
    return textwrap.dedent(s).strip("\n")


def c14n(s, space):
    parser = etree.XMLParser(remove_blank_text=space)
    doc = etree.fromstring(s.encode(), parser)
    if space:
        for e in doc.iter():
            if e.text is not None and e.text.strip() == "":
                e.text = None
            if e.tail is not None and e.tail.strip() == "":
                e.tail = None
    return etree.tostring(doc, method="c14n", with_comments=True)


apply = []


def case(comment, document, patch, result, source=None, space=False):
    """result: the patched document, or (problem, index); source: the source's own result when it is written
    differently (checked equal as Canonical XML; space: also when white-space-only text is left out)."""
    if isinstance(result, tuple):
        r = {"ok": False, "problem": result[0]}
        if result[1] is not None:
            r["index"] = result[1]
    else:
        r = {"ok": True, "document": result}
        got, want = c14n(result, space), c14n(source if source is not None else result, space)
        assert got == want, (comment, got, want)
    apply.append({"comment": comment, "request": {"document": document, "patch": patch}, "result": r})


# RFC 5261 Appendix A (https://www.rfc-editor.org/rfc/rfc5261).
a1 = X + "<doc>\n  <note>This is a sample document</note>\n</doc>"
a1r = X + '<doc>\n  <note>This is a sample document</note>\n<foo id="ert4773">This is a new child</foo></doc>'
case("RFC 5261 A.1", a1, X + '<diff>\n  <add sel="doc"><foo id="ert4773">This is a new child</foo></add>\n</diff>', a1r)
case("RFC 5261 A.2", a1r, X + "<diff>\n  <add sel=\"doc/foo[@id='ert4773']\" type=\"@user\">Bob</add>\n</diff>",
     X + '<doc>\n  <note>This is a sample document</note>\n<foo id="ert4773" user="Bob">This is a new child</foo></doc>')
case("RFC 5261 A.3", a1r, X + '<diff>\n  <add sel="doc" type="namespace::pref">urn:ns:xxx</add>\n</diff>',
     X + '<doc xmlns:pref="urn:ns:xxx">\n  <note>This is a sample document</note>\n<foo id="ert4773">This is a new child</foo></doc>')
case("RFC 5261 A.4", a1r, X + "<diff>\n  <add sel=\"doc/foo[@id='ert4773']\" pos=\"before\"><!-- comment --></add>\n</diff>",
     X + '<doc>\n  <note>This is a sample document</note>\n<!-- comment --><foo id="ert4773">This is a new child</foo></doc>')
case("RFC 5261 A.5: the line feed already last in doc and the added white space join (section 4.3.5); the appendix leaves out the first",
     a1, X + '<diff>\n  <add sel="doc">\n  <foo id="ert4773">This is a new child</foo></add>\n</diff>',
     X + '<doc>\n  <note>This is a sample document</note>\n\n  <foo id="ert4773">This is a new child</foo></doc>',
     X + '<doc>\n  <note>This is a sample document</note>\n  <foo id="ert4773">This is a new child</foo></doc>', space=True)
a6 = X + '<doc>\n  <foo a="1">This is a sample document</foo>\n</doc>'
case("RFC 5261 A.6", a6, X + "<diff>\n  <replace sel=\"doc/foo[@a='1']\"><bar a=\"2\"/></replace>\n</diff>", X + '<doc>\n  <bar a="2"/>\n</doc>')
case("RFC 5261 A.7", X + '<doc a="test">\n  <foo a="1">This is a sample document</foo>\n</doc>',
     X + '<diff>\n  <replace sel="doc/@a">new value</replace>\n</diff>',
     X + '<doc a="new value">\n  <foo a="1">This is a sample document</foo>\n</doc>')
case("RFC 5261 A.8", X + '<doc xmlns:pref="urn:test">\n  <foo a="1">This is a sample document</foo>\n</doc>',
     X + '<diff>\n  <replace sel="doc/namespace::pref">urn:new:xxx</replace>\n</diff>',
     X + '<doc xmlns:pref="urn:new:xxx">\n  <foo a="1">This is a sample document</foo>\n</doc>')
a9 = X + '<doc xmlns:pref="urn:test">\n  <foo a="1">This is a sample document</foo>\n  <!-- comment -->\n</doc>'
case("RFC 5261 A.9", a9, X + '<diff>\n  <replace sel="doc/comment()[1]"><!-- This is the new content\n   --></replace>\n</diff>',
     X + '<doc xmlns:pref="urn:test">\n  <foo a="1">This is a sample document</foo>\n  <!-- This is the new content\n   -->\n</doc>')
case("RFC 5261 A.10", X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  <?test foo="bar"?>\n</doc>',
     X + "<diff>\n  <replace sel='doc/processing-instruction(\"test\")'\n    ><?test bar=\"foobar\"?></replace>\n</diff>",
     X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  <?test bar="foobar"?>\n</doc>')
case("RFC 5261 A.11", a6, X + '<diff>\n <replace sel="doc/foo/text()[1]"\n   >This is the new text content</replace></diff>',
     X + '<doc>\n  <foo a="1">This is the new text content</foo>\n</doc>')
case("RFC 5261 A.12", a6, X + "<diff>\n <remove sel=\"doc/foo[@a='1']\" ws=\"after\"/>\n</diff>", X + "<doc>\n  </doc>")
case("RFC 5261 A.13", X + '<doc a="foo">\n  <foo a="1">This is a sample document</foo>\n</doc>',
     X + '<diff>\n <remove sel="doc/@a"/>\n</diff>', a6)
case("RFC 5261 A.14", X + '<doc>\n  <foo a="1" xmlns:pref="urn:test"\n   >This is a sample document</foo>\n  <!-- comment -->\n</doc>',
     X + '<diff>\n  <remove sel="doc/foo/namespace::pref"/>\n</diff>',
     X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  <!-- comment -->\n</doc>')
case("RFC 5261 A.15", X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  <!-- comment -->\n</doc>',
     X + '<diff>\n  <remove sel="doc/comment()[1]" ws="after"/>\n</diff>', X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  </doc>')
case("RFC 5261 A.16: the text nodes on both sides join (section 4.5.6); the appendix keeps only the second",
     X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  <?test?>\n</doc>',
     X + "<diff>\n  <remove sel='doc/processing-instruction(\"test\")'/>\n</diff>",
     X + '<doc>\n  <foo a="1">This is a sample document</foo>\n  \n</doc>', a6, space=True)
case("RFC 5261 A.17", a6, X + '<diff>\n  <remove sel="doc/foo/text()[1]"/>\n</diff>', X + '<doc>\n  <foo a="1"/>\n</doc>')
case("RFC 5261 A.18: namespace mangling; the appendix writes the root's declarations on two lines",
     X + rfc('''
        <doc xmlns="urn:ietf:params:xml:ns:xxx"
             xmlns:z="urn:ietf:params:xml:ns:yyy">
          <note>This is a sample document</note>
          <elem a="foo">
            <child/>
          </elem>
          <elem a="bar">
            <z:child/>
          </elem>
        </doc>'''),
     X + rfc('''
        <p:diff xmlns="urn:ietf:params:xml:ns:xxx"
                xmlns:y="urn:ietf:params:xml:ns:yyy"
                xmlns:p="urn:ietf:params:xml:ns:diff">
        <p:add sel="doc/elem[@a='foo']">  <!-- This is a new child -->
            <child id="ert4773">
              <y:node/>
            </child>
          </p:add>
        <p:replace sel="doc/note/text()">Patched doc</p:replace>
        <p:remove sel="*/elem[@a='bar']/y:child" ws="both"/>
        <p:add sel="*/elem[@a='bar']" type="@b">new attr</p:add>
        </p:diff>'''),
     X + rfc('''
        <doc xmlns="urn:ietf:params:xml:ns:xxx" xmlns:z="urn:ietf:params:xml:ns:yyy">
          <note>Patched doc</note>
          <elem a="foo">
            <child/>
            <!-- This is a new child -->
            <child id="ert4773">
              <z:node/>
            </child>
          </elem>
          <elem a="bar" b="new attr"/>
        </doc>'''))

# dnault/xml-patch regression-test.xml at 65828e2d4ef5b9ceea013111b632937d2b49cb33
# (https://github.com/dnault/xml-patch, Apache-2.0): its tests in RFC 5261 selectors (not its msel extension
# or // paths), in its words; its results are checked equal as Canonical XML.
D2 = "dnault/xml-patch: "
case(D2 + "Append qualified element [namespace declared in element]", "<doc/>",
     '<diff><add sel="doc"><x:foo xmlns:x="ns:test"/></add></diff>', '<doc><x:foo xmlns:x="ns:test"/></doc>')
case(D2 + "Append qualified element [namespace declared in diff]", "<doc/>",
     '<diff xmlns:x="ns:test"><add sel="doc"><x:foo/></add></diff>', '<doc><x:foo xmlns:x="ns:test"/></doc>')
case(D2 + "Append to non-existent parent", "<doc/>", '<diff><add sel="doc3"><foo/></add></diff>', ("unlocated_node", 0))
case(D2 + "Add comment before root", "<doc/>", "<diff><add sel='doc' pos='before'><!-- comment --></add></diff>", "<!-- comment --><doc/>")
case(D2 + "Add processing instruction before root", "<doc/>", "<diff><add sel='doc' pos='before'><?pi?></add></diff>", "<?pi?><doc/>")
case(D2 + "Add text before root", "<doc/>", "<diff><add sel='doc' pos='before'>hello</add></diff>", ("invalid_root_element_operation", 0))
case(D2 + "Add namespace declaration", "<doc/>", '<diff><add sel="doc" type="namespace::pref">urn:ns:xxx</add></diff>', '<doc xmlns:pref="urn:ns:xxx"/>')
case(D2 + "Add namespace declaration with empty URI", "<doc/>", '<diff><add sel="doc" type="namespace::pref"></add></diff>', ("invalid_namespace_uri", 0))
case(D2 + "Replace namespace [unlocated]", '<doc xmlns:pref="urn:test"><foo a="1">sample</foo></doc>',
     '<diff><replace sel="doc/namespace::bogus">urn:new:xxx</replace></diff>', ("unlocated_node", 0))
case(D2 + "Replace attribute value", '<doc><foo a="1">sample</foo></doc>', '<diff><replace sel="doc/foo/@a">one</replace></diff>',
     '<doc><foo a="one">sample</foo></doc>')
case(D2 + "Replace attribute value with element", '<doc><foo a="1">sample</foo></doc>',
     '<diff><replace sel="doc/foo/@a"><one/></replace></diff>', ("invalid_node_types", 0))
case(D2 + "Replace root element", '<doc><foo a="1">sample</foo></doc>',
     '<diff><replace sel="doc"><cod><foo a="2">replacement</foo></cod></replace></diff>', '<cod><foo a="2">replacement</foo></cod>')
case(D2 + "Replace with qualified element", '<doc><foo a="1">sample</foo></doc>',
     '<diff><replace xmlns:a="urn:test" sel="doc/foo"><a:bar a:size="2"/></replace></diff>', '<doc><a:bar xmlns:a="urn:test" a:size="2"/></doc>')
case(D2 + "Replace with qualified element, same uri different prefix", '<doc xmlns:b="urn:test"><foo a="1">sample</foo></doc>',
     '<diff><replace xmlns:a="urn:test" sel="*/foo"><a:bar><a:foo a:size="2"/></a:bar></replace></diff>',
     '<doc xmlns:b="urn:test"><b:bar><b:foo b:size="2"/></b:bar></doc>')
case(D2 + "Replace element with processing instruction element", '<doc><foo a="1">sample</foo></doc>',
     '<diff><replace sel="doc/foo"><?hahaha?></replace></diff>', ("invalid_node_types", 0))
case(D2 + "Replace element with 2 elements", '<doc><foo a="1">sample</foo></doc>',
     '<diff><replace sel="doc/foo"><hahaha/><hiho/></replace></diff>', ("invalid_node_types", 0))
case(D2 + "Replace processing instruction", '<doc><?yo?><foo a="1">sample</foo></doc>',
     "<diff><replace sel=\"doc/processing-instruction('yo')\"><?hahaha?></replace></diff>", '<doc><?hahaha?><foo a="1">sample</foo></doc>')
case(D2 + "Replace comment", '<doc><foo a="1"><!-- abra -->sample</foo></doc>',
     '<diff><replace sel="doc/foo/comment()[1]"><!-- cadabra --></replace></diff>', '<doc><foo a="1"><!-- cadabra -->sample</foo></doc>')
case(D2 + "Replace text", '<doc><foo a="1">sample</foo></doc>', '<diff><replace sel="doc/foo/text()[1]">replacement</replace></diff>',
     '<doc><foo a="1">replacement</foo></doc>')
case(D2 + "Replace text with nothing", '<doc><foo a="1">sample</foo></doc>', '<diff><replace sel="doc/foo/text()[1]"></replace></diff>',
     '<doc><foo a="1"/></doc>')
for desc, doc, sel, res in [("Remove element", "<doc> <foo/> </doc>", 'sel="doc/foo"', "<doc>  </doc>"),
                            ("Remove comment", "<doc> <!-- foo --> </doc>", 'sel="doc/comment()[1]"', "<doc>  </doc>"),
                            ("Remove processing instruction", "<doc> <?foo?> </doc>", "sel=\"doc/processing-instruction('foo')\"", "<doc>  </doc>"),
                            ("Remove element and following whitespace", "<doc> <foo/>    </doc>", 'sel="doc/foo" ws="after"', "<doc> </doc>"),
                            ("Remove element and preceeding whitespace", "<doc>    <foo/> </doc>", 'sel="doc/foo" ws="before"', "<doc> </doc>"),
                            ("Remove element and surrounding whitespace", "<doc> <foo/> </doc>", 'sel="doc/foo" ws="both"', "<doc/>"),
                            ("Remove element and following whitespace [error]", "<doc> <foo/></doc>", 'sel="doc/foo" ws="after"', ("invalid_whitespace_directive", 0)),
                            ("Remove element and preceeding whitespace [error]", "<doc><foo/> </doc>", 'sel="doc/foo" ws="before"', ("invalid_whitespace_directive", 0)),
                            ("Remove element and surrounding whitespace [error]", "<doc><foo/></doc>", 'sel="doc/foo" ws="both"', ("invalid_whitespace_directive", 0)),
                            ("Remove root element", "<doc/>", 'sel="doc"', ("invalid_root_element_operation", 0)),
                            ("Remove attribute with whitespace directive", '<doc><foo a="1"/></doc>', 'sel="doc/foo/@a" ws="both"', ("invalid_patch_directive", 0)),
                            ("Remove text with whitespace directive", "<doc>hello</doc>", 'sel="doc/text()[1]" ws="both"', ("invalid_patch_directive", 0)),
                            ("Remove namespace with whitespace directive", '<doc><foo xmlns:pref="urn:test"/></doc>', 'sel="doc/foo/namespace::pref" ws="both"', ("invalid_patch_directive", 0)),
                            ("Remove attribute", '<doc><foo a="1"/></doc>', 'sel="doc/foo/@a"', "<doc><foo/></doc>"),
                            ("Remove text", "<doc> hello </doc>", 'sel="doc/text()[1]"', "<doc/>")]:
    case(D2 + desc, doc, "<diff><remove " + sel + "></remove></diff>", res)

case("the document is not well-formed", "<doc>", '<diff><remove sel="doc"/></diff>', ("invalid_document", None))
case("a prefix the document does not declare", "<p:doc/>", '<diff><remove sel="doc"/></diff>', ("invalid_document", None))
case("the patch is not well-formed", "<doc/>", "<diff><remove sel='doc'></diff>", ("invalid_diff_format", None))
case("text in the patch's root", "<doc/>", "<diff>x<remove sel='doc'/></diff>", ("invalid_diff_format", None))
case("no sel", "<doc/>", "<diff><add>x</add></diff>", ("invalid_diff_format", 0))
case("an attribute the operation does not take", "<doc/>", "<diff><replace sel='doc' pos='before'><a/></replace></diff>", ("invalid_diff_format", 0))
case("an operation RFC 5261 does not define", "<doc/>", "<diff><move sel='doc'/></diff>", ("invalid_patch_directive", 0))
case("a failed operation leaves the document as it was", "<doc><a/></doc>",
     "<diff><remove sel='doc/a'/><remove sel='doc/a'/></diff>", ("unlocated_node", 1))
case("operations of any namespace; white space and comments between them", "<doc/>",
     "<d:p xmlns:d='urn:x'>\n  <!-- one -->\n  <d:add sel='doc'>x</d:add>\n</d:p>", "<doc>x</doc>")
case("sel not in the RFC 5261 subset", "<doc/>", "<diff><add sel='//doc'>x</add></diff>", ("invalid_attribute_value", 0))
case("an attribute as the target of add", "<doc a='1'/>", "<diff><add sel='doc/@a'>x</add></diff>", ("invalid_attribute_value", 0))
case("pos not one of the three", "<doc/>", "<diff><add sel='doc' pos='inside'>x</add></diff>", ("invalid_attribute_value", 0))
case("type and pos together", "<doc/>", "<diff><add sel='doc' type='@a' pos='before'>1</add></diff>", ("invalid_attribute_value", 0))
case("an attribute added twice", "<doc a='1'/>", "<diff><add sel='doc' type='@a'>2</add></diff>", ("invalid_attribute_value", 0))
case("ws not one of the three", "<doc> <a/></doc>", "<diff><remove sel='doc/a' ws='around'/></diff>", ("invalid_attribute_value", 0))
case("more than one node found", "<doc><a/><a/></doc>", "<diff><remove sel='doc/a'/></diff>", ("unlocated_node", 0))
case("predicates in order: the second a whose x is 1", "<doc><a x='1'/><a x='2'/><a x='1' y='3'/></doc>",
     "<diff><remove sel=\"doc/a[@x='1'][2]\"/></diff>", "<doc><a x=\"1\"/><a x=\"2\"/></doc>")
case("a position then a value: no node", "<doc><a x='1'/><a x='2'/></doc>", "<diff><remove sel=\"doc/a[2][@x='1']\"/></diff>", ("unlocated_node", 0))
case("a child's value and the own value", "<doc><a><n>x</n></a><a><n>y</n></a><b>t<i>u</i></b></doc>",
     "<diff><remove sel=\"doc/a[n='y']\"/><add sel=\"*/b[.='tu']\" type='@k'>v</add></diff>",
     '<doc><a><n>x</n></a><b k="v">t<i>u</i></b></doc>')
case("id() finds the element by xml:id", "<doc><a xml:id='k1'/><a/></doc>", "<diff><add sel=\"id('k1')\" type='@b'>1</add></diff>",
     '<doc><a xml:id="k1" b="1"/><a/></doc>')
case("a step after id()", "<doc><a xml:id='k1'><b/></a></doc>", "<diff><remove sel=\"id('k1')/b\"/></diff>", '<doc><a xml:id="k1"/></doc>')
case("a prefix the patch does not declare", "<doc/>", "<diff><remove sel='x:doc'/></diff>", ("invalid_namespace_prefix", 0))
case("a default namespace in the patch applies to names in sel", "<doc xmlns='urn:x'><a/></doc>",
     "<diff xmlns='urn:x'><remove sel='doc/a'/></diff>", '<doc xmlns="urn:x"/>')
case("no default namespace in the patch: sel finds only names in no namespace", "<doc xmlns='urn:x'><a/></doc>",
     "<diff><remove sel='doc/a'/></diff>", ("unlocated_node", 0))
case("namespace:: finds only a declaration on the element itself", "<doc xmlns:p='urn:p'><a/></doc>",
     "<diff><remove sel='doc/a/namespace::p'/></diff>", ("unlocated_node", 0))
case("a declaration still in use", "<doc xmlns:p='urn:p'><p:a/></doc>", "<diff><remove sel='doc/namespace::p'/></diff>", ("invalid_namespace_prefix", 0))
case("a declaration the element has already", "<doc xmlns:p='urn:p'/>", "<diff><add sel='doc' type='namespace::p'>urn:q</add></diff>",
     ("invalid_namespace_prefix", 0))
case("a namespace replaced with an empty name", "<doc xmlns:p='urn:p'/>", "<diff><replace sel='doc/namespace::p'></replace></diff>",
     ("invalid_namespace_uri", 0))
case("a namespaced attribute takes the target's prefix", "<doc xmlns:t='urn:t'/>",
     "<diff xmlns:p='urn:t'><add sel='doc' type='@p:a'>1</add></diff>", '<doc xmlns:t="urn:t" t:a="1"/>')
case("an element in no namespace under a default namespace", "<doc xmlns='urn:x'/>", "<diff><add sel='*'><a/></add></diff>",
     '<doc xmlns="urn:x"><a xmlns=""/></doc>')
case("RFC 5261 section 4.3.5: added text joins the text beside it", "<doc>a<b/>c</doc>",
     "<diff><add sel='doc/text()[1]' pos='after'>x<i/>y</add></diff>", "<doc>ax<i/>y<b/>c</doc>")
case("an element added beside the root", "<doc/>", "<diff><add sel='doc' pos='after'><a/></add></diff>", ("invalid_root_element_operation", 0))
case("add without type at a text node", "<doc>a</doc>", "<diff><add sel='doc/text()'>x</add></diff>", ("invalid_node_types", 0))
case("type at a comment", "<doc><!--c--></doc>", "<diff><add sel='doc/comment()' type='@a'>1</add></diff>", ("invalid_node_types", 0))
case("an attribute value must be text", "<doc/>", "<diff><add sel='doc' type='@a'><b/></add></diff>", ("invalid_node_types", 0))
case("any processing instruction", "<doc><?a x?></doc>", "<diff><remove sel='doc/processing-instruction()'/></diff>", "<doc/>")
case("the prolog is written back as it was", X + "<!DOCTYPE doc>\n<!--c-->\n<doc>&amp;<![CDATA[<x>]]></doc>\n",
     "<diff><replace sel='comment()'><!--d--></replace></diff>", X + "<!DOCTYPE doc>\n<!--d-->\n<doc>&amp;&lt;x&gt;</doc>\n")
case("an entity the document does not define", "<doc>&nbsp;</doc>", "<diff/>", ("invalid_document", None))

json.dump({"operation": "applyXmlPatch",
           "note": "RFC 5261 Appendix A (https://www.rfc-editor.org/rfc/rfc5261), the tests in RFC 5261 selectors of dnault/xml-patch regression-test.xml at commit 65828e2d4ef5b9ceea013111b632937d2b49cb33 (https://github.com/dnault/xml-patch, Apache-2.0), and cases of the contract's rules. Where a source's result is written differently, it is checked equal as Canonical XML with comments by this script; A.5 and A.16 follow RFC 5261 sections 4.3.5 and 4.5.6 where the appendix's white space does not.",
           "cases": apply}, open(D + "apply-xml-patch.json", "w"), ensure_ascii=False, indent=1)

diffs = []


def diff(comment, old, new, result, whitespace=None):
    r = {"old": old, "new": new}
    if whitespace:
        r["whitespace"] = whitespace
    diffs.append({"comment": comment, "request": r, "result": result if isinstance(result, dict) else {"patch": result}})


def ops(*o, ns=""):
    return "<diff" + ns + ">\n" + "".join(x + "\n" for x in o) + "</diff>"


diff("equal: attributes in another order, the same namespace by another prefix",
     '<a x="1" y="2" xmlns:p="urn:p"><p:b/></a>', '<a y="2" x="1" xmlns:q="urn:p"><q:b/></a>', "<diff/>")
diff("RFC 5261 A.1: appended at the end", a1, a1r, ops('<add sel="doc"><foo id="ert4773">This is a new child</foo></add>'))
diff("RFC 5261 A.2, A.7 and A.13: attributes removed and replaced in old's order, then added",
     '<doc a="1" b="2" c="3"/>', '<doc c="4" b="2" d="5"/>',
     ops('<remove sel="doc/@a"/>', '<replace sel="doc/@c">4</replace>', '<add sel="doc" type="@d">5</add>'))
diff("RFC 5261 A.11: a text replaced", a6, X + '<doc>\n  <foo a="1">This is the new text content</foo>\n</doc>',
     ops('<replace sel="doc/foo/text()">This is the new text content</replace>'))
diff("RFC 5261 A.9: a comment replaced", a9, X + '<doc xmlns:pref="urn:test">\n  <foo a="1">This is a sample document</foo>\n  <!-- new -->\n</doc>',
     ops('<replace sel="doc/comment()"><!-- new --></replace>'))
diff("RFC 5261 A.12: the last text goes before the element", a6, X + "<doc>\n  </doc>",
     ops('<remove sel="doc/text()[2]"/>', '<remove sel="doc/foo"/>'))
diff("the last change first, so positions before it hold", "<doc><a/><b/><a/></doc>", '<doc><a/><a x="1"/></doc>',
     ops('<add sel="doc/a[2]" type="@x">1</add>', '<remove sel="doc/b"/>'))
diff("a position only while the parent has more than one", "<doc>\n  <a>1</a>\n</doc>", "<doc><a>1</a></doc>",
     ops('<remove sel="doc/text()[2]"/>', '<remove sel="doc/text()"/>'))
diff("white space ignored", "<doc>\n  <a>1</a>\n</doc>", "<doc><a>1</a></doc>", "<diff/>", "ignore")
diff("white space ignored, a node added at the end", "<doc>\n  <a>1</a>\n</doc>", "<doc><a>1</a><b/></doc>",
     ops('<add sel="doc"><b/></add>'), "ignore")
diff("the new nodes go in before the old ones go, so no two texts meet", "<p>Hello <b>world</b></p>", "<p>Hello <i>world</i>!</p>",
     ops('<add sel="p/text()" pos="after"><i>world</i>!</add>', '<remove sel="p/b"/>'))
diff("a namespace declared outside the added nodes goes by the patch's prefix", '<doc xmlns="urn:x"><a/></doc>',
     '<doc xmlns="urn:x"><a/><b/></doc>', ops('<add sel="ns1:doc"><ns1:b/></add>', ns=' xmlns:ns1="urn:x"'))
diff("the patch takes a prefix the documents give the namespace", '<p:doc xmlns:p="urn:p"><p:a k="1"/></p:doc>',
     '<p:doc xmlns:p="urn:p"><p:a k="2"/></p:doc>', ops('<replace sel="p:doc/p:a/@k">2</replace>', ns=' xmlns:p="urn:p"'))
diff("a root element with another name is replaced whole", "<doc><a/></doc>", "<cod><a/></cod>", ops('<replace sel="doc"><cod><a/></cod></replace>'))
diff("a comment added before the root element", "<doc/>", "<!--c--><doc/>", ops('<add sel="doc" pos="before"><!--c--></add>'))
diff("the prolog is not compared", X + "<doc/>", "<!DOCTYPE doc>\n<doc/>", "<diff/>")
diff("old is not well-formed", "<doc>", "<doc/>", {"problem": "invalid_old"})
diff("new has a prefix it does not declare", "<doc/>", "<p:doc/>", {"problem": "invalid_new"})

json.dump({"operation": "diffXml",
           "note": "Documents of RFC 5261 Appendix A (https://www.rfc-editor.org/rfc/rfc5261) and cases of the contract's rules.",
           "cases": diffs}, open(D + "diff-xml.json", "w"), ensure_ascii=False, indent=1)
