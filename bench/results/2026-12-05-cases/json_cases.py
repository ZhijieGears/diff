import json
import sys
D=sys.argv[1]+"/"
m = [({"a":"b"},{"a":"c"},{"a":"c"}),({"a":"b"},{"b":"c"},{"a":"b","b":"c"}),({"a":"b"},{"a":None},{}),
 ({"a":"b","b":"c"},{"a":None},{"b":"c"}),({"a":["b"]},{"a":"c"},{"a":"c"}),({"a":"c"},{"a":["b"]},{"a":["b"]}),
 ({"a":{"b":"c"}},{"a":{"b":"d","c":None}},{"a":{"b":"d"}}),({"a":[{"b":"c"}]},{"a":[1]},{"a":[1]}),
 (["a","b"],["c","d"],["c","d"]),({"a":"b"},["c"],["c"]),({"a":"foo"},None,None),({"a":"foo"},"bar","bar"),
 ({"e":None},{"a":1},{"e":None,"a":1}),([1,2],{"a":"b","c":None},{"a":"b"}),({},{"a":{"bb":{"ccc":None}}},{"a":{"bb":{}}})]
doc={"title":"Goodbye!","author":{"givenName":"John","familyName":"Doe"},"tags":["example","sample"],"content":"This will be unchanged"}
patch={"title":"Hello!","phoneNumber":"+01-123-456-7890","author":{"familyName":None},"tags":["example"]}
res={"title":"Hello!","author":{"givenName":"John"},"tags":["example"],"content":"This will be unchanged","phoneNumber":"+01-123-456-7890"}
cases=[{"request":{"document":d,"patch":p},"result":{"document":r}} for d,p,r in [(doc,patch,res)]+m]
json.dump({"operation":"applyMergePatch","note":"RFC 7396 (which obsoletes RFC 7386): the example of section 3 and the test cases of Appendix A (https://www.rfc-editor.org/rfc/rfc7396).","cases":cases},open(D+"apply-merge-patch.json","w"),ensure_ascii=False,indent=1)
op=lambda o,p,v=...: dict(op=o,path=p,**({} if v is ... else {"value":v}))
jp=[
 ("equal: members in another order, 1 and 1.0",{"a":1,"b":2},{"b":2,"a":1.0},[]),
 ("RFC 6902 A.1",{"foo":"bar"},{"baz":"qux","foo":"bar"},[op("add","/baz","qux")]),
 ("RFC 6902 A.3",{"baz":"qux","foo":"bar"},{"foo":"bar"},[op("remove","/baz")]),
 ("RFC 6902 A.5",{"baz":"qux","foo":"bar"},{"baz":"boo","foo":"bar"},[op("replace","/baz","boo")]),
 ("RFC 6902 A.2",{"foo":["bar","baz"]},{"foo":["bar","qux","baz"]},[op("add","/foo/1","qux")]),
 ("RFC 6902 A.4",{"foo":["bar","qux","baz"]},{"foo":["bar","baz"]},[op("remove","/foo/1")]),
 ("an element changed in place",[{"id":1,"v":"a"},{"id":2,"v":"b"}],[{"id":1,"v":"a"},{"id":2,"v":"c"}],[op("replace","/1/v","c")]),
 ("another type",{"a":[1]},{"a":{"x":1}},[op("replace","/a",{"x":1})]),
 ("RFC 6901 escaping",{"a/b":1,"m~n":2},{"a/b":2},[op("replace","/a~1b",2),op("remove","/m~0n")]),
 ("the whole document","foo","bar",[op("replace","","bar")]),
 ("indexes count as the patch is applied",[1,2,3,4],[1,3,5],[op("remove","/1"),op("replace","/2",5)]),
 ("removes and changes in old's order, then adds in new's",{"a":1,"b":{"c":1}},{"b":{"c":2,"d":3},"e":4},[op("remove","/a"),op("replace","/b/c",2),op("add","/b/d",3),op("add","/e",4)]),
]
cases=[{"comment":c,"request":{"old":o,"new":n},"result":{"patch":p}} for c,o,n,p in jp]
mp=[
 ("RFC 7396 section 3",doc,res,{"result":{"patch":{"title":"Hello!","author":{"familyName":None},"tags":["example"],"phoneNumber":"+01-123-456-7890"}}}),
 ("a member that is gone is null",{"a":1,"b":2},{"a":1},{"result":{"patch":{"b":None}}}),
 ("equal objects",{"a":[1,{"b":2}]},{"a":[1,{"b":2}]},{"result":{"patch":{}}}),
 ("not an object: the new document",[1],[2],{"result":{"patch":[2]}}),
 ("a null member cannot be set",{"a":1},{"a":None},{"result":{"problem":"null_value"}}),
 ("a null member inside a new object",{"a":1},{"a":{"b":None}},{"result":{"problem":"null_value"}}),
]
cases+=[{"comment":c,"request":{"old":o,"new":n,"format":"merge-patch"},**r} for c,o,n,r in mp]
json.dump({"operation":"diffJson","note":"The documents of RFC 6902 Appendix A and RFC 7396 section 3, and cases of the contract's rules.","cases":cases},open(D+"diff-json.json","w"),ensure_ascii=False,indent=1)
