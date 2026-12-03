# Go CLI 翻译实测（0.3.2-go）

## 结论

0.3.1-go 的 Go 请求把 TranslateGemma 的语言元数据塞进 OpenAI `content` 数组。当前 llama.cpp OpenAI 兼容解析会丢弃这些额外字段，模型因此可能按默认语言（本次复现为英文）回答。0.3.2-go 改为用 `chat_template_kwargs` 传递 `source_lang_code` 和 `target_lang_code`；同一条日译中样例从英文变为中文。该格式对应 [TranslateGemma 官方模型卡](https://huggingface.co/google/translategemma-4b-it)的语言码要求和 [llama.cpp Server API](https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md)的模板参数接口。

修复后执行了 13 个 CLI 样本，覆盖中英日六个方向、短句、长句、单段和四段长文；本次样本均按指定目标语言返回。**这表示目标语言路由恢复正常，不代表译文没有语义错误。**重要内容仍需核对时态、日期、条件和金额。

## 环境与计时

- 二进制：`trn 0.3.2-go`，来自 GitHub `v0.3.2-go` Linux amd64 发布包。
- 模型为 TranslateGemma 4B Q4_K_M。
- 模型与 llama.cpp 运行时已缓存；首次服务启动 **5.8 秒**。下表时间是服务已驻留后的 CLI 命令耗时，不包含下载和服务启动；每个样本仅测一次。
- 长文使用仓库现有 [`benchmarks/long_zh.txt`](../benchmarks/long_zh.txt)，836 字符、4 段。输入显式指定源语言，日语输出使用 `--no-kana`，仅评估翻译本身。
- 测试在一台 Debian 13 虚拟机上运行。CPU 型号为 Intel Core i5-1155G7，虚拟机分配了 4 个 vCPU 和 16 GiB 内存。全部样本均使用 CPU 推理。

| 类型 | 样本数 | 耗时 |
|---|---:|---:|
| 短句，六方向 | 6 | 3.00–5.27 秒；中位数 3.63 秒 |
| 长句 | 3 | 11.57–13.77 秒；中位数 12.08 秒 |
| 单段 | 3 | 13.39–17.67 秒；中位数 16.64 秒 |
| 四段长文 | 1 | 223.53 秒（3 分 43.53 秒） |

## 逐条样本

### S1 · 短句 · 中→日 · 4.00 秒

**原文：**

到家了给我发个消息。

**译文：**

家に到着したら、メッセージを送ってください。

**复核：** 原意准确，语气略正式。

### S2 · 短句 · 中→英 · 5.27 秒

**原文：**

雨停了我们再出门。

**译文：**

Once the rain stopped, we could go out again.

**复核：** 时态偏差：把“雨停后再出门”译成过去时，并加了“again”。

### S3 · 短句 · 日→中 · 3.00 秒

**原文：**

お先に失礼します。

**译文：**

请允许我先行。

**复核：** 保留先离开的礼貌表达，中文稍书面。

### S4 · 短句 · 日→英 · 3.22 秒

**原文：**

無理しないでくださいね。

**译文：**

Please don't overdo it.

**复核：** 意思保留，表达自然。

### S5 · 短句 · 英→中 · 3.25 秒

**原文：**

I’m running a little late.

**译文：**

我有点迟到了。

**复核：** “我有点迟到了”容易被理解为已经迟到；如果是预告，应译为“我会晚一点到”。

### S6 · 短句 · 英→日 · 4.03 秒

**原文：**

Thank you for taking the time to review the draft.

**译文：**

ドラフト版のレビューにご協力いただき、ありがとうございました。

**复核：** 感谢语完整，较旧版不再漏掉句尾。

### L1 · 长句 · 中→日 · 13.77 秒

**原文：**

如果周五下午三点前还没有收到供应商的书面确认，我们就先按原计划发货，但不要通知客户新的到货日期，直到仓库核对完库存。

**译文：**

もし金曜日の午後3時までにサプライヤーからの書面による確認が届かない場合は、当初の計画に基づき、発送を進めます。ただし、倉庫での在庫確認が完了するまでは、新しい到着予定日を顧客に通知しないようにします。

**复核：** 周五 15:00、书面确认、按原计划发货、库存确认前不通知客户等条件均保留。

### L2 · 长句 · 日→英 · 11.57 秒

**原文：**

当初は来月から新しい予約システムに切り替える予定でしたが、旧システムから移行したデータの一部に誤りが見つかったため、修正が終わるまでは現在の方法を続けることにしました。

**译文：**

Initially, we planned to switch to the new reservation system starting next month. However, after discovering errors in some of the data migrated from the old system, we decided to continue using the current method until the data is fully corrected.

**复核：** 保留原计划、迁移数据错误和暂缓切换的因果关系。

### L3 · 长句 · 英→中 · 12.08 秒

**原文：**

Unless the payment is received by 5 p.m. on June 18, the reservation will be released automatically, but the deposit will not be refunded if the cancellation request was submitted after June 15.

**译文：**

如果未在 6 月 18 日下午 5 点前收到付款，预订将自动取消。但如果取消申请是在 6 月 15 日之后提交的，则押金不会退还。

**复核：** 日期、付款截止和押金不退条件均保留；正式条款仍应核对边界时刻。

### P1 · 单段 · 中→英 · 17.67 秒

**原文：**

市立图书馆下周一开始更换照明系统。施工期间，二楼阅览室暂停开放，但一楼的借还书柜台照常服务。已经预约座位的读者无需重新申请，工作人员会在周五前发邮件告知临时座位的位置。

**译文：**

The city's public library will begin replacing its lighting system starting next week. During the construction, the second-floor reading room will be closed, but the first-floor circulation desk will remain open. Patrons who have already reserved a seat do not need to reapply; staff will email them the location of the temporary seating before Friday.

**复核：** 信息大体完整，但漏掉“下周一”的星期一，只译为“下周”。

### P2 · 单段 · 日→中 · 13.39 秒

**原文：**

先日は新しい申込フォームの確認にご協力いただき、ありがとうございました。ご指摘のあった入力欄は修正しましたが、スマートフォンでの表示はまだ確認中です。差し支えなければ、修正版の公開は来週の月曜日までお待ちいただけますでしょうか。

**译文：**

非常感谢您上一次协助确认新的申请表。我已经根据您的反馈修改了相关字段，但目前仍在确认在智能手机上的显示效果。如果可以，请您耐心等待下周一发布修改后的版本。

**复核：** 中文流畅，核心请求保留；“上一次”稍生硬，建议改“前些日子”。

### P3 · 单段 · 英→日 · 16.64 秒

**原文：**

The 8:40 train from Westbridge has been canceled because of a signal failure. Passengers with a valid ticket can use the 9:15 service at no extra charge. If you decide not to travel, keep your ticket and apply for a refund within 14 days.

**译文：**

ウェストブリッジ発の8:40便が、信号システムの故障により運休となりました。有効なチケットをお持ちの方は、9:15便を無料でご利用いただけます。もし旅行を中止される場合は、チケットを保管し、14日以内に払い戻しを申請してください。

**复核：** 时间、取消原因和退款期限保留；“免费”比“无需额外付费”含义更宽。

### D1 · 四段长文 · 中→英 · 223.53 秒

**原文：**

benchmarks/long_zh.txt (4 paragraphs)

**译文：**

To minimize the risks associated with a one-time migration, we have broken down the entire process into four distinct stages: preparation, copying, verification, and switching. During the preparation stage, we first read the configuration and data inventory of the old system, noting the number of rows in each table, the byte size of each file, and the last successful backup time. Then, we create an empty structure in the new system, but initially, we do not accept real user writes. At this stage, all checks only read data; we do not delete old files or modify the production database. The person responsible for the migration must record the start time, completion time, and any exceptions for each step, and other colleagues can verify the results based on the same record.

During the replication phase, data is transferred in fixed batches. After each batch is completed, the checksum is immediately calculated, and the result is compared with the source list. If the network connection is interrupted, the tool only retries the unverified batches, without overwriting the data that has already been validated. For files that cannot be read, the program saves the file path and the error type, and continues processing other items. Finally, it compiles a report of the failed items. Images, attachments, and plain text are recorded separately to avoid overlooking differences in quantity based solely on the total byte count. During the transfer, the old system continues to process user requests. If the estimated time exceeds two hours, the task is temporarily paused to identify the bottleneck, and then smaller batches are selected.

The validation process should be performed at least twice independently: the first check compares the total count and validation values, and the second involves extracting a new sample from the system to ensure that the content can be opened, searched, and edited correctly. We also use read-only accounts to check key records, paying particular attention to dates, time zones, full/half-width characters, line breaks, and Japanese names. While passing the automated check indicates that the data format is consistent, it does not guarantee that the business process is functioning correctly. Therefore, the business owner must personally perform a creation, update, and query operation. If inconsistencies are found, first save summaries from both ends and the steps to reproduce the issue, and then restore the affected data from a reliable backup. Before using new results to overwrite the old end, the cause must be identified.

The transition phase is scheduled for periods of low traffic. Prior to starting, relevant personnel should be notified, the old system's writing should be stopped, a final incremental copy should be completed, and the record count should be verified. Only the responsible person and the reviewer must confirm that the list is accurate before switching to the new system. After the switch, the old system and backup should be retained for at least seven days, while also monitoring error rates, response times, and user feedback. If a critical issue that cannot be resolved within fifteen minutes arises, the system should immediately be switched back to the old system, and the time and reason for the switch should be recorded. After the new system has been running stably for one week, the decision on when to archive the old data should be discussed. Archiving and deletion must be approved separately, and no one should prematurely clear backups simply because the migration task "appears successful."

**复核：** 四个阶段、2 小时暂停、15 分钟回滚、保留 7 天和稳定 1 周等关键约束基本保留。少数技术词可再润色。

## 回归检查

Go 单元回归覆盖六种源/目标组合，确认 JSON 中确实包含 `chat_template_kwargs.source_lang_code` 和 `chat_template_kwargs.target_lang_code`；GitHub Actions 的 `go test ./...` 及六个平台构建均通过。发布二进制的实际 13 例推理也都返回 0 退出码。

## 使用提示

要明确要求中文，使用 `-t zh`；例如：

```sh
trn --from ja -t zh "お先に失礼します。"
```

默认会自动识别来源语言；混合文字、只有汉字的日文等有歧义内容，建议显式传 `--from zh|ja|en`。当前测试也发现模型自身仍会出现时态、具体星期和语气偏差，不能只凭语言正确就视为语义完全准确。
