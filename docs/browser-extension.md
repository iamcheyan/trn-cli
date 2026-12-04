# trn 浏览器扩展 · v0.3.10 Linux amd64 开发包

在普通网页或网页邮箱的段落中选中文字，右键即可使用同一台电脑上的 trn 服务翻译该段。译文按原文的文字样式显示在段落下方；段落右侧的圆形指示器在翻译时显示进度，完成后变为三角按钮以收起或重新显示译文。译文会一直保留到关闭页面，可继续翻译多个段落并进行对照。扩展通过本机 HTTP API 工作，无需安装原生消息桥。

## 1. 下载并加载扩展

1. 在 [GitHub Releases](https://github.com/iamcheyan/trn-cli/releases) 找到 v0.3.10，从 **Assets** 下载对应浏览器的 `trn-extension-0.3.10-<browser>-linux-amd64-dev.zip`，其中 `<browser>` 为 `chrome`、`edge` 或 `firefox`。预构建包适用于 Linux amd64（x86-64）。解压后可看到 `extension/`、可执行文件 `trn`、`INSTALL.md` 和 `LICENSE`，无需构建。
2. **Chrome / Edge**：打开 `chrome://extensions` 或 `edge://extensions`，开启开发者模式，点击 **Load unpacked**（加载已解压的扩展程序），选择解压后的 `extension/` 文件夹。保留该文件夹供浏览器使用。
3. **Firefox 140 或更新版本**：打开 `about:debugging`，选 **This Firefox**（此 Firefox），点击 **Load Temporary Add-on**（临时载入附加组件），选择 `extension/manifest.json`。每次重启 Firefox 后需重新加载。

这些 ZIP 用于手动开发者安装。受管理的浏览器可能通过策略禁止加载，不要绕过策略。Firefox 常规安装需要 Mozilla 签名的 XPI。商店安装、签名发布和 Safari 不在本指南范围内。如需校验下载，可将 `SHA256SUMS-linux-amd64` 与 ZIP 放在同一目录，用 `sha256sum -c SHA256SUMS-linux-amd64 --ignore-missing` 检查已下载的 ZIP。

## 2. 准备模型并启动本机服务

在运行浏览器的同一台电脑上，从 ZIP 解压目录打开终端。联网执行 `./trn model`，用方向键和回车选择模型，再选「下载并设为当前模型」。首次可以选择 `gemma-4b`。模型准备好后运行 `./trn start`。

```sh
./trn model
./trn start
./trn status
```

如果 v0.3.10 的 `trn` 已在 `PATH` 中，可省略 `./`。使用 `./trn stop` 停止服务。

复制 `start` 或 `status` 输出的完整本地翻译服务 URL，包括 `http://` 和实际端口。默认是 `http://127.0.0.1:47831`，端口被占用时 `trn start` 会自动顺延。`TRN_PORT` 可指定首选端口。请勿使用内部推理端口。

## 3. 在工具栏弹窗测试连接

打开工具栏或扩展菜单中的 **trn Local Translate**。将完整地址粘贴到 **Server URL**，点击 **测试连接** 保存地址并检查服务。连接成功时显示 `Connection successful · model: …`。在 **Target** 选择目标语言，**Source** 可保留 **Auto-detect**。

如果地址无效或无法连接，确认服务已启动，并用 `./trn status` 核对端口。只接受 `localhost`、`127.0.0.1` 或 `[::1]` 的 HTTP 回环地址，请勿附加 `/translate` 等路径。

## 4. 选中文字并右键翻译

在普通网页或网页邮箱正文的段落里选中文字，右键点击选区并选择 **Translate selected text with trn**。插件会翻译所在段落：翻译时右侧显示圆形进度指示器，完成后译文按原文样式显示在下方，可点击三角按钮收起或重新显示。译文保持到关闭页面，能继续翻译多个段落。也可使用工具栏弹窗中 **Translation shortcut** 显示的快捷键。若浏览器不允许直接修改，使用弹窗里的 **Configure shortcut in browser settings**。

找不到菜单项时，确认已加载 v0.3.10 扩展，并在普通网页中重新选中文字。浏览器内部页面和扩展商店等受限页面不支持翻译。

## 接口

服务只绑定回环地址，并只接受浏览器扩展来源的跨域请求（`chrome-extension://`、`moz-extension://`）。网页脚本的请求会得到 403，避免任意网站占用本机算力。

| 方法与路径 | 用途 |
| --- | --- |
| `GET /health` | 服务状态、模型、推理后端 |
| `GET /capabilities` | 协议版本 2、模型 ID、可用语言、单段长度上限 |
| `POST /translate` | 请求 `{"text":"...","source_lang":"auto\|zh\|ja\|en","target_lang":"zh\|ja\|en"}`，返回 `{"translation":"...","model":"..."}` |

请求体上限 64 KB。扩展最多发送 700 个 Unicode 码点，服务声明更小的上限时以该上限为准。扩展仅读取选中段落的可见文本，不读取表单值、隐藏内容或其它段落。源语言为 `auto` 时由服务端判断。与目标语言相同时原样返回。

## 模型与非商业许可

服务使用 CLI 当前选中的模型。通过 `trn model` 切换模型后，运行 `trn start` 应用新选择，再从弹窗测试连接查看模型 ID。

- `gemma-4b`、`gemma-12b` 由 `trn start` 管理的 llama.cpp 服务运行。
- `nllb-600m`、`nllb-1.3b` 使用已校验的本机权重，翻译时需要装有 `ctranslate2==4.9.1` 和 `sentencepiece==0.2.1` 的解释器，用 `TRN_PYTHON` 指定。两款权重约 0.63 GB 和 1.39 GB，适用 CC-BY-NC-4.0。详见 [NLLB 依赖说明](./guide.zh-CN.md#安装-nllb-依赖)。

推理在本机执行，无 API 调用费用。模型权重需由 CLI 单独准备。

## 本机处理范围

扩展只在用户通过菜单或快捷键发起翻译时读取选中的文字和选区位置。仅将选中文字和源、目标语言发送给本机 trn，不上传网页内容，也不申请全站读取、历史、剪贴板或下载权限。扩展只保存设置。

## 开发者从源码构建与测试

以下命令用于仓库开发与打包。使用预构建 ZIP 请按上面的四个步骤操作。

```sh
python3 scripts/package-browser-extension.py --goos linux --goarch amd64 --out dist/browser
python3 extension/build.py all --out dist/browser-unpacked
go test -race ./...
node --test extension/tests/*.test.cjs
```

打包脚本用仓库的 `VERSION` 命名 ZIP，并生成 `SHA256SUMS-linux-amd64`。单独运行 `extension/build.py` 只生成各浏览器的解压目录。端到端测试方法见 [扩展开发说明](../extension/README.md)及 [测试目录](../extension/tests/)。

## 既有验证记录

Issue 189 的选区翻译复验截图显示 `Good morning.` 经本机 HTTP 服务翻译为 `早上好。`。这些截图记录此前的开发验证。发布 ZIP 的实际安装和校验需单独验证。[Chrome 截图](./evidence/browser-extension/chrome-selection-http-issue189.png) · [Firefox 截图](./evidence/browser-extension/firefox-selection-http-issue189.png)

更早的页面边缘按钮和 Native Messaging 截图保留在[验收索引](./evidence/browser-extension/README.md)。各平台产物与签名要求见[发布清单](./browser-extension-release.md)。
