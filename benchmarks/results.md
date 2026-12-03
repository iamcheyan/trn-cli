# Local translation evaluation

For the dedicated 4B CLI benchmark (13 examples with exact input, output, timing and error notes), see the [Chinese guide](../docs/legacy-python.zh-CN.md#4b-实测报告). Its four-chunk document run took 128 seconds; the earlier 112-second 4B result below was a single direct call to the model.

## Method and machine

CPU-only comparison on an Intel Core i5-1155G7, four logical cores, Debian, 16 GB RAM. Same short prompts across all six language directions, plus a 836-character Chinese procedural text with four paragraphs. Review checked meaning, omissions, fluency, dates/numbers, negation, and output-only behavior. These are practical samples, not a standardized benchmark.

## Model candidates

| Candidate | Weight size | Peak RSS observed | Short prompts | Long sample | Decision |
|---|---:|---:|---|---|---|
| TranslateGemma 4B Q4_K_M | 2.49 GB | 4.45 GiB | Usually fluent across all directions; one earlier English→Japanese sample dropped an explicit “Thank you” | 112 s; preserved all four stages, numbers, and rollback/retention constraints | **Balanced default** |
| TranslateGemma 12B Q4_K_M | 7.30 GB | 10.7 GiB | Best phrasing in the directly compared office and polite examples | 8 min 14 s; very accurate | Optional quality profile; too slow and memory-heavy as default |
| M2M100 418M CTranslate2 INT8 | 0.49 GB | 0.89 GiB for single-input run; 1.19 GiB in sentence-batched run | 0.36–1.11 s, but terminology and fluency errors | 10.58 s whole paragraph; sentence chunking took 8.48 s and removed repeated paragraphs, but still mistranslated terms | Optional low-memory draft mode; not suitable for unchecked long text |
| NLLB-200 distilled 600M INT8 | 0.63 GB | 1.37 GiB | 0.5–1.1 s | 34.95 s; repeated and omitted process details | Draft option in the development build (`nllb-600m`) |
| NLLB-200 distilled 1.3B INT8 | 1.38 GB | 2.40 GiB | 0.9–1.7 s; one English→Chinese output was incomplete | 46.84 s; repeated and omitted details | Draft option in the development build (`nllb-1.3b`) |
| Qwen3.5 4B Q4_K_M | 2.89 GB | Not retained | Plain generic prompt produced a long reasoning trace and no translation within 128 output tokens; about 25 s | Not tested | Rejected from this comparison; not tuned with its own template controls |
| OPUS-MT TC-BIG zh→ja CT2 float16 | 0.42 GB | 0.56 GiB | Output was mostly unknown tokens with the attempted SentencePiece/CT2 path | Not tested | Rejected; conversion/tokenizer path was not reliable enough |

The historical CTranslate2 runs used `ctranslate2 4.9.1`, SentencePiece, CPU INT8 and four intra-op threads. The current development build after v0.3.5 supports both NLLB models for offline one-shot drafts and keeps `gemma-4b` as the default. The table records historical weight sizes. For current download sizes and Python setup, see the [user guide](../docs/guide.en.md#4-models-and-hardware). NLLB weights are licensed under CC-BY-NC-4.0. M2M100 is MIT-licensed. TranslateGemma uses Google's Gemma Terms.

## Six-direction M2M100 sample

M2M100 is the most memory-efficient candidate measured. Its short outputs were fast, but fluency and term accuracy varied:

| Direction | Input | M2M100 output |
|---|---|---|
| zh → ja | 如果你到了车站，给我发个消息，我会在北口等你。 | あなたが駅に到着したら、私にメッセージを送って、私は北端であなたを待つでしょう。 |
| zh → en | 这个版本先保留旧数据，只有确认新索引完整后才切换。 | This version keeps the old data first and changes only after the new index is confirmed. |
| ja → zh | お手数ですが、明日の会議を午後に変更していただけますか。 | 请问,明天下午会谈可以改变吗? |
| ja → en | 先日はご対応いただき、ありがとうございました。 | Thank you for responding last day. |
| en → zh | Could you hold off on deleting the backup until we confirm the migration completed successfully? | 您能否停止删除备份,直到我们确认移民成功完成? |
| en → ja | Thank you for taking the time to review the draft. I have incorporated your comments and attached the revised version. | プロジェクトを検討する時間を費やしてくださったことに感謝します. コメントを挿入し、改訂されたバージョンを追加しました。 |

This made the historical Python CLI’s `--small` the lowest-memory option in this comparison, but not a reliable translation mode: that CLI also translated `お先に失礼します` as `首先,我对不起。`, changing the meaning. Sentence splitting reduced repetition on long text, yet it did not fix terms such as “checksum” or “time zone.”

## TranslateGemma quality comparison

The 4B model is the best balance measured here. Its long output has a few slightly awkward phrases, but retains the source's process and safeguards. The 12B version is more polished when given a two-sentence office context, with a large memory and latency cost; on an isolated sentence it also dropped the thanks and ended with a broken phrase (`Thank you for taking the time to review the draft.` → `草案をご覧いただき、。`). Neither size is perfect on every short expression.

The earlier 4B English→Japanese result visibly omitted “Thank you.” The [dedicated 4B CLI benchmark](../docs/legacy-python.zh-CN.md#4b-实测报告) covers all six language directions in its short cases and reproduces that omission in an isolated short sentence.

- [4B long Chinese→English output](long_zh_to_en_gemma4.txt)
- [12B long Chinese→English output](long_zh_to_en.txt)
- [M2M100 whole-paragraph output](long_zh_to_en_m2m.txt)
- [M2M100 sentence-batched output](long_zh_to_en_m2m_sentence.txt)
- [NLLB 600M whole-paragraph output](long_zh_to_en_nllb.txt)
- [NLLB 1.3B whole-paragraph output](long_zh_to_en_nllb13.txt)

The input is [`long_zh.txt`](long_zh.txt). It includes four migration stages, data-integrity checks, two-hour and fifteen-minute thresholds, a seven-day retention window, and separate archiving/deletion approvals.

## Limits and default choice

The 4B model kept each of those constraints in this single long sample and completed in 112 seconds at about 4.45 GiB RSS. It is the default because it gives a useful local quality level on this four-core computer while using much less memory and time than 12B. The 12B option remains available explicitly for users who prefer its extra phrasing quality and have enough memory.

M2M100 gave the lowest measured resident memory, but its long-text output was not reliable. The tested NLLB variants also repeated or omitted details in the long sample. Do not use it for legal, medical, financial, operational, or otherwise consequential text without reviewing the result. No model in this test can replace human review.
