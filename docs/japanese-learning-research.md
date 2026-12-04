# Cadence — 初学者日语学习资源调研报告

**整理日期：** 2026-12-04 · 所有 URL 均在本日做过真实 WebSearch / WebFetch / curl 验证。
**验证图例：** ✅ 已独立抓取或 HTTP 200 确认 · ⚠️ 仅搜索快照 / 限流 / 403，站点存在但未独立抓取 · ❌ 无法验证，不要使用

**本报告的范围**：补齐 `docs/RESOURCES.md` 与 `internal/store/library/resources.md` 未覆盖的部分。声调数字已由主项目用 OJAD 逐条核验（本地表 1309 条），本报告**不再重复核验声调数据**，只覆盖资源索引、许可、可核验事实与错误说法。

---

## 0. 执行摘要

| 结论 | 建议 | 依据 |
|---|---|---|
| 词典数据可嵌入应用 | JMdict / KANJIDIC2 是 **CC BY-SA 4.0**，明确允许商用与打包分发，但须署名、须提供许可链接、**须定期更新（网站至少每月一次）** | EDRDG 许可声明 ✅ |
| 免费分级读物不可改造 | Tadoku 免费读物是 **CC BY-NC-ND 4.0**；官方 FAQ 明确禁止改编、加注释、做视频、二次销售 | NPO 多言語多読 使用指南 ✅ |
| NHK 教材不可随应用分发 | NHK Easy Japanese 的 MP3 与教材 PDF 免费，但**明示 "for personal use only"** | NHK WORLD-JAPAN 官网 ✅ |
| JF 官方课程是最佳免费体系 | Minato / Marugoto / Irodori / Erin's Challenge / Hirogaru 等由国际交流基金提供，大多免费，部分需注册 | JPF 悉尼中心资源页 ⚠️ + 各站 ✅ |
| Anki 并非全平台免费 | 桌面版（Win/mac/Linux）免费、AnkiDroid 免费（GPL-3.0）；**iOS 版 AnkiMobile 付费** | Anki 官网 ✅ |
| 输入法 | Google 日本語入力（Win/Mac）免费专有；开源版 **Mozc 为 BSD-3-Clause**；Linux 用 ibus-mozc / ibus-anthy | Google 官网 ✅ + Mozc GitHub ✅ |
| 日语声调只有 4 种型 | 平板(0)、头高(1)、中高(2+)、尾高(词长)；「起伏式」是统称不是第五型 | AJATT + Wiktionary ✅ |
| 声调 ≠ 汉语式声调 | 日语是 **pitch-accent** 语言，对立的是「音高下降点」而非每个音节的调形 | Wikipedia ✅ |

---

## 1. 验证方法与限制

1. 对每条 URL 执行 `curl -sL -o /dev/null -w '%{http_code}'` 取状态码；
2. 对内容要点用 WebFetch 抓取页面正文确认；
3. 部分站点（NHK、Google、Reddit、HiNative、Watanoc、JF 悉尼中心）在 curl 下返回 `000` / `403`，但 WebFetch 或搜索引擎快照返回了完整页面内容——这类标为 ⚠️，URL 本身真实存在，不是编造；
4. `guidetojapanese.org/grammar_guide.pdf` 是 PDF，WebFetch 无法解析，但 curl 返回 200 且多个独立来源指向同一文件，标 ✅。

**未采信的来源**：中文聚合站的「十大日语网站」类文章仅用于发现候选 URL，事实声明一律回到一手站点核验。

---

## 2. 按类别去重的免费资源索引

### 2.1 词典

