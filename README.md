# diff

比较一段文本或一份结构化文档的两个版本。有差异是正常的结果，不是错误；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`；每个用例的 `source` 写明期望值的出处，`diff-text.json` 由 `tests/make` 从 `tests/sources/diff-match-patch/` 里参照实现的输出写出。
- Go：`github.com/ZhijieGears/diff/v2`；`diff.New(dataDir, cfg)` 实现生成的 `gen.Handler`，`diff.Open` 给出 HTTP 处理器，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。没有数据，`dataDir` 不用。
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

- `diffXml` 给出把旧文档改成新文档的 RFC 5261（XML Patch）补丁：根元素 `<diff>` 下的 add、replace、remove。元素与属性按命名空间与本地名比，不论前缀；属性不论顺序；命名空间声明本身、XML 声明、文档类型声明与根元素外的空白不比（RFC 5261 改不了序言）。`whitespace: ignore` 时只含空白的文本不比，补丁在改动的地方可能去掉它们。
- 子节点按序列比（与段落级相同的比法），名字相同的元素在里面改，文本、注释、处理指令整个替换，根元素改了名字整个替换。选择器只用名字与位置（`doc/item[3]/text()`），不用按值的条件；一个父元素的子节点从最后一处改动往前改，前面兄弟的位置在轮到它们之前不变。补丁里先加新节点、再删旧节点，并先删旧的文本，任何时候都不会有两个文本节点挨着（挨着的文本会被合并，见 RFC 5261 4.3.5）。新加的节点按新文档写，它们从外面继承的命名空间用补丁自己的前缀，应用的一方按 RFC 5261 4.2.3 换成目标里的前缀。
- `applyXmlPatch` 执行 RFC 5261 的补丁：选择器是它第 8 节的 XPath 子集（名字、`*`、位置、属性值、子元素值、`.` 的值、`text()`、`comment()`、`processing-instruction()`、`@`、`namespace::`、`id()`），`id()` 认 `xml:id`。有一步失败，文档不改，结果给出第几步与 RFC 5261 5.1 节的错误名（另加 `invalid_document`：文档本身不是合规的 XML）。目标里没有补丁所用命名空间的声明时，加进来的元素自己声明它（照 dnault/xml-patch 的做法），不报错。
- 打好补丁的文档重新写出：序言照原样；属性按原来的顺序、用双引号；没有子节点的元素写成 `<a/>`；CDATA 与字符引用写成转义的文本（转义照 Canonical XML）。文档是 Unicode 字符串，XML 声明里的编码不起作用；五个预定义实体以外的实体使文档不合规（encoding/xml 不读 DTD）。
- 用例：RFC 5261 附录 A 全部 18 例（A.5 与 A.16 的空白照第 4.3.5、4.5.6 节的合并规则，附录的空白与它们不一致），dnault/xml-patch 的回归用例里用 RFC 5261 选择器的部分，契约规则的用例；结果写法与来源不同的，生成脚本用 lxml 按带注释的 Canonical XML 核对相同。另有一个随机生成文档对的测试：diffXml 的补丁经 applyXmlPatch 后与新文档相同。
- 只有自己的代码：Go 没有 XML 比较或 RFC 5261 的库；Python 的 xmldiff 3.0 是另一种模型（命名空间声明算改动，默认去掉空白文本，不看根元素外的注释），输出它自己的动作列表，在差异用例上与这里“相同或不同”的判断只在这三点上不一致，不能当候选。
- 耗时：差异用例平均约 5.6 µs，应用约 4.4 µs（gearbench v0.7.0 两轮，相差不到 2%，别的程序占着约 1.2 核；原始输出在 `bench/results/2026-12-05-972b2bd/`）。

## 候选与选择

服务的需求：launchpad 在同一进程里调，比较合同、制度这类文档的两版，结果给界面显示。长文档（约 2 万字、200 段）词级量到约 5.4 ms、字级约 1.2 ms。

没有加载单位：没有数据与模型，包初始化时也不建表、正则或 map（`GODEBUG=inittrace=1` 量到 `ops` 与根包初始化时不分配，ogen 生成的 `gen/` 为 6 个操作分配 2048 B，在 gearcheck 的额度内），每次调用现算；配置只有共用的 `lazy`，没有单位可懒加载。加载的读数（整个 Gear 启动）在 `candidates.yaml` 的 `load`。

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

每个候选先跑共用的用例：字级与“忽略”的部分要求与用例逐段相同；段落级与词级只要求拼回两版原文、每段是完整的单位、改动的单位数与用例一样（最少的改法不止一种时，放在哪里不算对错；超过查找上限时整段删去与插入）。长文档的部分用同一粒度的全部用例，加一份生成的 200 段中英文文本的两版（`diff-text.json` 里 note 为 long document 的用例）。

全部部分用自己的代码。各项读数在 [`candidates.yaml`](candidates.yaml)；原始输出：JSON 的六个计时的部分在 `bench/results/2026-12-06-95877f5/`，其余是 v1.2.2 时量的——文本在 `bench/results/2026-12-05-fdb6a2f/`，短用例的 JSON Patch 应用与 Merge Patch 生成在 `bench/results/2026-12-05-b71fdce/`，XML 在 `bench/results/2026-12-05-972b2bd/`。

- 文本的六个部分现成的候选都有用例不过，通过适配的只有自己写的，不再计时（适配已定，不测）：`sergi/go-diff` 是同一算法的 Go 移植，但没有查找的上限（不设时间上限时照算最少的改法，设了时结果随机器忙闲而变），超过 4096 步的用例错，字级的长文档也与参照不同；`aymanbagabas/go-udiff` 只认 `\n` 为换行、字级不做语义整理；`pmezard/go-difflib` 不保证改动最少。表里的耗时是 v1.2.2 时量的。
- 一次比较的耗时：短用例段落级约 2 µs、词级约 6.5 µs、字级约 17.5 µs，“忽略”的选项约 1.4 µs；约 2 万字的长文档段落级约 0.17 ms、词级约 5.4 ms、字级约 1.2 ms。词级的大头是 UAX #29 的切词。
- JSON 的四种操作，自己的代码在短用例与长文档上都最快。JSON 的解析用 Go 1.27 的 `encoding/json/jsontext`（与 `json.Decoder` 相同的选项），不需转义的字符串直接写出：改之前（`2026-12-05-ad189dc/`）长文档的 Patch 应用比 `evanphx/json-patch` 慢 1.7 倍，剖析看到时间花在逐个字符串调 `json.Marshal`（35%）、`Decoder.Token`（25%）与多余的整份复制（10%）。改后输出逐字节不变。
- JSON Patch 的生成：四个候选都能得出正确的补丁；自己的约 2.5 µs，现成的约 3.9–5.1 µs；长文档约 2.5 ms，现成的 4.8–5.4 ms。契约定了补丁的写法（操作的次序、数组按序列比、数按值比），现成的库写法各不相同。
- JSON Patch 的应用：`evanphx/json-patch` 错 8 个（替换整个文档、`/-1` 这类下标、空名字的成员、缺 value 的 test、前导零的下标、1.0 与 1 的 test），短用例因此不计时；长文档自己的约 1.1–1.2 ms，它慢约 25%。自己的 CPU 时间（约 2.1 ms）比耗时多、也比它（约 1.8 ms）多约 15%：ops 里没有 goroutine，多出来的是并发 GC 在别的核上回收的——自己每次分配 0.93 MB、1.8 万次，它 0.44 MB、0.44 万次；GOGC=off 时自己的 CPU 时间约 1.0 ms、与耗时相同，它约 1.3 ms（bench 里 `go test -bench BenchmarkParts -benchtime=300x`，同一提交）。一次 1 ms 上下的差别对项目没有实际差别，所以不改选择；以后要省 CPU，先减少解析时的分配。
- Merge Patch：生成时 `evanphx/json-patch` 不认非对象的文档、对写不出的 null 不报，错 3 个，短用例因此不计时，长文档慢约 14%（1.99 ms 对 1.75 ms，两轮的波动不到 3%）；应用时两者都对，它短用例慢约 1.9 倍（2.5 µs 对 1.3 µs）、长文档慢约 3.1 倍（5.5 ms 对 1.75 ms）。
- 长 JSON 文档（200 条订单记录、约 50 KB 的两版，由 `bench/cases/longjson.go` 生成，补丁也由它照改法写出）只用来比性能，正确与否看“改出来是不是新版”。`wI2L/jsondiff` 默认与 `gomodules.xyz/jsonpatch` 的数组按下标比，补丁有 1899 条操作、约 123 KB，自己的与 jsondiff 的 LCS 选项是 84 条、约 6.6 KB，差约 18 倍。
- 常驻内存：每个候选的程序都比基线多约 100 KiB 的用例数据（基线不读用例）；自己的代码另有约 230 KiB 来自包里的文本比较（uniseg 的表），JSON 的候选 `evanphx/json-patch` 只多约 10 KiB。XML 的代码（encoding/xml）又多约 80 KiB，包的常驻内存约 433 KiB。这是整个包的，不随调用增长。
- 十七个部分都已足够强——用例全过、没有硬性缺陷，每次比较从约 1 µs 到 5.4 ms（长文档的词级），换实现对界面没有实际差别——所以不再找新的候选、不另测；判断与数字在各部分的 `strong`。没有测而列着的：`hexops/gotextdiff`（gopls 的 diff 在 2020 年的副本，同源的 go-udiff 已经测过）；Rust 的 `similar`（identifier 量过同一算法 Go 与 Rust 在波动之内，跨 WASM 或 cgo 的边界还要多花）；Python 的 `xmldiff` 与 Java 的 `dnault/xml-patch` 只当参照。

测量：Go 1.27.4，性能电源模式。JSON 的六个部分用 gearbench v0.13.1 -quiet 1.5 两轮（`2026-12-06-95877f5`），两轮之间各候选相差最多约 11%（wI2L/jsondiff 的长文档生成、gomodules.xyz/jsonpatch 的短用例生成），自己的不到 9%，量时机器上别的程序占着约 1.2–1.3 核。v1.2.2 时的几次用 gearbench v0.7.0 两轮，每轮每个候选 5 次取中位数；`2026-12-05-fdb6a2f` 那次两轮之间各候选相差最多约 12%，其余不到 7%，别的程序占着约 1.4 核；`2026-12-05-b71fdce` 那次相差不到 4%，别的程序占着约 1.2 核。差别在两轮的波动之内的不算证据。候选库出了新版本、或者要比新的库时复测。

用例的出处：文本用 diff-match-patch 20241021 的 Python 版（Diff_Timeout 0）的输出，存在 `tests/sources/diff-match-patch/`，`tests/make` 把其中每一条写成 `diff-text.json` 的一个用例；“忽略”的选项、`\r` 分段、超过查找上限与一字一词的用例由 `tests/make` 照契约写。JSON Patch 的应用取 json-patch-tests，出错用例的 index 与 problem 照契约写、逐条对照上游的出错说明核对过（`bench/results/2026-12-05-cases/verify-errors.txt`）；RFC 6902、7396、5261 的例子与 dnault/xml-patch 的回归用例写明网址；契约规则的用例照契约手写（`source: reference`）。XML 结果写法与来源不同的，写用例时用 lxml 按带注释的 Canonical XML 核对过相同。

别的运行时的参照只存输出，`TestReferenceOutputs` 逐条比（每条有输出，已知不同的写明理由；漏的、重复的、没有理由的跳过与已经一致的“不同”都报错）。导出它们的脚本不提交，见提交 573de53 的 `tests/sources/diff-match-patch/*.py`：

- `tests/sources/diff-match-patch/short.json`、`long.json`：diff-match-patch 20241021（CPython 3.14.4）在短文本与两份 200 段长文档上的输出，设置写在文件的 `reference` 里；全部与用例相同。
- `tests/sources/xmldiff-diff-xml.json`：xmldiff 3.0（CPython 3.14.4、lxml 6.2.1）在 `diff-xml.json` 每个用例上的动作列表或错误，比“相同或不同”；三条不同，理由写在条目里。
- `tests/sources/xml-patch-apply-xml-patch.json`：dnault/xml-patch 0.3.1（OpenJDK 25.0.4.1，Maven Central 的 jar）在 `apply-xml-patch.json` 每个用例上的结果文档或错误，文档按带注释的 Canonical XML 比；十三条不同（命名空间声明的改动它没实现、选择器不用补丁的默认命名空间、`xml:id`、根元素外的注释、契约拒绝而它放过的六种写法），理由写在条目里。

## 跟随的上游

全部是自己的实现，各自跟随的上游与对照：

- 文本：diff-match-patch（https://github.com/diff-match-patch-python/diff-match-patch）的 Python 版与它的测试；出新版本时用提交 573de53 的脚本重新导出 `tests/sources/diff-match-patch/` 的输出，`tests/make` 重新生成用例。没有发布时每年查一次。
- JSON：RFC 6902、6901、7396 与 json-patch-tests（https://github.com/json-patch/json-patch-tests）；它有新提交时把新用例补进 `apply-json-patch.json`，每年查一次。
- XML：RFC 5261 与 dnault/xml-patch 的回归用例；后者 2018 年以后没有发布，每年查一次有没有新提交。xmldiff 或 dnault/xml-patch 出新版本、或者加了 XML 的用例时，重新导出 `tests/sources/` 下它们的输出。
- 候选库（`sergi/go-diff`、`go-udiff`、`wI2L/jsondiff`、`evanphx/json-patch` 等）出了新版本、或者要比新的库时，重跑 `bench/` 的用例与测量。

## 版本

Go 1.27.4。

从 1.x 升到 2.0.0：HTTP 契约（`contract/openapi.yaml`）没有改动，远程调用与按契约生成的客户端照旧能用；不兼容的是 Go 接口（launchpad `docs/platform/gears.md` 第 7 节），在进程内直接调的要改：

- 模块路径改为 `github.com/ZhijieGears/diff/v2`，导入路径跟着改。
- `diff.New()` 改为 `diff.New(dataDir, cfg)`，返回 `(*Gear, *gearkit.Units, error)`；没有数据，`dataDir` 不用，`cfg` 是 `gearkit.Config`。
- 新增 `diff.Open(dataDir, cfg)`，直接给出 HTTP 处理器；`diff.Handler`、`diff.Manifest` 与各操作的方法不变。
- 清单的 `config` 多了可选的 `lazy`（加载单位的懒加载），旧的配置照样有效。

## 许可证

Apache-2.0。
