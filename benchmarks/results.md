# Local translation evaluation

## Method

Same-machine, CPU-only comparisons of two TranslateGemma sizes plus one general-purpose model prompt. The review covers all six language directions, informal and polite wording, office correspondence, and a long procedural text containing dates, numbers, negation, and safety constraints. Results were read for meaning, omissions, fluency, and output-only compliance. This is a practical sample, not a standardized benchmark or a claim that the model is always correct.

Machine: Intel Core i5-1155G7, four logical cores, 16 GB RAM, Debian, CPU-only `llama.cpp` through `llama-cpp-python 0.3.38`.

## Model comparison

| Model | Quantization | File size | Short-input result | Decision |
|---|---|---:|---|---|
| TranslateGemma 12B | Q4_K_M | 7.30 GB | Better completeness and phrasing in the directly compared office and polite examples; about 19–32 seconds per short prompt | Quality profile; selected automatically at 24+ GB RAM |
| TranslateGemma 4B | Q4_K_M | 2.49 GB | Usually fluent and much quicker, but one English→Japanese sentence lost “Thank you” and produced broken punctuation | Optional `--fast` profile |
| Qwen3.5 4B | Q4_K_M | 2.89 GB | With a plain instruction prompt it emitted a long reasoning trace and did not reach the translation within 128 generated tokens; about 25 seconds | Not selected; this probe was not a tuned Qwen evaluation |

Both TranslateGemma files use the GGUF-provided structured language-code chat template. Each model is pinned to a specific revision and the download is SHA-256 checked. Temperature for the CLI is 0.3, top-p 0.95, top-k 64. The app selects 12B automatically at 24 GB physical memory and above, and 4B below that threshold; users can override the choice.

## Six-direction 4B CLI smoke test

The default 4B build was exercised before selecting the 12B quality default. Each command used the real CLI and its local resident service.

| Direction | Input | Output | Time |
|---|---|---|---:|
| zh → ja | 如果你到了车站，给我发个消息，我会在北口等你。 | もし駅に着いたら、メッセージを送ってください。北口であなたを待っています。 | 8.2 s |
| zh → en | 这个版本先保留旧数据，只有确认新索引完整后才切换。 | This version initially preserves the existing data and only switches to the new index once the new index is fully verified. | 5.2 s |
| ja → zh | お手数ですが、明日の会議を午後に変更していただけますか。 | 请您帮忙，能否将明天会议改为下午？ | 3.4 s |
| ja → en | 先日はご対応いただき、ありがとうございました。 | Thank you for your previous assistance. | 3.0 s |
| en → zh | Could you hold off on deleting the backup until we confirm the migration completed successfully? | 请在确认迁移过程成功完成之前，先不要删除备份文件。 | 3.9 s |
| en → ja | Thank you for taking the time to review the draft. I have incorporated your comments and attached the revised version. | ドラフト版のレビューにご協力いただき、。ご指摘いただいた内容を反映し、修正版を添付いたします。 | 6.0 s |

The last output is a clear omission and punctuation failure: it drops the explicit thanks. That is why the 4B model is not the default despite its speed and smaller download.

## 12B quality checks

| Direction | Input | Output | Inference time |
|---|---|---|---:|
| en → ja | Thank you for taking the time to review the draft. I have incorporated your comments and attached the revised version. | ご多忙の中、草案をご検討いただき、誠にありがとうございます。いただいたご意見を反映し、修正版を添付いたしました。 | 31.7 s |
| ja → zh | お手数ですが、明日の会議を午後に変更していただけますか。 | 非常抱歉给您添麻烦，请问您能否将明天的会议时间改为下午？ | 18.9 s |
| zh → ja | 如果你到了车站，给我发个消息，我会在北口等你。 | もし駅に着いたら、私にメッセージを送ってください。私は北口であなたを待っています。 | 23.5 s |

The 12B English→Japanese output keeps the explicit thanks and reads naturally. The Japanese→Chinese request preserves its polite request form. The Chinese→Japanese sentence is accurate, though “私に” and “私は” are more explicit than natural conversation usually requires.

### Long text

Input: [`long_zh.txt`](long_zh.txt), 836 Chinese characters in four paragraphs. Target: English. The CLI split it into four translation chunks and completed in **8 min 14 sec** on the test CPU. The full result is [`long_zh_to_en.txt`](long_zh_to_en.txt).

Review: the English preserves all four migration stages, paragraph breaks, “only retry unconfirmed batches,” the two-hour pause threshold, the fifteen-minute rollback threshold, the seven-day retention period, and the requirement to keep archiving and deletion approvals separate. No constraint or number was lost in this sample.

## Memory and speed

On the 16 GB test host, the 12B server process reached about **10.7 GiB RSS**. Loading it increased swap use by about 3.3 GB and left little free RAM. It works here, but this is a tight fit. A 32 GB laptop has substantially more headroom. The 4B profile is the practical choice when memory or response time matters more than best observed quality.

## Limits

The 12B profile is the best quality among the candidates actually tested here, not a universal model ranking. The Qwen probe used a plain generic prompt and was not tuned with its own template controls. Results cover a small set of examples, not every domain or writing style. For legal, medical, financial, or otherwise consequential text, have a person review the translation.