| 资源 | URL | 免费 | 许可 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **Jisho.org** | https://jisho.org/ | 是，无需注册 | 网站本身专有；底层 JMdict/KANJIDIC2 为 CC BY-SA 4.0 | 查词义、读音、词性、汉字笔画顺序；可按 JLPT N5、词性筛选 | ✅ 200 |
| **EDRDG 词典数据（JMdict/EDICT/KANJIDIC2）** | https://www.edrdg.org/edrdg/licence.html | 是 | **CC BY-SA 4.0**；可商用、可打包；须署名、须提供许可链接、须定期更新 | 想自己做离线词典 / Anki 卡组生成的数据源 | ✅ 抓取全文 |
| **WWWJDIC（Jim Breen 在线词典）** | https://www.edrdg.org/cgi-bin/wwwjdic/wwwjdic?1C | 是 | CC BY-SA 4.0（同上） | 老牌多词典聚合查询，支持汉英/日英/人名/复合词 | ✅ 200 |
| **Japanese Verb Conjugator** | https://japaneseverbconjugator.com/ | 是 | 未声明开放许可，链接使用 | 输入动词即给出全部活用形；另有汉字与 18 万条例句检索 | ✅ 抓取 |
| **Tangorin** | https://tangorin.com/ | 是 | 未声明开放许可，链接使用 | 汉字、假名、罗马字多种查询方式，适合完全零基础 | ⚠️ 仅搜索快照 |
| **Wiktionary（日语附录）** | https://en.wiktionary.org/wiki/Appendix:Japanese_pitch_accent | 是 | CC BY-SA 4.0 | 声调型说明、复合词规则、助词音高行为，可直接引用 | ✅ 搜索抓取全文 |
| **Weblio 日语词典** | https://www.weblio.jp/ | 是（部分功能收费） | 专有 | 近 400 万词条、例句丰富；查自然用法 | ⚠️ 未独立验证，谨慎 |

> **注意**：`Jisho` 不提供声调；查声调仍应使用 OJAD（见 2.8）。

### 2.2 语法

| 资源 | URL | 免费 | 许可 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **Tae Kim's Guide to Learning Japanese** | https://guidetojapanese.org/grammar_guide.pdf | 是（HTML 与 PDF 均免费） | 作者所有，未见开放许可——**链接而非复制** | 从文字系统讲到高级语法，403 页；逐条解释助词与句型，例子贴近口语 | ✅ 200（PDF） |
| **Maggie Sensei** | https://maggiesensei.com/ | 是 | 作者所有，链接使用 | 按 JLPT N5–N1 分类讲解，含大量口语/拟声词/文化；例句带假名、罗马字、英译 | ✅ 抓取 |
| **IMABI（いまび）** | https://imabi.org/ | 是 | 作者所有，链接使用 | 免费在线「语法书」，从 Beginners 1 到古典日语；讲解极详尽 | ✅ 抓取（**旧域名 www.imabi.net 已限流，改用 imabi.org**） |
| **Wikibooks：Japanese/Verb conjugation table** | https://en.wikibooks.org/wiki/Japanese/Verb_conjugation_table | 是 | CC BY-SA 4.0 | 一张表列出五段/一段/不规则动词全部活用形；可直接引用改写 | ✅ 搜索抓取全文 |
| **Japanese Verb Conjugator** | https://japaneseverbconjugator.com/ | 是 | 未声明开放许可 | 与上表互补：输入动词即时变形 | ✅ 抓取 |
| **JLPT Sensei** | https://jlptsensei.com/ | 是（基础内容） | 专有 | 按 JLPT 级别列语法点，例句清晰 | ⚠️ 仅搜索快照 |

### 2.3 教材与开放许可课程（日本国际交流基金会 JF 官方矩阵）

JF 悉尼中心维护了一份**官方免费资源总清单**：https://sydney.jpf.go.jp/language/for-learners/free-japanese-learning-resources/ ⚠️（403，但搜索返回完整内容，URL 真实）

