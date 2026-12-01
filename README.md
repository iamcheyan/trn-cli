# trn-cli — 离线中英日翻译

`trn` 是一个面向终端的本地翻译工具，支持中文、日语和英语互译。当前主线使用 Go 构建的单文件程序：下载后即可运行；首次翻译时自动获取推理运行时和模型，并校验文件大小与 SHA-256。准备完成后，翻译在本机运行，不需要 API Key，也不需要联网。

**当前版本：`0.3.3-go`**（见 [`VERSION`](VERSION)，程序运行 `trn version` 也会显示）。发布包适用于 Linux、macOS、Windows 的 amd64 和 arm64。

[下载最新版](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.3-go) · [翻译质量实测](docs/go-translation-report-0.3.2.md) · [项目网站](https://trn.iamcheyan.com/)

使用指南：[简体中文](docs/guide-go.zh-CN.md) · [English](docs/guide-go.en.md) · [日本語](docs/guide-go.ja.md)

## 快速开始

1. 从 [v0.3.3-go 发布页](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.3-go) 下载与你的系统、处理器架构对应的压缩包，解压并运行 `trn`。Linux/macOS 可将二进制放入 PATH；Windows 将 `trn.exe` 放入 PATH。
2. 第一次执行翻译时保持联网。程序会自动下载约 13–25 MB 的 CPU 推理运行时和默认的 TranslateGemma 4B Q4_K_M 模型（约 2.49 GB），然后校验并启动。模型只下载一次。
3. 后续可以断网使用：

```sh
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"
trn --quality -t en --file article.txt
cat article.txt | trn -t ja
```

默认模型是 4B，适合一般 CPU 和 16–32 GB 内存。`--quality` 使用约 7.30 GB 的 12B 模型，翻译速度更慢、内存需求更高。详细安装、命令、缓存、离线准备和排错步骤见[使用说明](docs/guide-go.zh-CN.md)。

## 更新程序

```sh
trn update --check  # 只检查有没有新版
trn update          # 从 GitHub 下载、校验并替换当前程序
```

`trn update` 从 `0.3.3-go` 开始提供。更早的版本需先手动下载并解压一次。更新需要联网和安装目录的写权限；不会自动提权，也不会改动模型缓存。详见[更新说明](docs/guide-go.zh-CN.md#更新程序)。

## 重要说明

- 翻译文本和模型推理都在本机；下载模型时需要访问 GitHub 和 Hugging Face。模型下载完成后，翻译无需网络。不会向项目服务器上传文本。
- 首次下载需要约 2.5 GB 磁盘空间；选择 12B 需要约 7.3 GB。运行时内存比模型文件更大。中文、日文、英文的自动检测是启发式判断，混合文本建议用 `--from zh|ja|en` 明确指定源语言。
- 本项目的 Go 翻译质量和局限已用实际模型记录在[中英日六方向实测报告](docs/go-translation-report-0.3.2.md)。质量评估不是保证；正式邮件、合同和操作指令请自行核对。
- 本工具源码采用 MIT 许可证；模型权重受各自模型许可约束，详见[使用说明](docs/guide-go.zh-CN.md#模型与许可证)。

## 版本与分支

Go 版现在是 `main` 主线。`VERSION` 是版本号的唯一来源；每次发布前更新它，构建会将版本号写入各平台二进制。原 Python 主线保存在 [`python-main-backup-2026-11-30`](https://github.com/iamcheyan/trn-cli/tree/python-main-backup-2026-11-30) 分支，便于查阅和回滚。
