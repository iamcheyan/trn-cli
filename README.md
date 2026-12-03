# trn-cli — 离线中英日翻译

`trn` 是一个面向终端的本地翻译工具，支持中文、日语和英语互译。当前主线使用 Go 构建的单文件程序：下载后即可运行；TranslateGemma 首次翻译时自动获取推理运行时和模型，并校验文件大小与 SHA-256。准备完成后，翻译在本机运行，不需要 API Key，也不需要联网。

**已发布版本 `v0.3.9`** 提供 Linux、macOS、Windows 的 amd64 和 arm64 安装包。同一发布页提供 Chrome、Edge 和 Firefox 的 Linux x86-64 扩展开发包；扩展通过 `trn start` 的本地 HTTP 服务（默认 `http://127.0.0.1:47831`）翻译，无需原生桥。

[下载已发布的 v0.3.9](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.9) · [翻译质量实测](docs/translation-report-0.3.2.md) · [项目网站](https://trn.iamcheyan.com/)

使用指南：[简体中文](docs/guide.zh-CN.md) · [English](docs/guide.en.md) · [日本語](docs/guide.ja.md)

## 快速开始

1. 从 [v0.3.9 发布页](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.9) 下载与你的系统、处理器架构对应的压缩包，解压后将 `trn`（Windows 上为 `trn.exe`）所在的目录加入 `PATH`。
2. 第一次执行翻译时保持联网。程序会自动下载约 13–25 MB 的 CPU 推理运行时和默认的 TranslateGemma 4B Q4_K_M 模型（约 2.49 GB），然后校验并启动。模型只下载一次。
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
trn update          # 从 GitHub 下载、校验并替换当前程序
```

`trn update` 从 `0.3.3-go` 开始提供。更早的版本需先手动下载并解压一次。更新需要联网和安装目录的写权限；不会自动提权，也不会改动模型缓存。详见[更新说明](docs/guide.zh-CN.md#更新程序)。

## CLI 设置

使用 `trn settings` 查看设置。用 `trn settings set kana on|off` 切换假名注音，或用 `trn settings set target zh|ja|en|none` 设置默认目标语言。假名开启时，中译日在译文上注音，日译中显示带注音的日语原文和中文译文。详见[设置说明](docs/guide.zh-CN.md#保存-cli-设置)。

## 模型管理命令

直接运行 `trn` 显示帮助。子命令统一不带前导短横线：`trn model`、`trn download`、`trn start`、`trn update`、`trn settings`；旧写法 `trn -model`、`trn -v` 仍兼容。

```sh
trn model                   # 在终端按提示输入模型编号
trn model gemma-12b         # 准备成功后保存选择
trn models
trn version                  # 本地元数据，不联网
trn download
trn download nllb-600m
trn remove                   # 移除当前选定模型
trn remove gemma-12b
trn start                    # 启动当前 Gemma 模型的服务
trn start gemma-4b    # 或指定 Gemma 模型
trn stop
trn status
```

`trn stop` 和 `trn status` 只管理 Gemma 服务。模型 ID：`gemma-4b`（默认）、`gemma-12b`、`nllb-600m`、`nllb-1.3b`。配置写入 `$XDG_CONFIG_HOME/trn/config.json`，未设置时使用 `os.UserConfigDir`（macOS Application Support、Windows AppData）；旧 `TRN_MODEL=fast|quality` 仅在没有已保存配置时作为回退。模型缓存路径保持不变。高级 `TRN_MODEL_PATH` 仅接受已存在且验证过的文件或目录；设置覆盖时禁止 `remove`。

NLLB 模型文件总大小约为 0.63 GB 和 1.39 GB，采用 CC-BY-NC-4.0，适合非商业草译。翻译时使用 CTranslate2 INT8 在本机单次运行。先在 Python 虚拟环境中运行 `python -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1`，再将 `TRN_PYTHON` 设为该环境的 `bin/python` 或 `Scripts/python.exe` 的绝对路径。完整命令见[安装 NLLB 依赖](docs/guide.zh-CN.md#安装-nllb-依赖)。

## 重要说明

- 翻译文本和模型推理都在本机；下载模型时需要访问 GitHub 和 Hugging Face。模型下载完成后，翻译无需网络。不会向项目服务器上传文本。
- 首次下载需要约 2.5 GB 磁盘空间；选择 12B 需要约 7.3 GB。运行时内存比模型文件更大。中文、日文、英文的自动检测是启发式判断，混合文本建议用 `--from zh|ja|en` 明确指定源语言。指定后会直接按 `--from` 和 `-t` 翻译，即使两者相同。纯汉字文本译成中文时，若自动检测无法区分中日文，请指定 `--from`。
- 本项目的 Go 翻译质量和局限已用实际模型记录在[中英日六方向实测报告](docs/translation-report-0.3.2.md)。质量评估不是保证；正式邮件、合同和操作指令请自行核对。
- 本工具源码采用 MIT 许可证；模型权重受各自模型许可约束，详见[使用说明](docs/guide.zh-CN.md#模型与许可证)。

## 版本与发布

`main` 是唯一维护分支。发布从 `VERSION` 读取版本号，写入各平台二进制、Release 标签和安装包文件名。历史版本仍可在 [GitHub Releases](https://github.com/iamcheyan/trn-cli/releases) 查阅；旧版 Python 的用法见[历史手册](docs/legacy-python.zh-CN.md)。
