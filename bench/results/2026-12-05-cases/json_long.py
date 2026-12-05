import json, random, sys
r = random.Random(20261205)
words = "order invoice customer supplier amount tax total paid open closed shipped returned draft".split()
def item():
    return {"sku": f"SKU-{r.randint(1000, 9999)}", "qty": r.randint(1, 50), "price": f"{r.randint(1, 99999) / 100:.2f}"}
def record(i):
    rec = {"id": i, "status": r.choice(words), "customer": {"name": " ".join(r.choice(words) for _ in range(2)).title(), "country": r.choice(["CN", "ES", "DE", "US"])},
           "lines": [item() for _ in range(r.randint(1, 5))], "tags": [r.choice(words) for _ in range(r.randint(0, 3))]}
    if r.random() < 0.7:
        rec["note"] = " ".join(r.choice(words) for _ in range(r.randint(3, 10)))
    return rec
old = [record(i) for i in range(200)]
new, ops = [], [{"op": "replace", "path": "/version", "value": 2}]
for rec in old:
    x = r.random()
    at = f"/records/{len(new)}"
    if x < 0.02:
        ops.append({"op": "remove", "path": at})
        continue
    rec = json.loads(json.dumps(rec))
    if x < 0.04:
        added = record(1000 + len(new))
        ops.append({"op": "add", "path": at, "value": added})
        new.append(added)
        at = f"/records/{len(new)}"
    elif x < 0.12:
        rec["status"] = r.choice(words)
        ops.append({"op": "replace", "path": at + "/status", "value": rec["status"]})
    elif x < 0.16:
        rec["lines"].append(item())
        ops.append({"op": "add", "path": at + "/lines/-", "value": rec["lines"][-1]})
    elif x < 0.18:
        rec["customer"]["vat"] = f"X{r.randint(10**7, 10**8)}"
        ops.append({"op": "add", "path": at + "/customer/vat", "value": rec["customer"]["vat"]})
    new.append(rec)
json.dump({"old": {"version": 1, "records": old}, "new": {"version": 2, "records": new}, "json_patch": ops,
           "merge_patch": {"version": 2, "records": new}}, open(sys.argv[1], "w"))
