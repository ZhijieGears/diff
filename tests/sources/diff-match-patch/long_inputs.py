import json, random
r = random.Random(20261205)
zh = list("合同双方应当按照约定全面履行自己的义务甲方乙方付款交货验收质量标准违约责任争议解决本协议自签字盖章之日起生效未尽事宜另行协商")
en = "the parties shall perform their obligations under this agreement in good faith payment delivery acceptance quality warranty liability dispute".split()
def para():
    if r.random() < 0.5:
        return "".join(r.choice(zh) for _ in range(r.randint(20, 80))) + "。"
    return " ".join(r.choice(en) for _ in range(r.randint(8, 30))).capitalize() + "."
old = [para() for _ in range(200)]
new = []
for p in old:
    x = r.random()
    if x < 0.03:
        continue
    if x < 0.06:
        new.append(para())
    if x < 0.15:
        i = r.randint(0, len(p) - 2)
        p = p[:i] + r.choice(["，", " and ", "不", "shall not ", ""]) + p[i + r.randint(0, 3):]
    new.append(p)
a, b = "\n".join(old) + "\n", "\n".join(new) + "\n"
json.dump([{"params": {"granularity": g}, "old": a, "new": b} for g in ["paragraph", "word", "char"]],
          open("long_inputs.json", "w"), ensure_ascii=False)
print(len(a), len(b))