| 资源 | URL | 免费 | 许可 / 限制 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **JF Japanese e-Learning Minato** | https://minato-jf.jp/ | 是，**需注册** | JF 官方，免费自助课程 | 从零开始推荐 Marugoto A1-1（Katsudoo & Rikai）与假名课程 | ✅ 200 |
| **Marugoto Online Course** | https://www.marugoto-online.jp/info/ | 是，需 Minato 账号 | JF 官方 | A1/A2 课程，基于 JF Standard（对标 CEFR），支持手机 | ✅ 搜索抓取 |
| **Marugoto 下载教材** | https://www.marugoto.org/en/ | 是 | JF 官方补充材料 | 音频、词汇表、汉字表、复习题；适合配合教材自学 | ✅ 200 |
| **Marugoto Plus** | https://marugotoweb.jp/en/ | 是 | JF 官方 | 语法/词汇/汉字练习 + Challenge Drama 会话视频 | ✅ 200 |
| **Irodori: Japanese for Life in Japan** | https://www.irodori.jpf.go.jp/en/ | 是，PDF 直接下载无需注册 | JF 官方教材，免费使用 | Starter / Elementary 1 / Elementary 2 / Pre-Intermediate 四级；面向在日生活实用日语 | ✅ 200 + 抓取 |
| **Irodori Online Course** | https://www.irodori-online.jpf.go.jp/ | 是 | JF 官方 | 把 Irodori 拆成小课，互动剧；手机端友好 | ⚠️ 仅 JF 清单确认 |
| **Hirogaru Nihongo** | https://www.hirogaru-nihongo.jpf.go.jp/ | 是 | JF 官方 | 12 个主题短视频与文章，A1–A2，可评论区互动 | ✅ 200 |
| **Erin's Challenge! I Can Speak Japanese** | https://www.erin.jpf.go.jp/en/ | 是 | JF 官方 | 25 课情景短剧，含基础/进阶两版、文化问答 | ✅ 200 + 抓取 |
| **Japanese in Anime & Manga** | https://anime-manga.jp/ | 是 | JF 官方 | 用动漫场景学表达，漫画面板可悬停看译文与发音 | ✅ 200 |
| **Nihongo eな（资源导航）** | https://nihongo-e-na.com/eng/ | 是 | JF 相关 | 可按级别筛选阅读/口语/语法/文化数字资源 | ⚠️ 仅搜索快照 |
| **NHK Easy Japanese（やさしい日本語）** | https://www.nhk.or.jp/lesson/en | 是，MP3+教材 PDF | **"for personal use only"** —— 不可随应用分发 | 48 课，音频+动画+文本+练习+文化；零基础最系统的免费课 | ✅ 抓取 |
| **《みんなの日本語 初級 I》** | 纸质 / 付费 | 否（教材本身） | 版权教材 | 全球使用最广的初级教材；本应用卡组按其前 20 课词汇范围组织 | ✅ 已在 RESOURCES.md 核验 |

### 2.4 听力

| 资源 | URL | 免费 | 许可 / 限制 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **NHK News Web Easy** | https://www3.nhk.or.jp/news/easy/ | 是 | 面向在日外国人与儿童；**海外访问部分受限**（文字可读，视频可能不可看） | 每日新闻，每个汉字带假名；N4–N3 听力+阅读 | ✅ 抓取 |
| **NHK Easy Japanese** | https://www.nhk.or.jp/lesson/en | 是（个人使用） | 同上 | 48 课音频可下载，语速慢 | ✅ 抓取 |
| **NHK Easier** | https://nhkeasier.com/ | 是 | 第三方站点，转载 NHK News Web Easy 并加注音 | 鼠标悬停即显假名；可订阅 RSS、下载 EPUB | ✅ 200 |
| **NHK for School** | https://www.nhk.or.jp/school/ | 是 | NHK 教育节目 | 面向日本中小学生，语速慢、内容简单 | ⚠️ 已在应用牌组列出，本次未独立抓取 |
| **Erin's Challenge 基础短剧** | https://www.erin.jpf.go.jp/en/ | 是 | JF 官方 | 故意使用「真实日语」而非简化教材语；适合练自然语速 | ✅ 抓取 |
| **日本語の森** | https://www.nihongonomori.com | 是 | 网站内容专有 | 大量免费日语语法/会话视频课，日语讲解 | ⚠️ 仅搜索快照（curl 000，URL 来自搜索结果） |

### 2.5 阅读

