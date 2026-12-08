# 自动模式实测

hx90，NLLB-600M。每条均通过 CLI 执行，使用 `trn -t auto --no-kana` 关闭注音。以下保留原始输出。

### 手紙

```text
[zh] 这是一封信.
[ja] 手紙
[en] [zh: Letters | ja: Letters.]
```

### 请稍等，I will call you.

```text
[zh] 请稍等，我会打电话给你.
[ja] ちょっと待って下さい，電話するよ
[en] Please wait a minute.，I will call you.
```

### 準備できました，please check.

```text
[zh] 我们准备好了.，请检查.
[ja] 準備できました，確認してください.
[en] We're ready to go.，please check.
```

### 你到了吗？駅で待っています。

```text
[zh] 你到了吗？我在车站等着你.。
[ja] やってきましたか?？駅で待っています。
[en] Are you there?？I'm waiting at the station.。
```

### 请确认，ready? また明日！

```text
[zh] 请确认，准备好? 明天再一次.！
[ja] 確認してください，準備? また明日！
[en] Please confirm，ready? I'll see you tomorrow.！
```

### 会议室 B，see you at ten.

```text
[zh] 会议室 其他，在十点见你.
[ja] 会議室 B，10時に会える
[en] [zh: Meeting room | ja: The conference room.] B，see you at ten.
```

### 你好ありがとう

```text
[zh] 谢谢你.
[ja] ありがとうございました
[en] [zh: Thank you very much. | ja: Thank you very much.]
```

### 123 🎉

```text
123 🎉
```

### Please bring the notes.

```text
[zh] 请带来这些笔记.
[ja] メモを持って来てください.
```

### 请把门关上。

```text
[ja] ドアを閉めろ
[en] Please close the door.
```

### 駅で待っています。

```text
[zh] 我在车站等着你.
[en] I'm waiting at the station.
```

## 如何阅读结果

方括号标明目标语言。英文结果内的 zh 和 ja 标明按哪种源语言翻译。模型有时会为两种来源给出相同释义。上例中，NLLB 将单独的房间编号 B 误译成「其他」，无分隔的「你好ありがとう」也丢失了问候语。分段翻译可能重复标点。
