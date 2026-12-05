import json
ref = json.load(open("text_ref.json"))
E = lambda t, o=None: dict(op="equal", text=t, **({"old_text": o} if o is not None else {}))
D = lambda t: {"op": "delete", "text": t}
I = lambda t: {"op": "insert", "text": t}
manual = [
 ({"whitespace": "collapse"}, "a  b\tc ", "a b c", [E("a b c", "a  b\tc ")]),
 ({"whitespace": "collapse"}, "ab", "a b", [E("a"), I(" "), E("b")]),
 ({"whitespace": "collapse"}, "  a", "a", [D("  "), E("a")]),
 ({"whitespace": "ignore"}, "合同 编号", "合同编号", [E("合同编号", "合同 编号")]),
 ({"whitespace": "ignore"}, "price: 100", "price:120", [E("price:1", "price: 1"), D("0"), I("2"), E("0")]),
 ({"whitespace": "ignore"}, "   ", "abc", [E("", "   "), I("abc")]),
 ({"whitespace": "ignore"}, "abc", "  ", [E("  ", ""), D("abc")]),
 ({"whitespace": "ignore"}, " ", "\t", [E("\t", " ")]),
 ({"ignore_case": True}, "Total Amount", "total amount", [E("total amount", "Total Amount")]),
 ({"ignore_case": True}, "K", "k", [E("k", "K")]),
 ({"ignore_width": True}, "ＡＢＣ１２３　中文", "ABC123 中文", [E("ABC123 中文", "ＡＢＣ１２３　中文")]),
 ({"ignore_case": True, "ignore_width": True}, "ＨＥＬＬＯ", "hello", [E("hello", "ＨＥＬＬＯ")]),
 ({"granularity": "paragraph", "whitespace": "collapse"}, "Hello  world \nBye\n", "Hello world\nBye!\n",
  [E("Hello world\n", "Hello  world \n"), D("Bye\n"), I("Bye!\n")]),
 ({"granularity": "paragraph", "whitespace": "collapse"}, "a\r\nb\r\n", "a\nb\n", [E("a\nb\n", "a\r\nb\r\n")]),
 ({"granularity": "word", "whitespace": "ignore"}, "The  cat sat.", "The cat  sat", [E("The cat  sat", "The  cat sat"), D(".")]),
]
cases = ref + [{"params": p, "old": o, "new": n, "segments": s} for p, o, n, s in manual]
cases = [{"request": {**c.get("params", {}), "old": c["old"], "new": c["new"]}, "result": {"segments": c["segments"]}} for c in cases]
json.dump({"operation": "diffText",
  "note": "Without ignore options the segments are those of diff-match-patch 20241021 (Python, https://github.com/google/diff-match-patch) with Diff_Timeout 0: char is diff_main(old, new, True) followed by diff_cleanupSemantic; paragraph and word are diff_main(..., False) on the texts with each paragraph or word replaced by one character, as diff_linesToChars does. The first 17 pairs are the texts of its testDiffMain, the next 10 the old and new texts of the diff lists of its testDiffCleanupSemantic. The cases with ignore options follow the contract: an equal segment shows new and, where it differs, old.",
  "cases": cases}, open("diff-text.json", "w"), ensure_ascii=False, indent=1)