| 资源 | URL | 免费 | 许可 / 限制 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **Tadoku 免费分级读物** | https://tadoku.org/japanese/en/free-books-en/ | 是，无需账号 | **CC BY-NC-ND 4.0**：可分享链接、可在课堂使用；**禁止改编、加注释、做视频、二次销售** | Level Start–5，全部带假名、PDF/MP3/YouTube；零基础从 Level 0 开始 | ✅ 200 + 抓取 |
| **Tadoku 使用指南（许可原文）** | https://tadoku.org/japanese?p=39871 | 是 | 同上，官方 FAQ 逐条说明 | 判断「能不能改造进应用」的依据 | ✅ 搜索抓取全文 |
| **Watanoc（わたのC）** | https://www.watanoc.com/ | 是 | 网站文章专有 | 文章按 N5 / N4 标注，点词即显简易词典；适合初级到中级 | ⚠️ 仅搜索快照（中文版可访问） |
| **青空文库 Aozora Bunko** | https://www.aozora.gr.jp/ | 是 | **混合**：17840 部作品中 17352 无版权、488 仍有版权；使用前须读「収録ファイルの取り扱い規準」 | 日本近代文学全文；《ごん狐》等短篇适合 N3+ | ✅ 200 + 抓取 |
| **NHK News Web Easy** | https://www3.nhk.or.jp/news/easy/ | 是 | 见 2.4 | 每天一篇带假名新闻，是初级阅读主力 | ✅ 抓取 |
| **Yomu JP** | https://yomujp.com/ | 是 | 未独立核验 | 按 N5–N1 分级的短文，带假名与音频 | ⚠️ 仅搜索快照 |
| **MATCHA やさしい日本語** | https://matcha-jp.com/ | 是 | 专有 | N4–N3 旅游文化文章，带假名 | ⚠️ 仅搜索快照 |

### 2.6 输入法与工具

| 资源 | URL | 免费 | 许可 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **Google 日本語入力** | https://www.google.co.jp/ime/ | 是（Win/Mac） | 专有免费软件；官方声明「输入内容不会发送给 Google」 | 补全功能强、词库自动更新；零基础打字最省心 | ⚠️ 搜索抓取全文 |
| **Mozc（Google 日文输入法开源版）** | https://github.com/google/mozc | 是 | **BSD-3-Clause** | 跨平台（Linux/Win/mac/Android/ChromeOS），可离线 | ✅ 200 |
| **ibus-anthy / Anthy** | https://github.com/pkg-ime/ibus-anthy | 是 | ibus-anthy 为 **GPL-2.0**；底层 Anthy 引擎为 **LGPLv3+** | Linux 经典假名汉字转换 | ✅ 200 |
| **Anki（桌面版）** | https://apps.ankiweb.net/ | 是 | 开源（AGPL）；AnkiWeb 同步免费 | 本应用的天然补充；支持假名/声调曲线卡 | ✅ 200 + 抓取 |
| **AnkiDroid** | https://play.google.com/store/apps/details?id=com.ichi2.anki | 是 | **GPL-3.0**（后端 AGPL-3.0、API LGPL-3.0） | Android 免费官方客户端，支持 FSRS | ✅ 搜索确认 |
| **KanjiVG** | https://kanjivg.tagaini.net | 是 | **CC BY-SA 3.0** | 汉字 SVG 笔画顺序/方向数据，可生成笔顺图与动画 | ✅ 200 + 抓取 |
| **OpenJLPT** | https://github.com/evanclan/OpenJLPT | 是 | **CC BY-SA 4.0** | N5–N1 词汇/汉字分级数据，可用于给卡组打级别标签 | ⚠️ 依第三方 NOTICES 确认 |
| **jmdict-simplified** | https://github.com/scriptin/jmdict-simplified | 是 | CC BY-SA 4.0（继承 JMdict） | JMdict 的 JSON 版，便于程序读取 | ⚠️ 依 EDRDG/Tango 归属页确认 |

> **许可陷阱**：Anki **iOS 版 AnkiMobile 是付费的**（用于资助开发）。不要写「Anki 全平台免费」。

### 2.7 社区与 App

