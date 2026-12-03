package main

import (
	"flag"
	"fmt"
)

func printCLIHelp(fs *flag.FlagSet, lang string) {
	text := func(zh, ja, en string) string { return localText(lang, zh, ja, en) }
	out := fs.Output()
	fmt.Fprintln(out, text("trn — 在本机翻译中文、日语和英语", "trn — 中国語・日本語・英語をローカルで翻訳", "trn — Translate Chinese, Japanese and English locally"))
	fmt.Fprintln(out, "\n"+text("用法：", "使い方：", "Usage:"))
	fmt.Fprintf(out, "  trn -t zh|ja|en %s\n", text("[选项] [文本]", "[オプション] [原文]", "[options] [text]"))
	fmt.Fprintln(out, "  trn -t ja --file article.txt\n  cat article.txt | trn -t en")
	fmt.Fprintln(out, "\n"+text("命令：", "コマンド：", "Commands:"))
	for _, row := range [][4]string{
		{"model", "用方向键管理、下载、切换和删除模型", "矢印キーでモデルを取得・選択・削除", "Download, select or delete models with arrow keys"},
		{"settings", "用方向键修改假名、默认目标语言和界面语言", "矢印キーで読み仮名・既定の翻訳先・表示言語を変更", "Change readings, default target and interface language with arrow keys"},
		{"start", "用当前模型启动本地翻译服务", "選択中のモデルでローカル翻訳サービスを起動", "Start the local service with the selected model"},
		{"status", "查看服务状态和地址", "サービスの状態と URL を表示", "Show service status and URL"},
		{"stop", "停止本地翻译服务", "ローカル翻訳サービスを停止", "Stop the local translation service"},
		{"version", "显示程序、路径、模型和后端信息", "バージョン・実行ファイル・モデル・バックエンドを表示", "Show version, executable path, model and backend"},
		{"update [--check]", "从 GitHub 更新程序", "GitHub から更新", "Update from GitHub"},
	} {
		fmt.Fprintf(out, "  trn %-17s %s\n", row[0], text(row[1], row[2], row[3]))
	}
	fmt.Fprintln(out, "\n"+text("选项：", "オプション：", "Options:"))
	fmt.Fprintf(out, "  -t <zh|ja|en>       %s\n  --from <zh|ja|en>   %s\n  --file <path>      %s\n  --no-kana          %s\n", fs.Lookup("t").Usage, fs.Lookup("from").Usage, fs.Lookup("file").Usage, fs.Lookup("no-kana").Usage)
	fmt.Fprintln(out, "\n"+text("示例：", "例：", "Examples:"))
	fmt.Fprintln(out, "  trn -t ja \"今天工作完成了\"\n  trn --from ja -t zh \"お先に失礼します。\"")
}
