# trn-cli 使用说明

**简体中文** · [English](guide.en.md) · [日本語](guide.ja.md)

`trn` 是一个在本机运行的中文、日语、英语翻译 CLI。发行版是单个可执行文件，不要求安装 Go、Python、llama.cpp、编译器或 API Key。第一次翻译时，它会自动下载并验证所需文件；之后可以离线翻译。

- 当前版本：[`0.3.5`](../VERSION)
- [下载页](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.5)
- [中英日实测报告](translation-report-0.3.2.md)
- [项目网站](https://trn.iamcheyan.com/)

## 1. 安装

打开发布页，按操作系统和 CPU 架构下载资产：

| 系统 | 架构 | 下载文件 |
|---|---|---|
| Linux | x86-64 | `trn-0.3.5-linux-amd64.tar.gz` |
| Linux | ARM 64 位 | `trn-0.3.5-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.5-darwin-amd64.tar.gz` |
| macOS | Apple 芯片 | `trn-0.3.5-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.5-windows-amd64.zip` |
| Windows | ARM 64 位 | `trn-0.3.5-windows-arm64.zip` |

下载对应压缩包，解压后运行其中的 `trn`（Windows 为 `trn.exe`）。建议把可执行文件放到 `PATH` 中的目录，方便从任意目录调用。每个压缩包都有对应的 `.SHA256SUMS` 校验文件。可用 Linux 的 `sha256sum`、macOS 的 `shasum -a 256` 或 PowerShell 的 `Get-FileHash -Algorithm SHA256` 计算压缩包的 SHA-256，再与校验文件比对。

Linux 当前构建要求 glibc 2.34 或更新版本（例如 Debian 12、Ubuntu 22.04）。

### 更新程序

```sh
trn update --check  # 只检查，不下载安装包
trn update          # 下载并更新当前的 trn 或 trn.exe
```

`trn update` 会从 GitHub Releases 查找更高版本，包括预发行，但跳过草稿和未编号的构建。`0.3.5` 起使用 `vX.Y.Z` 标签；`0.3.3-go` 和 `0.3.4-go` 会通过一次性兼容发布自动升级。程序自动选择系统和架构，检查安装包大小及对应的 `.SHA256SUMS`，校验通过后才替换旧文件。Linux/macOS 保留普通文件权限并确保所有者可执行；Windows 会保留旧 `.exe` 的备份，命令退出后可删除提示中的备份目录。

更新只在主动执行时联网，不需要 GitHub 登录或 API Key。它不修改模型缓存，不会使用 `sudo` 或自动请求管理员权限。若安装目录不可写，请按原安装方式手动更新，或将 `trn` 安装到你有权限的目录。通过包管理器安装的版本，请继续用包管理器升级。`0.3.2-go` 及更早版本没有此命令，第一次需手动下载新版。

## 2. 第一次使用：自动准备模型

联网后直接输入翻译命令：

```sh
trn -t ja "今天工作完成了"
```

程序自动完成以下步骤：

1. 下载与当前系统匹配的 llama.cpp CPU 推理运行时（约 13–25 MB）。
2. 下载默认的 TranslateGemma 4B Q4_K_M 模型（约 2.49 GB）。
3. 校验预设文件大小和 SHA-256，然后启动本机模型服务并翻译。

文件保存在用户缓存目录，不会放进当前工作目录：默认 `~/.cache/trn/models/`；Windows 默认 `%LOCALAPPDATA%\trn\models\`。下载需要访问 GitHub 和 Hugging Face，耗时取决于网速。模型和运行时只需准备一次，后续命令复用缓存。第一次启动还需要加载模型，CPU 较慢的电脑可能等待数十秒。

缓存完成后可断开网络继续翻译。输入文本只发送给本机 `127.0.0.1` 上的推理服务，不会上传到项目服务器或云端 API。

## 3. 常用命令

```sh
# 指定目标语言，必要时明确指定源语言
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"

# 输入文件或标准输入
trn --from en -t zh --file article.txt
cat article.txt | trn --from zh -t en

# 使用质量档 12B；文件约 7.30 GB，需更多内存，CPU 推理更慢
trn --quality -t ja --file letter.txt

# 预先下载默认模型；可选 --quality
trn download
trn download --quality

# 查看模型缓存、服务状态；停止服务以释放内存
trn models
trn status
trn stop

# 删除默认模型缓存；添加 --quality 选择 12B
trn remove
trn remove --quality

# 显示版本
trn version
```

### 参数

| 参数 | 含义 |
|---|---|
| `-t` | 必填的目标语言：`zh`、`ja` 或 `en` |
| `--from` | 可选源语言：`zh`、`ja` 或 `en`。未指定时按字符启发式检测；混合文本建议明确指定 |
| `--file` | 从 UTF-8 文本文件读取输入 |
| `--quality` | 选择 TranslateGemma 12B Q4_K_M；默认是 4B |
| `--fast` | 显式选择默认 4B 模型 |
| `--no-kana` | 日语目标不添加假名读音 |

目标语言为日语时，默认会在译文汉字后标注假名；`--no-kana` 可关闭。终端支持颜色时，读音以灰色显示。

## 4. 模型选择和硬件

| 档位 | 模型文件大小 | 用途和代价 |
|---|---:|---|
| 默认 | TranslateGemma 4B Q4_K_M，约 2.49 GB | 一般 CPU 使用；首选档。实际内存占用高于文件大小 |
| `--quality` | TranslateGemma 12B Q4_K_M，约 7.30 GB | 上下文较复杂时可试；加载更慢、占用更多内存，不保证每条都更好 |

模型下载大小不是内存需求。运行期间还需要模型运行时、上下文和操作系统使用的内存；不要只凭模型文件大小判断能否运行。`trn stop` 可停止常驻服务并释放其内存。

## 5. 离线准备

在仍可联网时运行 `trn download`；若要用 12B，再运行 `trn download --quality`。等下载命令提示推理运行时就绪、模型已校验后，即可断网使用。用 `trn models` 查看预期的缓存路径。下载若中断，可重新运行同一命令；下载器会验证已完成文件，损坏文件不会被当作有效模型使用。

注意：更换机器、用户账户或 `XDG_CACHE_HOME` 后，缓存位置也会改变，需要重新下载或复制缓存文件。Windows 未设置 `XDG_CACHE_HOME` 时，默认使用 `%LOCALAPPDATA%`。

## 6. 配置

| 环境变量 | 用途 |
|---|---|
| `XDG_CACHE_HOME` | 指定缓存根目录；模型位于其下 `trn/models/` |
| `TRN_RUNTIME_DIR` | 指定自动下载的 llama.cpp 运行时目录；默认位于用户缓存目录 |
| `TRN_PORT` | 更改本机服务端口；翻译、`start`、`status` 和 `stop` 必须使用同一个值 |
| `TRN_MODEL_PATH` | 高级选项：覆盖选中档位的模型文件路径。必须是匹配档位的模型；不应指向个人文件目录 |
| `TRN_LLAMA_SERVER` | 使用已存在的 llama.cpp server 可执行文件，适用于高级用户 |

## 7. 源语言检测

自动检测按文字类型判断：有实际假名（包括半角片假名）判为日语；没有假名、有拉丁字母且没有汉字时判为英语；其余默认中文。`・`、`･`、`ー` 等符号不再被当成假名，仍原样送去翻译。只写汉字的日语和夹有实际日语假名的中文仍可能误判；可用 `--from zh`、`--from ja` 或 `--from en` 指定源语言。

## 8. 故障排查

- **首次翻译长时间没有返回：**首次需要下载约 2.5 GB 模型并加载到内存。查看网络、磁盘空间和服务日志；等待模型首次加载完成。
- **模型下载失败：**确认可访问 GitHub 与 Hugging Face，再运行 `trn download` 重试。企业代理如有 CA 错误，应安装组织提供的根证书；不要通过关闭证书校验来规避。
- **端口冲突或服务无响应：**运行 `trn status`；如果服务状态不一致，尝试 `trn stop` 后重新运行翻译命令。检查 `TRN_PORT` 是否在相关命令间保持一致。
- **内存不足：**停止服务，确认已缓存的是 4B 默认档；不要选择 `--quality` 的 12B。
- **译文语言错误：**显式设置 `--from` 和 `-t`。0.3.1-go 曾有中文目标可能回英文的问题，现已在 0.3.2-go 修复。可用 `trn --from ja -t zh "お先に失礼します。"` 检查。
- **文字识别正确但译文不准确：**模型可能遗漏语气、时间、金额、否定或条件。请对照原文审阅；报告记录了短句、长句和段落中的实测问题。

## 9. 模型与许可证

CLI 源码使用 [MIT 许可证](../LICENSE)。TranslateGemma 权重采用 Google Gemma 使用条款及相关政策，**不因 CLI 的 MIT 许可而变成 MIT**。模型文件不会随二进制发布，而是从固定来源下载并通过 SHA-256 校验。源代码中的模型仓库、修订号和校验值见 [`cmd/trn/main.go`](../cmd/trn/main.go)；运行时清单见 [`cmd/trn/runtime.go`](../cmd/trn/runtime.go)。使用权重前请查看 [Gemma 条款](https://ai.google.dev/gemma/terms)和[禁止使用政策](https://ai.google.dev/gemma/prohibited_use_policy)。

## 10. 翻译质量报告

请阅读[0.3.2 实测报告](translation-report-0.3.2.md)：它列出中→日、中→英、日→中、日→英、英→中、英→日六个方向的短句，以及长句、段落和长文的原始输入、模型输出、单次耗时和质量点评。该报告明确记录实际出现的意义偏差，并非宣传性准确率或人工润色样例。