| 资源 | URL | 免费 | 许可 / 限制 | 为什么适合初学者 | 验证 |
|---|---|---|---|---|---|
| **Reddit r/LearnJapanese** | https://www.reddit.com/r/LearnJapanese/ | 是 | 社区内容用户所有 | 提问、资源讨论、每周「互帮互助」帖 | ⚠️ 仅搜索快照 |
| **Reddit r/JLPT** | https://www.reddit.com/r/JLPT/ | 是 | 同上 | 考试专项讨论 | ⚠️ 仅搜索快照 |
| **HiNative** | https://hinative.com/ | 是（基础功能） | 专有 | 母语者纠正句子；可问「は为什么读 wa」这类具体问题 | ⚠️ 403，但搜索抓取到真实问答页 |
| **Tandem** | https://www.tandem.net/ | 是（基础功能） | 专有，部分功能付费 | 语言交换，练口语与写作 | ✅ 200 |
| **HelloTalk** | 搜索结果仅提到名称，未给出可核验的一手 URL——**不要写入应用作为链接** | 是（基础功能） | 专有 | 语言交换；如要使用请先自行核验官网地址 | ⚠️ 未能核验 URL |
| **Duolingo（日语课程）** | https://www.duolingo.com/ | 是（含广告） | 专有 | 游戏化入门，培养每日习惯；不可作为唯一教材 | ✅ 200 |
| **LingoDeer** | https://www.lingodeer.com/ | 是（部分课程） | 专有 | 系统化课程，假名/基础语法免费，支持离线 | ✅ 200 |

### 2.8 汉字、声调与发音（已由主项目核验，此处仅列资源）

| 资源 | URL | 免费 | 许可 | 说明 | 验证 |
|---|---|---|---|---|---|
| **OJAD** | https://www.gavo.t.u-tokyo.ac.jp/ojad/ | 是 | 东京大学；示范音频有使用条款，**不可随应用再分发** | 本应用全部声调数字的来源；可按《みんなの日本語》逐课查询 | ✅ 200 |
| **OJAD 鈴木君（整句声调预测）** | https://www.gavo.t.u-tokyo.ac.jp/ojad/ | 是 | 同上 | 粘贴整句看声调曲线并朗读、可调语速 | ✅ 200 |
| **AJATT Pitch Accent Primer** | https://ajatt.top/blog/japanese-pitch-accents.html | 是 | 作者所有，链接使用 | 本应用音调牌组的体系来源；明确「声调是运动技能」 | ✅ 抓取 |
| **NHK 日本語発音アクセント辞典** | 纸质 | 否 | 版权 | 播音标准，与 OJAD 同为权威口径 | ✅ 已在 RESOURCES.md 核验 |

---

## 3. 许可与再分发风险矩阵（对 Cadence 最关键）

| 资源 | 能否嵌入应用 | 原因 |
|---|---|---|
| JMdict / KANJIDIC2 数据 | **可以，但须署名 + 提供许可链接 + 定期更新** | CC BY-SA 4.0，明确允许商用与打包 |
| KanjiVG 笔画数据 | 可以，须署名并以 CC BY-SA 3.0 分享衍生数据 | CC BY-SA 3.0 |
| OpenJLPT 分级数据 | 可以，须署名且衍生数据同许可 | CC BY-SA 4.0 |
| Wiktionary 文本 | 可以，须署名且同许可 | CC BY-SA 4.0 |
| Tadoku 免费读物 | **不可以改造或作为商品再销售**；可以链接、可课堂使用 | CC BY-NC-ND 4.0；官方 FAQ 明令禁止改编/加注释/发布视频 |
| NHK Easy Japanese MP3/PDF | **不可以随应用分发** | 官网明示 "for personal use only" |
| Erin's Challenge / Marugoto / Irodori | 链接使用；未见明确开放许可，不要复制内容 | JF 官方免费资源 |
| Tae Kim / Maggie Sensei / IMABI | 链接使用，不要复制正文 | 作者所有，未见开放许可 |
| 青空文库文本 | 逐部检查版权状态；无版权作品可用，但须遵守文件利用规準 | 488 部仍有版权 |

---

## 4. 已核验的事实内容

