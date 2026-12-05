import json
d = json.load(open("long_ref.json"))
cases = [{"request": {**c["params"], "old": c["old"], "new": c["new"]}, "result": {"segments": c["segments"]}} for c in d]
json.dump({"operation": "diffText", "note": "Two versions of a generated text of 200 paragraphs, Chinese and English, about 3% of the paragraphs dropped, 3% added and 9% edited (random.Random(20261205)); the segments are those of diff-match-patch 20241021 as in diff-text.json.", "cases": cases}, open("diff-text-long.json", "w"), ensure_ascii=False)
