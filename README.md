# trn-cli — 离线中英日翻译

`trn` 是一个面向终端的本地翻译工具，支持中文、日语和英语互译。当前主线使用 Go 构建的单文件程序：下载后即可运行；首次运行会提示通过 `trn model` 下载并校验模型。准备完成后，翻译在本机运行，不需要 API Key，也不需要联网。

**已发布版本 `v0.3.10`** 提供 Linux、macOS、Windows 的 amd64 和 arm64 安装包。同一发布页提供 Chrome、Edge 和 Firefox 的 Linux x86-64 扩展开发包；扩展通过 `trn start` 的本地 HTTP 服务（默认 `http://127.0.0.1:47831`）翻译，无需原生桥。

[下载已发布的 v0.3.10](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.10) · [翻译质量实测](docs/translation-report-0.3.2.md) · [项目网站](https://trn.iamcheyan.com/)

使用指南：[简体中文](docs/guide.zh-CN.md) · [English](docs/guide.en.md) · [日本語](docs/guide.ja.md)

## 快速开始

1. 从 [v0.3.10 发布页](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.10) 下载与你的系统、处理器架构对应的压缩包，解压后将 `trn`（Windows 上为 `trn.exe`）所在的目录加入 `PATH`。
2. 联网运行 `trn model`，用 ↑/↓ 选中模型，按回车，再选“下载并设为当前模型”。TranslateGemma 4B 约 2.49 GB，另需约 13–25 MB 的 CPU 推理运行时。
3. 后续可以断网使用：

```sh
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"
trn -t en --file article.txt
cat article.txt | trn -t ja
```

默认模型是 4B，适合一般 CPU 和 16–32 GB 内存。12B 模型约 7.30 GB，翻译速度更慢、内存需求更高。当前模型选择和管理命令见[使用说明](docs/guide.zh-CN.md)。

## 更新程序

```sh
trn update --check  # 只检查有没有新版
trn update          # 在终端用方向键选择是否安装新版
```

`trn update` 从 `0.3.3-go` 开始提供。更早的版本需先手动下载并解压一次。更新需要联网和安装目录的写权限；不会自动提权，也不会改动模型缓存。详见[更新说明](docs/guide.zh-CN.md#更新程序)。

## CLI 设置

运行 `trn settings`，用 ↑/↓ 移动、回车确认，可切换假名注音、默认目标语言和界面语言。界面语言默认按系统语言选择，支持中文、日语和英语。假名开启时，中译日在译文上注音，日译中显示带注音的日语原文和中文译文。详见[设置说明](docs/guide.zh-CN.md#保存-cli-设置)。

## 模型管理

直接运行 `trn model`。列表显示下载、当前选用、服务运行和 NLLB 依赖状态。用 ↑/↓ 移动、回车确认，选中模型后可下载、选用、修复缓存或删除。删除需要再次确认。模型文件会在选择或使用前校验。

```sh
trn model
trn start                    # 启动当前 Gemma 的 HTTP 服务
trn stop
trn status
trn version
```

模型 ID：`gemma-4b`（默认）、`gemma-12b`、`nllb-600m`、`nllb-1.3b`。选择写入 `$XDG_CONFIG_HOME/trn/config.json`，未设置时使用 `os.UserConfigDir`；模型缓存位置保持不变。高级 `TRN_MODEL_PATH` 只接受经过校验的模型文件或目录，设置覆盖时模型管理器不会删除该路径。

NLLB 模型文件总大小约为 0.63 GB 和 1.39 GB，采用 CC-BY-NC-4.0，适合非商业草译。翻译时使用 CTranslate2 INT8 在本机单次运行。选择 NLLB 后，程序会在用户缓存中自动创建隔离的 Python 虚拟环境并安装固定版本的 CTranslate2 和 SentencePiece；首次准备需要联网；trn 会自动下载独立 Python 运行时和依赖。之后离线翻译无需安装系统 Python 或设置 `TRN_PYTHON`。高级用户仍可用 `TRN_PYTHON` 指定自行管理的解释器。详见[安装 NLLB 依赖](docs/guide.zh-CN.md#安装-nllb-依赖)。

## 重要说明

- 翻译文本和模型推理都在本机；下载模型时需要访问 GitHub 和 Hugging Face。模型下载完成后，翻译无需网络。不会向项目服务器上传文本。
- 首次下载需要约 2.5 GB 磁盘空间；选择 12B 需要约 7.3 GB。运行时内存比模型文件更大。中文、日文、英文的自动检测是启发式判断，混合文本建议用 `--from zh|ja|en` 明确指定源语言。指定后会直接按 `--from` 和 `-t` 翻译，即使两者相同。纯汉字文本译成中文时，若自动检测无法区分中日文，请指定 `--from`。
- 本项目的 Go 翻译质量和局限已用实际模型记录在[中英日六方向实测报告](docs/translation-report-0.3.2.md)。质量评估不是保证；正式邮件、合同和操作指令请自行核对。
- 本工具源码采用 MIT 许可证；模型权重受各自模型许可约束，详见[使用说明](docs/guide.zh-CN.md#模型与许可证)。

## 版本与发布

`main` 是唯一维护分支。发布从 `VERSION` 读取版本号，写入各平台二进制、Release 标签和安装包文件名。历史版本仍可在 [GitHub Releases](https://github.com/iamcheyan/trn-cli/releases) 查阅；旧版 Python 的用法见[历史手册](docs/legacy-python.zh-CN.md)。

## 自动模式

在开发版中，`trn -t auto "请确认，ready? また明日！"` 会按片段识别中、日、英，并按原顺序输出各语言版本。单语输入译成另外两种语言。只有汉字且来源不明确时，英文结果同时标出中文和日语两种解释。可在 `trn settings` 的默认目标语言中选择「自动」，也可用 `--from ja` 指明整段原文的语言。 [查看实测译文](docs/auto-examples.md)