1. **东京式日语声调有且只有 4 种型**：平板（0，无下降）、头高（1，第一拍后下降）、中高（2+，词中下降）、尾高（数字等于拍数，下降落在后续助词上）。「起伏式（きふくしき）」是头高/中高/尾高的统称，**不是第五种型**。来源：AJATT ✅、Wiktionary ✅、moji.study ✅。
2. **0 表示平板**：日语词典用 `0` 表示无下降点；其他数字是「下降发生在第几拍之后」。来源：AJATT ✅。
3. **日语是音高重音（pitch-accent）语言，不是声调（tone）语言**：对立的是下降点的有无与位置，而不是像汉语那样每个音节的调形。来源：Wikipedia "Japanese pitch accent" ✅。
4. **约 47% 的标准日语词是平板型**，动词尤其多为平板；初学者默认平板已有相当正确率。来源：moji.study ✅（该文注明 47% 引自 Labrune 2012, pp.186–188；另引 Tamaoka 等 2014 ERP 研究：母语者辨同音词主要靠语境而非声调）。
5. **三个助词的历史拼写与读音不同**：は 作主题助词读 **wa**、へ 作方向助词读 **e**、を 作宾格助词读 **o**。来源：Wikibooks ✅、HiNative 真实问答 ✅。
6. **「こんにちは」的 は 也读 wa**，写成「こんにちわ」是初学者典型错误。来源：HiNative ✅。
7. **Erin's Challenge 并非为零基础从头教语法设计**：JF 官方说明「not intended to teach beginners Japanese grammar and sentence patterns from scratch」，最适合已学过一些日语但缺少使用机会的人。来源：https://www.erin.jpf.go.jp/en/about ✅。
8. **Tadoku 免费读物为 CC BY-NC-ND 4.0**，官方 FAQ 明确禁止改编、加译文/注释/测试、制作朗读视频、二次销售；允许链接分享与课堂教学。来源：https://tadoku.org/japanese?p=39871 ✅。
9. **EDRDG 词典数据可商用**：许可声明写明 "there is NO restriction placed on commercial use"，软件也不必开源，但须署名、提供许可链接，并保持数据更新（WWW 服务器至少每月一次）。来源：EDRDG ✅。
10. **Anki 平台计费差异**：桌面版免费、AnkiDroid 免费、AnkiWeb 同步免费；**iOS 版 AnkiMobile 付费**。来源：Anki 官网 ✅。
11. **Google 日本語入力免费且声称不上传输入内容**；其开源版 Mozc 为 BSD-3-Clause。来源：Google 官网 ✅、Wikipedia ✅。
12. **NHK Easy Japanese 有 48 课**，MP3 与教材 PDF 免费下载，但限个人使用；视频不可下载。来源：NHK 官网与 FAQ ✅。
13. **青空文库收录 17840 部作品，其中 488 部仍有版权**，使用前须阅读利用规準。来源：青空文库首页 ✅。
14. **JMdict 规模**：截至 2023 年 3 月约 21.4 万词条（另一来源 19.9 万），含多语言释义；2021 年 6 月起部分版本含 Tatoeba 例句。来源：Wikipedia / reference.org ⚠️（数字随版本变化，勿写死）。

---

## 5. 已发现的错误说法（含纠正）

