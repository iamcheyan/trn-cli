# trn-cli 中文手册：安装、用法与实测

`trn` 在终端离线翻译中、日、英文本，支持六个互译方向。安装依赖和首次下载所选模型需要联网；权重下载并通过 SHA-256 校验后，翻译不需要联网或 API Key，也没有 API 费用。模型默认使用 CPU，翻译请求只发给本机回环服务。

- [安装](#安装)
- [常用命令](#常用命令)
- [模型选择](#模型选择)
- [缓存与排错](#缓存与排错)
- [4B 实测报告](#4b-实测报告)
- [来源与许可证](#来源与许可证)

## 安装

需要 Python 3.11+。要用默认 4B 或可选 12B，请安装 `gemma` 扩展。如果 `llama-cpp-python` 没有适配当前平台的 wheel，安装时会从源码编译，需要 CMake 和 C++ 编译器。在 GitHub 仓库首页通过 **Code** 复制克隆地址，克隆仓库并进入 `trn-cli` 目录。以下以 Debian/Ubuntu 为例：

```sh
sudo apt install build-essential cmake python3-venv
python3 -m venv .venv
. .venv/bin/activate
python -m pip install '.[gemma]'
trn --version
```

只想用低内存草译档时，可在虚拟环境里执行 `python -m pip install .`，然后明确指定 `trn --small`；基础安装不包含默认 4B 所需的推理依赖。Windows 或 macOS 如需编译 Gemma 依赖，可分别安装 Visual Studio C++ Build Tools 或 Xcode Command Line Tools，以及 CMake；本手册的翻译实测在 Debian 上完成。

## 常用命令

| 选项 | 含义 |
|---|---|
| `-t` / `--to` | 必填目标语言：`zh` 中文、`ja` 日语、`en` 英语 |
| `--from` | 指定源语言；省略时按字符判断。短日语若只有汉字，建议显式写 `--from ja` |
| `--file` | 读取 UTF-8 文本文件 |
| `--stats` | 把模型名和分块数量打印到标准错误，不混入译文 |
| `--inline-kana` | 把假名放在对应的日语汉字后，不增加行数（默认） |
| `--line-kana` | 在每行日语译文下另起一行标注假名 |
| `--no-kana` | 仅输出译文，不加假名；三个假名选项互斥 |
| `--fast` / `--quality` / `--small` | 选择模型档位，三者任选其一；不选默认 4B |

```sh
# 直接翻译：中 → 日
trn --from zh -t ja '到家了给我发个消息。'

# 日 → 中，从管道读取
printf '%s\n' 'お先に失礼します。' | trn --from ja -t zh

# 中 → 英，翻译文件并另存译文
trn --from zh -t en --stats --file notes.txt > notes.en.txt

# 档位切换示例
trn --quality --from en -t ja 'See you tomorrow.'
trn --small --from en -t zh 'See you tomorrow.'
```

省略文本参数和 `--file` 时，`trn` 从标准输入读取；如果直接在终端运行，则提示输入一行。敏感文本建议从文件或标准输入传入，避免把明文写进 shell 历史。

### 日语假名标注

用 `-t ja` 时，默认在对应的汉字后附上括号内的平假名，不增加行数。直接翻译即可，也可用 `--inline-kana` 明确指定：

```sh
trn --from zh -t ja '今天的工作结束了。'
```

```text
今日（きょう）の仕事（しごと）は終（お）わりました。
```

行内模式先按词分段，再对照词里已有的假名，只标注汉字部分。`今日` 按整个词标为 `きょう`，不拆成单字；`終わり` 只标 `終（お）`，不重复标 `わり`。原有换行保留。想用原来的第二行标注方式，可加 `--line-kana`。在支持颜色的终端里，括号和读音显示为灰色；输出到文件或管道时不带颜色，也可用 `NO_COLOR=1` 在终端关闭颜色。

读音由本地词典生成，无需联网或额外调用模型。人名、多音词可能读错；没有读音或无法可靠对齐的词不强行标注。中文、英文译文不受影响。导出纯译文可加 `--no-kana`，例如 `trn --from zh -t ja --no-kana --file notes.txt > notes.ja.txt`。

### 下载与服务管理

```sh
trn models               # 查看档位、文件大小及本地缓存位置
trn download --fast      # 提前下载并校验 4B，离线前可先运行这条
trn download --quality   # 可选：提前下载 12B
trn download --small     # 可选：提前下载小模型
trn start --fast         # 可选：提前把 4B 载入内存
trn status               # 查看服务和当前模型
trn stop                 # 释放常驻模型的内存，不删除权重
# 不再需要 small 时，删除该档缓存，下次使用会重新下载：
trn remove --small
```

第一次翻译会自动启动服务。服务不随系统启动，只常驻一个模型；切换档位时，程序会先停止当前服务再加载新模型。`trn remove` 也会先停止当前服务。服务仅监听 `127.0.0.1`，默认端口为 `47831`，不应通过代理向外暴露。

## 模型选择

| 档位 | 模型 | 下载大小 | 本机实测 RSS | 适用场景 |
|---|---|---:|---:|---|
| 默认 / `--fast` | TranslateGemma 4B Q4_K_M | 约 2.49 GB | 约 4.45 GiB 峰值 | 聊天、邮件初稿、阅读外文；核对日期和术语 |
| `--quality` | TranslateGemma 12B Q4_K_M | 约 7.30 GB | 约 10.7 GiB | 部分商务和敬语上下文更自然，但不保证每条更准；16 GB 主机实测内存偏紧 |
| `--small` | M2M100 418M CTranslate2 INT8 | 约 0.49 GB | 约 0.89 GiB（单条），1.19 GiB（按句批处理） | 实验草译档，短句也可能改错原意；不适合直接使用重要译文 |

- 12B **不会**根据 RAM 自动启用；只有通过参数或 `TRN_MODEL=quality` 主动选择才会加载。较大的模型也可能在孤立短句里漏掉感谢语。
- NLLB-200 600M 和 1.3B INT8 更省内存，但在早期将同一长文整篇输入的测试中重复、漏译，未收录。M2M100 按句处理减少了重复，但没有解决术语和语义错误。详见[多模型对照](../benchmarks/results.md)。
- 磁盘大小和运行时 RSS 不是一回事；表中内存是不同实测中的进程值，不是最低系统内存要求。

## 缓存与排错

| 设置 | 用法 |
|---|---|
| `XDG_CACHE_HOME` | 指定缓存根目录；默认是 `~/.cache`。权重在其下的 `trn/models/` 目录中 |
| `TRN_MODEL` | 默认档位，可设为 `fast`、`quality` 或 `small`；显式档位参数优先 |
| `TRN_PORT` | 更换本机回环端口。`start`、翻译、`status`、`stop` 必须使用相同端口 |
| `TRN_MODEL_PATH` | 高级路径覆盖：指向所选档位对应的已知 GGUF 或 CTranslate2 目录；不会绕过内置校验。不要指向其他模型或存有个人文件的目录，也不要在设置此变量时运行 `trn remove` |

- **装好后默认模型无法启动：**先确认使用的是安装了 `.[gemma]` 的虚拟环境，再用 `trn models` 检查缓存，或用 `trn download --fast` 单独验证下载。
- **断网前准备：**先装依赖并运行 `trn download` 下载要用的档位；更换缓存目录或档位后，先检查文件是否还在。下载中断可重跑，服务器支持范围请求时会续传。
- **Zscaler 等企业代理的证书报错：**模型下载仅放宽 OpenSSL 的 `VERIFY_X509_STRICT` 检查，仍验证证书链、有效期和主机名，也仍校验模型的 SHA-256。如果仍报 CA 不受信任，请按组织流程安装受信任的企业根证书，或在支持的 OpenSSL 环境中用 `SSL_CERT_FILE` 指向组织提供的 PEM CA 证书包。此设置不影响 `pip install`。
- **长文等待久或提示输出达到上限：**用 `--stats` 看分块数；可手动缩短每次输入，核对译文末尾。一次翻译中的各行会分别处理，跨行语境不一定保留。
- **内存吃紧：**运行 `trn stop` 释放驻留内存。可尝试 `--small`，但应接受并核对其质量损失。

## 4B 实测报告

**结论：4B 适合离线草译，但流畅并不等于准确。** 13 次命令全部正常返回，仍发现短句漏译感谢语、公告丢失具体星期几，以及技术文档把“增量复制”译成“增量备份”。重要译文应按原文核对日期、金额、否定、条件和操作步骤。

**测试环境与口径：** `trn-cli 0.2.0`（`11a4025`），TranslateGemma 4B `Q4_K_M`，Debian、Intel Core i5-1155G7、4 个 CPU 推理线程、16 GB RAM。使用标准输入顺序调用同一个常驻服务，每条只测一次；用时从 CLI 命令执行到完整译文返回，不含启动时间。已有模型缓存时，从 `trn start` 到就绪为 **5.08 秒**（含校验和加载，不含下载）；服务进程峰值 RSS 为 **4.45 GiB**。

| 样本 | 数量 | 用时范围 | 中位数 |
|---|---:|---:|---:|
| 短句，覆盖中日英六个方向 | 6 | 2.64–7.67 秒 | 3.65 秒 |
| 长句，含条件、否定与日期 | 3 | 10.09–23.39 秒 | 13.13 秒 |
| 单段，含公告、邮件和通知 | 3 | 12.32–14.10 秒 | 13.86 秒 |
| 多段长文，836 字符、4 段 | 1 | 128.00 秒（2 分 08 秒） | — |

以下为合成测试文本与**未经修正的模型输出**，点评为逐条对照，不是标准化基准或准确率统计。

### 短句

| 编号 | 方向 | 用时 | 原文 | 实际译文 | 点评 |
|---|---|---:|---|---|---|
| S1 | 中→日 | 7.67 秒 | 到家了给我发个消息。 | 家に到着したら、メッセージを送ってください。 | 意思完整，语气稍正式。 |
| S2 | 中→英 | 5.61 秒 | 雨停了我们再出门。 | Once the rain stopped, we could go out again. | 将尚未发生的计划译成过去时，`again` 还可能让人理解为“再次出门”。 |
| S3 | 日→中 | 2.72 秒 | お先に失礼します。 | 请允许我先行。 | 保留礼貌和先走的意思；在同事下班的场景里偏书面。 |
| S4 | 日→英 | 2.64 秒 | 無理しないでくださいね。 | Please don't overexert yourself. | 原意保留，用词略正式。 |
| S5 | 英→中 | 3.65 秒 | I’m running a little late. | 我有点迟到了。 | 提前告知晚到的语境里，译文容易被理解为已经迟到。 |
| S6 | 英→日 | 3.65 秒 | Thank you for taking the time to review the draft. | ドラフト版のレビューにご協力いただき、。 | 漏掉感谢语，句子没有说完。 |

### 长句

#### L1 · 中→日 · 23.39 秒

**原文：** 如果周五下午三点前还没有收到供应商的书面确认，我们就先按原计划发货，但不要通知客户新的到货日期，直到仓库核对完库存。

**实际译文：** もし金曜日の午後3時までにサプライヤーからの書面による確認が届かない場合は、当初の計画に基づき、発送を進めます。ただし、倉庫で在庫を確認するまで、顧客に新しい到着予定日を通知しないようにします。

**点评：** 保留了周五下午 3 点、书面确认、照原计划发货、核对库存前不通知客户四个要点。

#### L2 · 日→英 · 13.13 秒

**原文：** 当初は来月から新しい予約システムに切り替える予定でしたが、旧システムから移行したデータの一部に誤りが見つかったため、修正が終わるまでは現在の方法を続けることにしました。

**实际译文：** Initially, we planned to switch to the new reservation system starting next month. However, after discovering errors in some of the data migrated from the old system, we decided to continue using the current method until the data is fully corrected.

**点评：** 拆成两句，保留了原计划、数据错误和暂不切换之间的关系。

#### L3 · 英→中 · 10.09 秒

**原文：** Unless the payment is received by 5 p.m. on June 18, the reservation will be released automatically, but the deposit will not be refunded if the cancellation request was submitted after June 15.

**实际译文：** 除非在6月18日下午5点前收到付款，否则预订将自动取消。但如果取消申请是在6月15日之后提交的，则押金将不予退还。

**点评：** 日期、截止时间和两项后果均有保留；若用于正式条款，仍应核对“5 点前”是否包含 5 点整。

### 单段

#### P1 · 中→英 · 14.10 秒

**原文：** 市立图书馆下周一开始更换照明系统。施工期间，二楼阅览室暂停开放，但一楼的借还书柜台照常服务。已经预约座位的读者无需重新申请，工作人员会在周五前发邮件告知临时座位的位置。

**实际译文：** The city library will begin replacing its lighting system starting next week. During the construction, the reading room on the second floor will be closed, but the borrowing and returning desk on the first floor will remain open. Readers who have already reserved a seat do not need to reapply; staff will email them the location of the temporary seating before Friday.

**点评：** 楼层、预约和发信安排保留，但 `starting next week` 漏掉了“星期一”。

#### P2 · 日→中 · 12.32 秒

**原文：** 先日は新しい申込フォームの確認にご協力いただき、ありがとうございました。ご指摘のあった入力欄は修正しましたが、スマートフォンでの表示はまだ確認中です。差し支えなければ、修正版の公開は来週の月曜日までお待ちいただけますでしょうか。

**实际译文：** 非常感谢您上周协助确认新的申请表。我已经根据您的反馈修改了相关字段，但目前仍在确认在智能手机上的显示效果。如果可以，请您耐心等待下周一发布修改后的版本。

**点评：** `先日` 没有明确说“上周”；“能否推迟到下周一再发布”变成请对方等待发布，弱化了由谁采取行动。

#### P3 · 英→日 · 13.86 秒

**原文：** The 8:40 train from Westbridge has been canceled because of a signal failure. Passengers with a valid ticket can use the 9:15 service at no extra charge. If you decide not to travel, keep your ticket and apply for a refund within 14 days.

**实际译文：** ウェストブリッジ発8:40の列車は、信号システムの故障により運休となりました。有効なチケットをお持ちの方は、9:15の列車を無料でご利用いただけます。もし旅行を中止される場合は、チケットを保管し、14日以内に払い戻しを申請してください。

**点评：** 时间、持有效票和 14 天退款期均保留；“追加料金なし”比译文中的“無料”更准确地表达无需额外付费。

### 多段长文

#### D1 · 中→英 · 128.00 秒

**原文：** [836 字符、4 段的数据迁移说明](../benchmarks/long_zh.txt)。

**实际译文：**

> To minimize the risks associated with a one-time migration, we have divided the entire process into four stages: preparation, copying, verification, and switching. During the preparation stage, we first read the configuration and data list from the old system, recording the number of rows in each table, the number of bytes in each file, and the last successful backup time. Then, we create an empty structure in the new system, but initially do not accept real user writes. At this stage, all checks only read data, without deleting old files or modifying the production database. The person responsible for the migration must record the start time, completion time, and any exceptions for each step, and other colleagues can verify the results based on the same record.
>
> During the replication phase, data is transferred in fixed batches. After each batch is completed, the checksum is immediately calculated, and the result is compared with the source list. If the network connection is interrupted, the tool only retries the unconfirmed batches, without overwriting the data that has already been verified. For files that cannot be read, the program saves the file path and error type, and continues processing other items. Finally, it generates a report of the failed items. Images, attachments, and plain text are recorded separately to avoid overlooking differences in quantity based solely on the total byte count. During the transfer, the old system continues to handle user requests. If the estimated time exceeds two hours, the task is temporarily paused to identify the bottleneck, and then smaller batches are selected.
>
> The validation process should be performed at least twice independently: the first involves comparing the total count and checksum values, and the second involves extracting a new sample from the system to ensure that the content can be opened, searched, and edited correctly. We also use read-only accounts to check key records, paying particular attention to dates, time zones, full/half-width characters, line breaks, and Japanese names. While passing the automated check indicates that the data format is consistent, it does not guarantee that the business process is functioning correctly. Therefore, the business owner must personally complete a creation, update, and query operation. If inconsistencies are found, first save the summaries and reproduction steps from both ends, and then restore the affected data from a reliable backup. Before using the new results to overwrite the old end, the cause must be determined.
>
> The transition phase will be carried out during periods of low traffic. Prior to starting, relevant personnel will be notified, the old system's write operations will be stopped, and a final incremental backup will be performed. Then, the record count will be verified again. Only the responsible person and the reviewer must confirm that the list is accurate before the switch to the new system is completed. After the switch, the old system and backup will be retained for at least seven days, while monitoring error rates, response times, and user feedback. If a serious issue that cannot be resolved within fifteen minutes arises, the system will immediately be switched back to the old system, and the time and reason for the switch will be recorded. After the new system has been running stably for one week, the decision on when to archive the old data will be discussed. Archiving and deletion must be approved separately, and no one should prematurely clear the backup simply because the migration task "appears successful."

**点评：** 保留了 4 个阶段、两小时暂停、十五分钟回滚、至少七天保留、稳定一周后讨论归档与分别审批等要求。但 `extracting a new sample from the system` 把“新”错接到了样本而非系统；`a final incremental backup` 将“最后一次增量复制”误译为“增量备份”。不能直接将译文作为操作指令。

**为什么之前是 112 秒？** 那一次是通过 Python 将整篇直接交给模型单次推理；本报告的 128 秒来自 CLI 把输入分为 4 个段落处理。两者的计时边界和处理方式不同，不宜直接比较。早期的[整篇直调译文](../benchmarks/long_zh_to_en_gemma4.txt)另行保留。

### 复测命令

在仓库根目录安装依赖、缓存 4B 权重后，可用以下 POSIX shell 命令复测；分别记录启动时间和已加载状态下的翻译时间：

```sh
trn download --fast
trn stop
time trn start --fast
printf '%s' '到家了给我发个消息。' | time trn --fast --from zh -t ja --stats --no-kana
time trn --fast --from zh -t en --stats < benchmarks/long_zh.txt
trn stop
```

输出可能因采样、依赖版本或硬件不同而变化。复测时应记录实际译文和运行条件，而不是只比较秒数。

## 来源与许可证

- CLI 源码使用 [MIT](../LICENSE) 许可。
- TranslateGemma：[4B GGUF](https://huggingface.co/bullerwins/translategemma-4b-it-GGUF)、[12B GGUF](https://huggingface.co/bullerwins/translategemma-12b-it-GGUF)。权重受 [Google Gemma 使用条款](https://ai.google.dev/gemma/terms)和[禁止使用政策](https://ai.google.dev/gemma/prohibited_use_policy)约束，不等同于 CLI 的 MIT 许可。
- [M2M100 418M CT2 INT8](https://huggingface.co/JustFrederik/m2m_100_418m_ct2_int8)的模型卡声明为 MIT。所有下载的固定版本和 SHA-256 可见[模型清单](../src/trn_cli/models.py)。仓库不包含模型权重。
