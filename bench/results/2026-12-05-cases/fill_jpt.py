import json
raw = json.load(open("jpt_raw.json")); got = json.load(open("jpt_got.json"))
cases, verify = [], []
for c, g in zip(raw, got):
    r = {"comment": c["comment"], "request": {"document": c["document"], "patch": c["patch"]}}
    if c["ok"]:
        assert g.get("ok") and g.get("document") == c["document_after"], c["comment"]
        r["result"] = {"ok": True, "document": c["document_after"]}
    else:
        if "two 'op' members" in c["upstream_error"]:
            continue
        r["result"] = {"ok": False, "index": g["index"], "problem": g["problem"]}
        verify.append(f'{g["index"]}\t{g["problem"]}\t{c["upstream_error"]}\t{json.dumps(c["patch"], ensure_ascii=False)}')
    cases.append(r)
open("verify-errors.txt", "w").write("\n".join(verify) + "\n")
json.dump(cases, open("jpt_filled.json", "w"), ensure_ascii=False, indent=1)
cases += [
 {"comment": "RFC 6902 4.4: from must not be a proper prefix of path", "request": {"document": {"a": {"b": 1}}, "patch": [{"op": "move", "from": "/a", "path": "/a/b/c"}]}, "result": {"ok": False, "index": 0, "problem": "move_into_child"}},
 {"comment": "RFC 6902 4.6: numbers equal by value", "request": {"document": {"n": 1.0}, "patch": [{"op": "test", "path": "/n", "value": 1}, {"op": "test", "path": "/n", "value": 10e-1}]}, "result": {"ok": True, "document": {"n": 1.0}}},
 {"comment": "the second operation fails: the document is left as it was", "request": {"document": {"a": 1}, "patch": [{"op": "remove", "path": "/a"}, {"op": "test", "path": "/a", "value": 1}]}, "result": {"ok": False, "index": 1, "problem": "path_missing"}},
]
json.dump({"operation": "applyJsonPatch",
  "note": "spec: json-patch-tests spec_tests.json (the examples of RFC 6902 Appendix A), tests: its tests.json, both at commit 2a928f9044aad35c74e2788d498bcf2c6b91adea (https://github.com/json-patch/json-patch-tests, Apache-2.0), including the ones it marks disabled; the two whose operation has a member twice are left out, the cases' JSON cannot hold them. Where they expect an error the problem follows the contract; the last three cases follow RFC 6902.",
  "cases": cases}, open("apply-json-patch.json", "w"), ensure_ascii=False, indent=1)
