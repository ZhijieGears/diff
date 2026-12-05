# diff

比较一段文本或一份结构化文档的两个版本。有差异是正常的结果，不是错误；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- Go：`github.com/ZhijieGears/diff`；`diff.New()` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-diff serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

功能目录分给这个 Gear 的功能：

- 两版文档的文本比对：段落级、字级，忽略格式
- JSON、XML 的语义差异与补丁

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 文本比对

`diffText` 收两版文本（各最多 100 万字），按段落、词或字（Unicode 码位）比，给出按顺序切开的片段：相同、删去、插入。把旧的一侧拼起来就是旧版原文，新的一侧就是新版原文。

- 算法照 diff-match-patch（Myers 的 O(ND) 算法，先去掉相同的开头与结尾），移植它的 Python 版 20241021，用例与它逐段相同。它原有的时间上限会让同样的输入在机器忙时得到不同的结果，所以不用；改为一次查找最多走 4096 步编辑，超过的那一段整段算删去与插入，结果只由输入决定。
- 段落级与词级给出改动的单位最少的结果。字级照 diff-match-patch：超过 100 字的文本先按行比，再在改动的行里按字比，然后做语义整理（两边改动都比夹在中间的相同部分长时，把它并进改动；改动的边界挪到词或行的边界上），读起来更顺，但不一定是改动的字最少。
- 词按 Unicode 的词边界（UAX #29，用 rivo/uniseg）切：有空格的文字一个词一个单位，汉字与平假名一个字一个单位，片假名连在一起；分词按词典切中文的话要 lexical，这里不依赖它。
- 字按码位比，与参照实现一致；组合字符与表情的连写序列可能从中间切开。
- “忽略格式”是三个选项：空白（照 git 的 `--ignore-space-change` 与 `--ignore-all-space`；不忽略换行）、大小写（Unicode 简单折叠）、全角与半角（全角 ASCII 与全角空格）。被忽略的不同之处在相同的片段里同时给出新旧两版的原文。文档的字体、颜色这类格式由读取文档的 Gear 去掉，不进这里。

## JSON 的差异与补丁

- `diffJson` 给出把旧文档改成新文档的补丁：RFC 6902 的 JSON Patch（只用 add、remove、replace；数组按序列比，改动的元素在里面改）或 RFC 7396 的 Merge Patch（RFC 7386 已被它取代）。成员不论顺序，数按值比（1、1.0、1e0 相等，同 RFC 6902 的 test）。新文档的对象里有值为 null 的成员时，Merge Patch 写不出来，结果是 `problem: null_value`。
- `applyJsonPatch` 依次执行 JSON Patch；有一步失败，文档不改，结果给出是第几步、什么问题。`applyMergePatch` 执行 Merge Patch，不会失败。对象的成员保持原来的顺序，新加的排在最后。
- 用例：json-patch-tests 的全部用例（含它标为停用的、按 RFC 本该成立的几个；有两个用例的操作里同一个成员写了两次，用例的 JSON 装不下，没有收），RFC 6902 附录 A，RFC 7396 第 3 节与附录 A。

## XML 的差异与补丁

还没有做。计划照 RFC 5261（XML Patch）：比较时属性不论顺序、命名空间按 URI，差异写成 RFC 5261 的补丁，并能执行这种补丁。Go 没有现成的 XML 比较库。

## 性能目标

服务的需求：launchpad 在同一进程里调，比较合同、制度这类文档的两版，结果给界面显示。

- 约 2 万字、200 段的文档，三种比法每次各在 10 ms 以内；
- 常驻内存不随调用增长，单次调用分配的内存在文本大小的 100 倍以内。

（目标待维护者确认，见下一节的读数。）

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

每个候选先跑共用的用例：字级与“忽略”的部分要求与用例逐段相同；段落级与词级只要求拼回两版原文、每段是完整的单位、改动的单位数与参照一样少（最少的改法不止一种时，放在哪里不算对错）。长文档的部分用一份生成的 200 段中英文文本的两版（`tests/cases/diff-text-long.json`）。

还没有测量。功能试跑时看到的：

- `sergi/go-diff` 是同一算法的 Go 移植；短用例全对，长文档的字级与参照不同（它的逐行预比对之后重比改动的行时，结果与 Python 版不同），还会给出空的片段。
- `aymanbagabas/go-udiff`（gopls 的 diff）不做语义整理，字级用例错 15 个；段落级给出的改动数最少。
- `pmezard/go-difflib` 照 Python difflib 的 SequenceMatcher，不保证改动最少，段落级错 1 个、长文档的词级错。
- JSON：`evanphx/json-patch` 应用 JSON Patch 时错 7 个（整个文档的替换、`/-1` 这类下标、空名字的成员、缺 value 的 test、前导零的下标），生成 Merge Patch 时不认非对象的文档，也不报写不出的 null。JSON Patch 的生成几个库都能得出正确的补丁，补丁的写法各不相同（这里不比条数）。生成的部分只计生成补丁的时间，核对用的应用不计时。
- 没有比的：`hexops/gotextdiff` 已归档，由 go-udiff 接续；Rust 的 `similar` 要经 cgo 或 WASM 调，identifier 的语言比较已量出同一算法 Go 与 Rust 在波动之内、跨边界还要多花，这里没有理由另作一次。


## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
