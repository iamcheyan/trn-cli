# trn 浏览器扩展 · 本地开发版

从浏览器工具栏启用当前标签页，再点击页面边缘的 `trn`。扩展预加载当前可视范围内完整可见的段落或句子，点击右侧 `译` 展开译文。滚动后可再次点击边缘按钮。工具栏设置提供目标语言、源语言、边缘位置、句段模式和服务地址。

扩展通过本机 HTTP API 翻译，不联网上传网页内容，也不需要安装原生桥或 Python。

## 先启动服务

```sh
trn start      # 启动推理服务和本地 HTTP API
trn status     # 查看地址、模型和内部推理端口
trn stop       # 停止
```

`trn start` 默认监听 `http://127.0.0.1:47831`，端口被占用时会自动顺延到下一个可用端口，并打印实际地址。推理服务在同一台机器的内部回环端口上运行，不对外暴露。`TRN_PORT` 可指定首选端口。

普通翻译命令也会在需要时启动服务，因此先运行一次 `trn -t ja "..."` 之后扩展通常已经可以连接。

## 安装扩展

1. 解压对应浏览器、系统和 CPU 架构的 `-dev.zip`。压缩包内含 `extension/`、`trn`、`INSTALL.md` 和 `LICENSE`。
2. Chrome 在 `chrome://extensions` 打开开发者模式，选择「加载已解压的扩展程序」，指向 `extension/`。Edge 对应页面为 `edge://extensions`。
3. Firefox 在 `about:debugging#/runtime/this-firefox` 选择「临时载入附加组件」，打开 `extension/manifest.json`。固定 ID 为 `{71be9b71-fe15-492d-a05b-d29a405be20f}`，浏览器重启后需要重新临时加载。
4. 打开普通网页，从工具栏打开扩展，点击 **Enable on this tab**，再使用页面边缘的 `trn`。

安装时浏览器会提示扩展可访问 `127.0.0.1` 和 `localhost`。这是连接本机服务所必需的权限；扩展没有其他站点权限，也不读取浏览历史、Cookie 或剪贴板。

## 服务地址与排错

工具栏设置里的「服务地址」默认是 `http://127.0.0.1:47831`。如果 `trn start` 提示端口顺延，把实际地址填到这里。旁边有「测试连接」按钮，会显示已连接的模型或错误信息。

常见提示：

- **无法连接本机 trn 服务**：先运行 `trn start`；若仍失败，核对设置里的地址和端口。
- **端口被占用**：`trn start` 会自动换到下一个端口，按输出的地址更新设置即可。
- 浏览器重启后 Firefox 的临时扩展需要重新加载。

## 接口

服务只绑定回环地址，并只接受浏览器扩展来源的跨域请求（`chrome-extension://`、`moz-extension://`）。网页脚本的请求会得到 403，避免任意网站占用本机算力。

| 方法与路径 | 用途 |
| --- | --- |
| `GET /health` | 服务状态、模型、推理后端 |
| `GET /capabilities` | 协议版本 2、模型 ID、可用语言、单段长度上限 |
| `POST /translate` | 请求 `{"text":"...","source_lang":"auto\|zh\|ja\|en","target_lang":"zh\|ja\|en"}`，返回 `{"translation":"...","model":"..."}` |

请求体上限 64 KB，单段最多 700 个 Unicode 码点。源语言为 `auto` 时由服务端判断；与目标语言相同时原样返回。

## 模型与非商业许可

服务使用 CLI 当前选中的模型，扩展页面上会显示模型 ID。更改选择后重新启动服务（或重新点击边缘按钮）即可生效。

- `gemma-4b`、`gemma-12b`：由 `trn start` 管理的 llama.cpp 服务。
- `nllb-600m`、`nllb-1.3b`：使用已校验的本机权重，翻译时需要装有 `ctranslate2==4.9.1` 和 `sentencepiece==0.2.1` 的解释器，用 `TRN_PYTHON` 指定。两款权重约 0.63 GB 和 1.39 GB，适用 CC-BY-NC-4.0，详见 [NLLB 依赖说明](./guide.zh-CN.md#安装-nllb-依赖)。

推理在本机执行，无 API 调用费用；模型权重需由 CLI 单独准备。

## 本机处理范围

表单、编辑区、隐藏内容和屏外段落不会发送。译文缓存在当前文档内存，关闭页面即清除。全站读取、历史、剪贴板及下载权限均未申请。可见正文仍可能含私人资料，是否点击由用户决定。浏览器受限页面、子框架和站点 Shadow DOM 当前不处理。

## 源码构建

```sh
python3 scripts/package-browser-extension.py --goos linux --goarch amd64 --out dist/browser
python3 extension/build.py all --out dist/browser-unpacked
```

开发包包含扩展源码、桥接二进制（`trn`，含 `start`/`stop`/`status` 与 HTTP API）、安装说明和许可证。`SHA256SUMS-<os>-<arch>` 可用 `sha256sum -c` 检查。Firefox 常规安装需要 Mozilla 签名的 XPI；Chrome/Edge 开发包用于解压加载，商店分发待审核。Safari 需要 macOS/Xcode 构建容器应用和签名验证，本轮没有 Safari 产物。

## 开发验证

```sh
go test -race ./...
node --test extension/tests/*.test.cjs
xvfb-run -a node extension/tests/chromium-e2e.mjs chrome /path/to/chrome
xvfb-run -a python3 extension/tests/firefox-e2e.py <firefox-linux-amd64-dev.zip>
```

端到端测试需要先运行 `trn start`，并使用隔离的临时浏览器配置。

| 浏览器 | Debian x86-64 验证 |
| --- | --- |
| Chrome for Testing 159.0.8154.6 | 工具栏授权、加载、页面按钮和真实本机模型经 HTTP 翻译通过 |
| Edge 142.0.3595.94 | 工具栏启用当前标签页后经 HTTP 翻译通过，表单文字未生成按钮 |
| Firefox 140.16.0 ESR | 临时加载开发包后经 HTTP 翻译通过 |
| Safari | 待 macOS/Xcode 环境，尚无构建产物 |

截图见[验收索引](./evidence/browser-extension/README.md)。Windows/macOS 的安装和签名还需要在目标系统验收。调研来源和范围见[准备方案](./browser-extension-plan.md)，资产和签名要求见[发布清单](./browser-extension-release.md)。
