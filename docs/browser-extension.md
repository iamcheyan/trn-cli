# trn 浏览器扩展 · 本地开发版

从浏览器工具栏启用当前标签页，再点击页面边缘的 `trn`。扩展预加载当前可视范围内完整可见的段落或句子，点击右侧 `译` 展开译文。滚动后可再次点击边缘按钮。工具栏设置提供目标语言、源语言、边缘位置和句段模式。句子模式下，同段的译文按句序显示在段落下方。

自动检测纯汉字句段时，扩展参考页面的中文或日文 `lang` 标记。翻译成中文时，如果没有这样的线索且检测结果可能混淆中日文，扩展会提示在工具栏设置中手动选择源语言。

## 安装

需要 Python 3 运行注册脚本。扩展包里的开发版 `trn` 含原生桥和模型管理命令。用包内 `trn -model ID` 准备并选择模型，再使用扩展。桥读取与 CLI 相同的用户配置。若 CLI 使用自定义 `XDG_CONFIG_HOME` 或 `XDG_CACHE_HOME`，浏览器进程也须继承相同设置。

1. 解压对应浏览器、系统和 CPU 架构的 `-dev.zip`，从解压目录运行下面的注册命令。
2. Chrome 在 `chrome://extensions` 打开开发者模式，选择「加载已解压的扩展程序」，指向 `extension/`。Edge 对应页面为 `edge://extensions`。记下扩展 ID。
3. Firefox 在 `about:debugging#/runtime/this-firefox` 选择「临时载入附加组件」，打开 `extension/manifest.json`。固定 ID 为 `{71be9b71-fe15-492d-a05b-d29a405be20f}`，浏览器重启后需要重新临时加载。
4. 注册原生桥。Linux/macOS 运行 `python3 install-browser-host.py --browser chrome --extension-id <扩展ID> --binary ./trn`。Windows 用 `py -3` 和 `--binary .\trn.exe`。按需将 `chrome` 换成 `edge` 或 `firefox`。
5. 打开普通网页，通过工具栏图标点击 **Enable on this tab**，再使用页面边缘的 `trn`。若安装目录变化造成 Chromium 扩展 ID 改变，用新 ID 重新注册。

移除时先在扩展管理页移除扩展，再以相同注册参数加 `--uninstall` 清理当前用户桥接设置。

## 本机处理范围

扩展在页面上显示 CLI 选中的模型。更改 CLI 选模后，重新点击页面边缘按钮读取新选择。模型缺失或运行服务与选模不符时，扩展显示错误。

- `gemma-4b`、`gemma-12b` 使用 `trn start` 启动的本机服务。默认地址为 `127.0.0.1:47831`，浏览器须继承自定义 `TRN_PORT`。桥禁用 HTTP 代理和重定向。
- `nllb-600m`、`nllb-1.3b` 使用已准备并校验的本机模型。浏览器须能找到装有 `ctranslate2==4.9.1` 和 `sentencepiece==0.2.1` 的解释器，可用 `TRN_PYTHON` 指定绝对路径。两款权重约 0.63 GB 和 1.39 GB，适用 CC-BY-NC-4.0。详见 [NLLB 依赖说明](./guide.zh-CN.md#安装-nllb-依赖)。

推理在本机执行，无 API 调用费用。模型权重需由 CLI 单独准备。全站读取、历史、剪贴板及下载权限均未申请。表单和编辑区被排除，译文缓存在当前文档内存。可见正文仍可能含私人资料，是否点击由用户决定。浏览器受限页面、子框架和站点 Shadow DOM 当前不处理。

## 源码构建

```sh
python3 scripts/package-browser-extension.py --goos linux --goarch amd64 --out dist/browser
python3 extension/build.py all --out dist/browser-unpacked
```

开发包包含浏览器源码、桥接二进制、注册脚本、安装说明和许可证。`SHA256SUMS-<os>-<arch>` 可在包目录用 `sha256sum -c` 检查。Firefox 开发包为临时加载资产，正式安装需 Mozilla 签名。Chrome/Edge 开发包用于解压加载，商店分发待审核。Safari 需要 macOS/Xcode 构建容器应用和原生桥适配，再进行签名与实际安装验证。本轮没有 Safari 产物。

## 开发验证

```sh
go test -race ./...
node --test extension/tests/*.test.cjs
```

| 浏览器 | Debian x86-64 验证 |
| --- | --- |
| Chrome for Testing | 工具栏授权、加载、页面按钮和真实本机模型翻译通过 |
| Edge 142.0.3595.94 | 使用未修改的扩展清单在工具栏授权当前标签页，无额外站点权限，真实本机模型将 `Good morning.` 译为 `早上好。`，表单文字未生成按钮 |
| Firefox 140.16.0 ESR | 从重新构建的开发 ZIP 临时加载，使用包内原生桥和真实本机 TranslateGemma 4B 将 `Good morning.` 译为 `早上好。`。启停、可视筛选、展开、缓存和取消另用模拟推理后端验证 |
| Safari | 待 macOS/Xcode 环境，尚无构建产物 |

CLI 选模集成复验在 Chrome for Testing 158.0.8127.107 完成。三个隔离配置分别选用 `gemma-4b`、`nllb-600m`、`nllb-1.3b`，页面显示实际使用的模型。NLLB 两次复验均在 Gemma 端口无效时完成。截图见[验收索引](./evidence/browser-extension/README.md)。

端到端测试方法见 [扩展开发说明](../extension/README.md)。Windows/macOS 的安装和签名还需要在目标系统验收。调研来源和范围见 [准备方案](./browser-extension-plan.md)，资产和签名要求见 [发布清单](./browser-extension-release.md)。
