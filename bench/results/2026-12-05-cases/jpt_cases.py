import json, sys
src = sys.argv[1]
cases = []
for f, label in [("spec_tests.json", "spec"), ("tests.json", "tests")]:
    for c in json.load(open(f"{src}/{f}")):
        if c.get("comment") == "duplicate ops":
            continue
        out = {"comment": f"{label}: {c.get('comment', '')}".rstrip(": "), "document": c["doc"], "patch": c["patch"]}
        if "error" in c:
            out.update({"ok": False, "upstream_error": c["error"]})
        else:
            out.update({"ok": True, "document_after": c.get("expected", c["doc"])})
        cases.append(out)
json.dump(cases, sys.stdout, ensure_ascii=False, indent=1)