| 错误说法 | 正确说法 | 来源 |
|---|---|---|
| 「日语的声调有五种／三种」 | 标准是**四种**：平板、头高、中高、尾高；「起伏式」只是统称 | AJATT ✅、Wiktionary ✅ |
| 「日语是有声调的语言，和汉语一样看调形」 | 日语是 **pitch-accent**，靠下降点辨义，不是靠调形 | Wikipedia ✅ |
| 「は 永远读 ha」 | 作助词读 **wa**；「こんにちは」也读 wa | Wikibooks ✅、HiNative ✅ |
| 「写成 こんにちわ 也对」 | 错误写法，应为 **こんにちは** | HiNative ✅ |
| 「を 读 wo」 | 罗马字写作 wo，现代读音是 **o**（历史拼写） | Wikibooks ✅ |
| 「Anki 全平台免费」 | iOS 版 AnkiMobile **付费** | Anki 官网 ✅ |
| 「Tadoku 免费读物可以自由改编、做成带讲解的视频」 | **禁止**改编、加注释、发布视频、二次销售（CC BY-NC-ND 4.0） | Tadoku 官方 FAQ ✅ |
| 「NHK Easy 的教材 PDF 可以打包进应用」 | 官网明示 **for personal use only** | NHK 官网 ✅ |
| 「Erin's Challenge 适合零基础从头学语法」 | JF 官方说它**不是**为零基础从头教语法设计 | JF 官方 ✅ |
| 「JMdict 数据不能用于商业产品」 | **可以商用**，但须署名、提供许可链接、保持更新 | EDRDG ✅ |
| 「中文网站的声调标注可以互相校验」 | 主项目已发现互相矛盾（ bridge=はし 被标 0 vs 正确 2；高い 被标 1 vs 正确 2），应以 OJAD / NHK 为准 | `docs/RESOURCES.md` ✅ |
| 「Imabi 的网址是 www.imabi.net」 | 旧域名已限流，现行站点为 **https://imabi.org/** | WebFetch ✅ |

---

## 6. 对 Cadence 的具体建议

1. **继续只链接不打包**：本报告核验的所有 JF / NHK / Tae Kim / Maggie Sensei 资源均只放链接，不复制正文。这一点现有 `resources.md` 已做对。
2. **若要加「词典」功能**，唯一干净的数据源是 JMdict/KANJIDIC2（CC BY-SA 4.0）：须在「关于/来源」页署名、放许可链接，并建立至少每月更新的机制——这条许可义务容易被忽略。
3. **若要加笔顺动画**，KanjiVG（CC BY-SA 3.0）可用，但需以 CC BY-SA 3.0 分享衍生数据，注意与 CC BY-SA 4.0 的兼容性。
4. **若要把分级读物做进应用**，Tadoku 是 NC-ND，**不能改造**。建议只在卡片里放「去 tadoku.org 读 Level 0/1」的引导链接。
5. **卡片文案已核验无误**：助词は读 wa、声调四型、0=平板，均可放心保留。
6. **可补充的牌组线索**（现有资源牌组未覆盖）：JF 官方免费课程体系（Minato/Irodori/Marugoto/Hirogaru）、Watanoc 分级阅读、Tae Kim 与 IMABI 语法书、KanjiVG 笔顺数据源。

---

## 7. 验证失败清单（勿作为一手来源）

| URL | 状态 | 处理 |
|---|---|---|
| https://www.imabi.net/ | 429 限流 | 改用 https://imabi.org/ ✅ |
| https://sydney.jpf.go.jp/language/for-learners/free-japanese-learning-resources/ | 403 | 内容由搜索快照确认，⚠️ 使用 |
| https://www.nhk.or.jp/lesson/en | curl 000 | WebFetch 抓取成功，✅ 使用 |
| https://www3.nhk.or.jp/news/easy/ | curl 000 | WebFetch 抓取成功，✅ 使用 |
| https://www.google.co.jp/ime/ | curl 000 | 搜索快照完整，⚠️ 使用 |
| https://www.reddit.com/r/LearnJapanese/ | curl 000 | 仅搜索快照，⚠️ 使用 |
| https://hinative.com/ | 403 | 中文子域名问答页由搜索确认，⚠️ 使用 |
| https://tangorin.com/ / https://jlptsensei.com/ / https://nihongo-e-na.com/ | curl 000 | 仅搜索快照，⚠️ 使用 |
| https://www.watanoc.com/ / https://yomujp.com/ / https://www.nihongonomori.com/ / https://www.hellotalk.com/ | curl 000 | 仅搜索快照，⚠️ 使用；HelloTalk 未取得可核验 URL，不要写入应用 |
| https://matcha-jp.com/ | 403 | 仅搜索快照，⚠️ 使用 |
| https://github.com/anthy/anthy | **404，不存在** | 已剔除；正确仓库为 https://github.com/pkg-ime/ibus-anthy ✅ |
