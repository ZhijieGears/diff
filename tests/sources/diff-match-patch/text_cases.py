import json, re, sys
sys.path.insert(0, sys.argv[1])
from diff_match_patch import diff_match_patch

dmp = diff_match_patch()
dmp.Diff_Timeout = 0
OPS = {-1: "delete", 0: "equal", 1: "insert"}

def segs(diffs):
    return [{"op": OPS[o], "text": t} for o, t in diffs]

def char(a, b):
    d = dmp.diff_main(a, b, True)
    dmp.diff_cleanupSemantic(d)
    return segs(d)

def paragraphs(t):
    return re.findall(r"[^\r\n]*(?:\r\n|\r|\n)|[^\r\n]+$", t)

def words(t):
    return re.findall(r"[A-Za-z0-9]+(?:['.][A-Za-z0-9]+)*|[゠-ヿ]+|[ \t]+|\r\n|.", t, re.S)

def tokens(split, a, b):
    table, ids = [""], {}
    def enc(t):
        out = []
        for tok in split(t):
            if tok not in ids:
                ids[tok] = len(table); table.append(tok)
            out.append(chr(ids[tok]))
        return "".join(out)
    ea, eb = enc(a), enc(b)
    assert "".join(split(a)) == a and "".join(split(b)) == b
    d = dmp.diff_main(ea, eb, False)
    return segs([(o, "".join(table[ord(c)] for c in t)) for o, t in d])

inputs = json.load(open(sys.argv[2]))
cases = []
for c in inputs:
    g = c.get("params", {}).get("granularity", "char")
    f = {"char": char, "paragraph": lambda a, b: tokens(paragraphs, a, b), "word": lambda a, b: tokens(words, a, b)}[g]
    out = dict(c)
    out["segments"] = f(c["old"], c["new"])
    cases.append(out)
json.dump(cases, sys.stdout, ensure_ascii=False, indent=1)
