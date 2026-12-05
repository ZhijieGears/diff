import json
P = lambda g: {"granularity": g}
c = []
def add(old, new, params=None):
    d = {"old": old, "new": new}
    if params: d["params"] = params
    c.append(d)
for a, b in [("", ""), ("abc", "abc"), ("abc", "ab123c"), ("a123bc", "abc"), ("abc", "a123b456c"), ("a123b456c", "abc"),
             ("a", "b"), ("Apples are a fruit.", "Bananas are also fruit."), ("ax\t", "ڀx\x00"), ("1ayb2", "abxab"),
             ("abcy", "xaxcxabc"), ("ABCDa=bcd=efghijklmnopqrsEFGHIJKLMNOefg", "a-bcd-efghijklmnopqrs"),
             ("a [[Pennsylvania]] and [[New", " and [[Pennsylvania]]"),
             ("`Twas brillig, and the slithy toves\nDid gyre and gimble in the wabe:\nAll mimsy were the borogoves,\nAnd the mome raths outgrabe.\n",
              "I am the very model of a modern major general,\nI've information vegetable, animal, and mineral,\nI know the kings of England, and I quote the fights historical,\nFrom Marathon to Waterloo, in order categorical.\n"),
             ("1234567890\n" * 13, "abcdefghij\n" * 13), ("1234567890" * 13, "abcdefghij" * 13),
             ("1234567890\n" * 13, "abcdefghij\n1234567890\n1234567890\n1234567890\nabcdefghij\n1234567890\n1234567890\n1234567890\nabcdefghij\n1234567890\n1234567890\n1234567890\nabcdefghij\n")]:
    add(a, b)
for old, new in [("ab12e", "cd12"), ("abc1234wxyz", "ABC1234"), ("abc", "b"), ("abcdef", "cdfg"), ("AB_AB", "1A2_1A2"),
                 ("The cow and the cat.", "The cat."), ("abcxx", "xxdef"), ("abcxxx", "xxxdef"), ("xxxabc", "defxxx"),
                 ("abcd1212----A3", "1212efghi----3BC")]:
    add(old, new)
add("本合同自双方签字之日起生效。", "本合同自双方签字盖章之日起生效。")
add("甲方应于收到发票后三十日内付款。", "甲方应于收到发票后十五个工作日内付款。")
add("乙方负责运输，费用由甲方承担。", "运输由乙方负责，费用由乙方承担。")
add("第一条 总则\n第二条 定义\n第三条 价格与付款\n", "第一条 总则\n第二条 定义与解释\n第三条 价格\n第四条 付款\n")
add("The price is 100 元 per unit.", "The price is 120 元 per unit, tax included.")
add("日本語のテキストです。", "日本語のテキストでした。")
add("a\r\nb", "a\nb")
add("grinning 😀 face", "grinning 😃 face")
add("Intro.\nFirst clause.\nSecond clause.\nEnd.\n", "Intro.\nSecond clause.\nFirst clause.\nEnd.\n", P("paragraph"))
add("一、总则\n二、定义\n三、价格\n四、付款\n", "一、总则\n二、定义与解释\n三、价格\n五、违约\n四、付款\n", P("paragraph"))
add("a\nb\nc", "a\nb\nc\n", P("paragraph"))
add("line one\r\nline two\r\n", "line one\r\nline 2\r\n", P("paragraph"))
add("", "only new\n", P("paragraph"))
add("A\nB\nC\nA\nB\nB\nA\n", "C\nB\nA\nB\nA\nC\n", P("paragraph"))
add("The quick brown fox jumps over the lazy dog.", "The quick red fox jumped over the lazy dog!", P("word"))
add("It's 3.14 meters, isn't it?", "It's 3.15 metres, isn't it?", P("word"))
add("本合同自双方签字之日起生效。", "本合同自双方签字盖章之日起生效。", P("word"))
add("请于2026年12月5日前回复", "请于2026年12月15日前书面回复", P("word"))
add("コンピュータを使う", "コンピューターを使う", P("word"))
json.dump(c, open("text_inputs.json", "w"), ensure_ascii=False)
