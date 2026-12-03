# trn-cli 使用说明

**简体中文** · [English](guide.en.md) · [日本語](guide.ja.md)

`trn` 是一个在本机运行的中文、日语、英语翻译 CLI。发行版是单个可执行文件，默认 TranslateGemma 后端不要求预装 Go、Python、llama.cpp 或编译器。第一次翻译时，它会自动下载并验证所需文件；之后可以离线翻译，无需 API Key。

本指南适用于 v0.3.9，包含持久化模型选择和 NLLB 用法。

- [发布版本文件 `VERSION`](../VERSION)
- [下载已发布的 v0.3.9](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.9)
- [中英日实测报告](translation-report-0.3.2.md)
- [项目网站](https://trn.iamcheyan.com/)

## 1. 安装

请按系统和 CPU 架构选择 v0.3.9 发布包。如需从源码构建，在仓库根目录用 Go 1.24 或更高版本运行 `go build -o trn ./cmd/trn`。Windows 上将输出参数改为 `-o trn.exe`。

| 系统 | 架构 | 下载文件 |
|---|---|---|
| Linux | x86-64 | `trn-0.3.9-linux-amd64.tar.gz` |
| Linux | ARM 64 位 | `trn-0.3.9-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.9-darwin-amd64.tar.gz` |
| macOS | Apple 芯片 | `trn-0.3.9-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.9-windows-amd64.zip` |
| Windows | ARM 64 位 | `trn-0.3.9-windows-arm64.zip` |

下载对应压缩包，解压后运行其中的 `trn`（Windows 为 `trn.exe`）。建议把可执行文件放到 `PATH` 中的目录，方便从任意目录调用。每个压缩包都有对应的 `.SHA256SUMS` 校验文件。可用 Linux 的 `sha256sum`、macOS 的 `shasum -a 256` 或 PowerShell 的 `Get-FileHash -Algorithm SHA256` 计算压缩包的 SHA-256，再与校验文件比对。

Linux 上的 TranslateGemma 运行时要求 glibc 2.34 或更新版本（例如 Debian 12、Ubuntu 22.04）。

### 更新程序

```sh
trn update --check  # 只检查，不下载安装包
trn update          # 下载并更新当前的 trn 或 trn.exe
```

`trn update` 会从 GitHub Releases 查找更高版本，包括预发行，但跳过草稿和未编号的构建。`0.3.5` 起使用 `vX.Y.Z` 标签；`0.3.3-go` 和 `0.3.4-go` 可通过兼容发布直接更新到最新版。程序自动选择系统和架构，检查安装包大小及对应的 `.SHA256SUMS`，校验通过后才替换旧文件。Linux/macOS 保留普通文件权限并确保所有者可执行；Windows 会保留旧 `.exe` 的备份，命令退出后可删除提示中的备份目录。

更新只在主动执行时联网，不需要 GitHub 登录或 API Key。它不修改模型缓存，不会使用 `sudo` 或自动请求管理员权限。若安装目录不可写，请按原安装方式手动更新，或将 `trn` 安装到你有权限的目录。通过包管理器安装的版本，请继续用包管理器升级。`0.3.2-go` 及更早版本没有此命令，第一次需手动下载新版。

## 2. 第一次使用：自动准备模型

联网后直接输入翻译命令：

```sh
trn -t ja "今天工作完成了"
```

使用默认的 `gemma-4b` 时，程序自动完成以下步骤：

1. 下载与当前系统匹配的 llama.cpp CPU 推理运行时（约 13–25 MB）。
2. 下载默认的 TranslateGemma 4B Q4_K_M 模型（约 2.49 GB）。
3. 校验预设文件大小和 SHA-256，然后启动本机模型服务并翻译。

文件保存在用户缓存目录，不会放进当前工作目录：默认 `~/.cache/trn/models/`；Windows 默认 `%LOCALAPPDATA%\trn\models\`。下载需要访问 GitHub 和 Hugging Face，耗时取决于网速。模型和运行时只需准备一次，后续命令复用缓存。第一次启动还需要加载模型，CPU 较慢的电脑可能等待数十秒。

缓存完成后可断开网络继续翻译。TranslateGemma 输入文本只发送给本机 `127.0.0.1` 上的推理服务，不会上传到项目服务器或云端 API。

## 3. 常用命令

```sh
# 指定目标语言，必要时明确指定源语言
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"

# 输入文件或标准输入
trn --from en -t zh --file article.txt
cat article.txt | trn --from zh -t en

# 交互选择模型，或直接选择 12B
trn model
trn model gemma-12b

# 查看模型和缓存路径；version 只显示本地元数据，不下载
trn models
trn version

# 准备当前选择，或指定模型预下载（不切换选择）
trn download
trn download nllb-600m

# 删除当前模型缓存，或指定要删除的模型
trn remove
trn remove nllb-600m

# 启动选定的 Gemma 服务或指定 Gemma
trn start
trn start gemma-4b
trn status
trn stop
```

直接运行 `trn`（不带参数）会显示完整帮助，包含命令列表、选项和示例。所有子命令都不带前导短横线：`trn model`、`trn download`、`trn start`、`trn update`、`trn settings`。旧写法 `trn -model`、`trn -v` 和 `trn download -model ID` 仍可用，但文档统一使用子命令。

不带 ID 的 `trn model` 会通过 CLI 标准输入提示，在终端输入模型旁边的数字。无论通过编号还是 ID 选择，都只有模型准备成功后才保存选择。选择模型和 `download` 只准备模型文件及运行环境；NLLB 权重可以在未安装 Python 依赖时先下载校验，缺依赖只会在翻译时提示。Gemma 服务在翻译时自动启动，也可用 `trn start` 手动启动。`start`、`status`、`stop` 只管理 Gemma 服务。

### 参数

| 参数 | 含义 |
|---|---|
| `-t` | 必填的目标语言：`zh`、`ja` 或 `en` |
| `--from` | 可选源语言：`zh`、`ja` 或 `en`。未指定时按字符启发式检测；混合文本建议明确指定 |
| `--file` | 从 UTF-8 文本文件读取输入 |
| `--no-kana` | 本次关闭假名读音 |

### 保存 CLI 设置

```sh
trn settings
trn settings set kana off
trn settings set kana on
trn settings set target ja
trn settings set target none
```

`kana` 默认开启。译成日语时，假名标在译文的汉字后。日译中时，带假名的日语原文显示在标准错误流，中文译文仍写入标准输出，方便用管道或重定向取译文。`--no-kana` 仅关闭本次注音。

`target` 可保存默认目标语言（`zh`、`ja` 或 `en`）。命令中的 `-t` 优先，设为 `none` 可清除默认值。

## 4. 模型选择和硬件

| 模型 ID | 模型 | 用途和代价 |
|---|---|---|
| `gemma-4b`（默认） | TranslateGemma 4B Q4_K_M，约 2.49 GB | 一般 CPU 使用；首选档。实际内存占用高于文件大小 |
| `gemma-12b` | TranslateGemma 12B Q4_K_M，约 7.30 GB | 上下文较复杂时可试；加载更慢、占用更多内存，不保证每条都更好 |
| `nllb-600m` | NLLB-200 distilled 600M，CTranslate2 INT8，约 0.63 GB | 草译 |
| `nllb-1.3b` | NLLB-200 distilled 1.3B，CTranslate2 INT8，约 1.39 GB | 草译 |

模型下载大小不是内存需求。运行期间还需要模型运行时、上下文和操作系统使用的内存；不要只凭模型文件大小判断能否运行。`trn stop` 可停止 Gemma 常驻服务并释放其内存。NLLB 每次翻译在本机离线运行，不使用后台服务。

### 安装 NLLB 依赖

联网时创建 Python 3 虚拟环境，安装 CTranslate2 和 SentencePiece。每次打开要使用 NLLB 的终端时，将 `TRN_PYTHON` 设为虚拟环境 Python 解释器的绝对路径。

Linux 或 macOS（Bash 或 Zsh）

```sh
python3 -m venv "$HOME/.venvs/trn-nllb"
. "$HOME/.venvs/trn-nllb/bin/activate"
python -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
export TRN_PYTHON="$HOME/.venvs/trn-nllb/bin/python"
```

Windows（PowerShell）

```powershell
python -m venv "$env:USERPROFILE\.venvs\trn-nllb"
$env:TRN_PYTHON = "$env:USERPROFILE\.venvs\trn-nllb\Scripts\python.exe"
& $env:TRN_PYTHON -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
```

保持联网，运行 `trn model nllb-600m` 或 `trn model nllb-1.3b` 准备并选定模型。之后可直接运行翻译命令，无需 `trn start`。

## 5. 离线准备

联网时运行 `trn download` 准备当前模型；也可运行 `trn download gemma-12b` 预备 12B 而不切换选择。等模型准备并校验完成后即可断网。NLLB 还需要提前准备 Python 依赖（见[安装 NLLB 依赖](#安装-nllb-依赖)）。用 `trn models` 查看缓存路径。下载中断可重试同一命令。

注意：更换机器、用户账户或 `XDG_CACHE_HOME` 后，缓存位置也会改变，需要重新下载或复制缓存文件。Windows 未设置 `XDG_CACHE_HOME` 时，默认使用 `%LOCALAPPDATA%`。

## 6. 配置

当前选择保存在 `$XDG_CONFIG_HOME/trn/config.json`；未设置该变量时，使用 `os.UserConfigDir()`（Linux 通常为 `~/.config`、macOS 为 `~/Library/Application Support`、Windows 为 `%APPDATA%`），并追加 `trn/config.json`。没有已保存配置时，旧环境变量 `TRN_MODEL=fast|quality` 分别回退为 `gemma-4b` 或 `gemma-12b`；都未设置则默认 `gemma-4b`。Gemma 继续使用模型缓存根目录下的 `fast/` 和 `quality/`。NLLB 使用同一根目录下的 `nllb-600m/` 和 `nllb-1.3b/`。

| 环境变量 | 用途 |
|---|---|
| `XDG_CACHE_HOME` | 指定缓存根目录；模型位于其下 `trn/models/` |
| `TRN_RUNTIME_DIR` | 指定自动下载的 llama.cpp 运行时目录；默认位于用户缓存目录 |
| `TRN_PORT` | 更改 Gemma 本机服务端口；Gemma 翻译、`start`、`status` 和 `stop` 必须使用同一个值 |
| `TRN_MODEL_PATH` | 高级覆盖：Gemma 指向已有的 GGUF 文件，NLLB 指向包含所需模型文件的已有目录。文件必须通过所选模型的校验。设置此覆盖时禁止运行 `trn remove` |
| `TRN_PYTHON` | NLLB 虚拟环境的 Python 解释器绝对路径。Linux/macOS 使用 `bin/python`，Windows 使用 `Scripts/python.exe` |
| `TRN_LLAMA_SERVER` | 使用已存在的 llama.cpp server 可执行文件，适用于高级用户 |

## 7. 源语言检测

自动检测按文字类型判断：有实际假名（包括半角片假名）判为日语；没有假名、有拉丁字母且没有汉字时判为英语；其余默认中文。`・`、`･`、`ー` 等符号不再被当成假名，仍原样送去翻译。只写汉字的日语和夹有实际日语假名的中文仍可能误判；可用 `--from zh`、`--from ja` 或 `--from en` 指定源语言。

## 8. 故障排查

- **首次翻译长时间没有返回：**首次需要下载约 2.5 GB 模型并加载到内存。查看网络、磁盘空间和服务日志；等待模型首次加载完成。
- **模型下载失败：**确认可访问 GitHub 与 Hugging Face，再运行 `trn download` 重试。企业代理如有 CA 错误，应安装组织提供的根证书；不要通过关闭证书校验来规避。
- **端口冲突或服务无响应：**运行 `trn status`；如果服务状态不一致，尝试 `trn stop` 后重新运行翻译命令。检查 `TRN_PORT` 是否在相关命令间保持一致。
- **内存不足：**停止 Gemma 服务，并运行 `trn model gemma-4b` 切换到较小模型。
- **译文语言错误：**显式设置 `--from` 和 `-t`。0.3.1-go 曾有中文目标可能回英文的问题，现已在 0.3.2-go 修复。可用 `trn --from ja -t zh "お先に失礼します。"` 检查。
- **文字识别正确但译文不准确：**模型可能遗漏语气、时间、金额、否定或条件。请对照原文审阅；报告记录了短句、长句和段落中的实测问题。

## 9. 模型与许可证

NLLB 权重采用 [CC-BY-NC-4.0](https://creativecommons.org/licenses/by-nc/4.0/)（仅限非商业用途）。NLLB 仅建议用于草译，请对照原文审阅。

CLI 源码使用 [MIT 许可证](../LICENSE)。TranslateGemma 权重采用 Google Gemma 使用条款及相关政策，**不因 CLI 的 MIT 许可而变成 MIT**。模型文件不会随二进制发布，而是从固定来源下载并通过 SHA-256 校验。源代码中的模型仓库、修订号和校验值见 [`cmd/trn/main.go`](../cmd/trn/main.go)；运行时清单见 [`cmd/trn/runtime.go`](../cmd/trn/runtime.go)。使用权重前请查看 [Gemma 条款](https://ai.google.dev/gemma/terms)和[禁止使用政策](https://ai.google.dev/gemma/prohibited_use_policy)。

## 10. 翻译质量报告

请阅读[0.3.2 实测报告](translation-report-0.3.2.md)：它列出中→日、中→英、日→中、日→英、英→中、英→日六个方向的短句，以及长句、段落和长文的原始输入、模型输出、单次耗时和质量点评。该报告明确记录实际出现的意义偏差，并非宣传性准确率或人工润色样例。
