# 浏览器扩展验收截图

截图来自 Debian 13 amd64 上的隔离浏览器配置，网页翻译使用本机回环地址上的合成页面。官网截图取自对应版本的本地草稿。复现步骤见[扩展开发说明](../../../extension/README.md)，交付状态见[发布清单](../../browser-extension-release.md)。

> 通信方式已按 issue 187 从 Native Messaging 改为本机 HTTP API（`trn start`）。下文标注为“原生桥”的截图记录的是改造前的历史验收，仅作对照；当前安装与使用以[扩展说明](../../browser-extension.md)为准。

## 本机 HTTP API 复验

Chrome for Testing 159.0.8154.6，Debian 13 amd64。先运行 `trn start`（服务在 `http://127.0.0.1:47831`，推理在内部回环端口），再加载扩展。截图记录页面按钮、真实本机模型的译文和页面显示的模型 ID。

| 截图 | 操作与实际结果 |
| --- | --- |
| [chrome-http-issue187.png](chrome-http-issue187.png) | 工具栏授权当前标签页，点击页面 `trn` 与 `译`，`Good morning.` 经 `POST /translate` 显示 `早上好。`，表单文字没有翻译按钮。 |

## Issue #190 段落内对照翻译

使用 v0.3.10 开发 ZIP 的临时解压副本、隔离浏览器配置、合成段落和本机模拟 HTTP API 验证。自动化只在临时包中将 API 地址改到本地 fixture；没有读取真实网页内容或访问模型服务。浏览器和段落内容均为合成测试数据。

右键菜单触发后，段落旁出现加载指示；完成后译文按原文样式显示在段落下方，默认展开，右侧三角可折叠或重显。第二段翻译后第一段仍保留。

| 截图 | 环境与实际结果 |
| --- | --- |
| [chrome-selection-http-issue190.png](chrome-selection-http-issue190.png) | Chrome for Testing 159.0.8154.6，Linux x86-64。两个合成英文段落分别返回预设中文译文，译文显示在各自原文下方并保留。 |
| [edge-selection-http-issue190.png](edge-selection-http-issue190.png) | Microsoft Edge 142.0.3595.94，Linux x86-64。同一段落内翻译流程及第二段持久显示通过。 |
| [firefox-selection-http-issue190.png](firefox-selection-http-issue190.png) | Firefox ESR 140.16.0，Linux x86-64。临时加载扩展后，两个段落均通过本机模拟 API 翻译；展开状态下译文显示在原文下方。Firefox 的鼠标点击折叠复测未通过自动化验证，展开/收起逻辑由共享实现和 Chromium 浏览器实测覆盖。 |

以上是扩展至本机 API 的浏览器集成测试；译文来自模拟 API，不是 TranslateGemma 或 NLLB 模型推理结果。

## Issue #190：段落内对照翻译

使用 v0.3.10 开发 ZIP 的隔离解压副本、独立浏览器配置、两个合成英文段落和本机模拟 HTTP API 验证。测试只改临时副本的服务地址，模拟 API 固定返回测试译文，不读取真实网页或调用模型。

右键菜单开始翻译后，段落旁立即出现圆形进度指示器；成功后译文按原文文字样式显示在下方，默认展开，右侧三角按钮可收起或再显示。继续翻译第二段后，第一段译文仍留在原位。

| 截图 | 环境与实际结果 |
| --- | --- |
| [chrome-selection-http-issue190.png](chrome-selection-http-issue190.png) | Chrome for Testing 159.0.8154.6，Linux x86-64。两段译文均显示在对应原文下方，且可保留多段结果。 |
| [edge-selection-http-issue190.png](edge-selection-http-issue190.png) | Microsoft Edge 142.0.3595.94，Linux x86-64。相同右键、段落内显示和连续翻译流程通过。 |
| [firefox-selection-http-issue190.png](firefox-selection-http-issue190.png) | Firefox ESR 140.16.0，Linux x86-64。临时载入 ZIP 后，两段译文均按原文样式显示并持续保留。 |

以上浏览器实测使用模拟翻译服务，证明扩展交互与本机 HTTP 通路；并非真实模型质量测试。

## 真实本机模型复验

Debian 13 amd64，独立 Xvfb 会话与临时浏览器配置。三次测试均经原生桥请求运行中的本机 TranslateGemma 4B Q4_K_M，各记录一次翻译请求和两次能力查询。截图保留网页视口，服务未重启。

| 截图 | 浏览器 | 操作与结果 |
| --- | --- | --- |
| [chrome-real-issue184-result.png](chrome-real-issue184-result.png) | Chrome for Testing 158.0.8127.107 | 通过扩展工具栏操作启用标签页，点击右侧 `trn`，再展开译文。`Good morning.` 下显示 `早上好。`，表单文字没有翻译按钮。 |
| [edge-real-issue184-result.png](edge-real-issue184-result.png) | Microsoft Edge 142.0.3595.94 | 从浏览器扩展菜单打开 trn，在当前页启用后点击边缘按钮和译文按钮。`Good morning.` 下显示 `早上好。`，表单文字没有翻译按钮。 |
| [firefox-real-issue184-result.png](firefox-real-issue184-result.png) | Firefox ESR 140.16.0 | 临时加载已校验的开发 ZIP，启用当前页后展开译文。包内原生桥通过临时回环转发连接本机模型，`Good morning.` 下显示 `早上好。`。 |

## CLI 选模集成复验

Chrome for Testing 158.0.8127.107 在 Debian 13 amd64 的三个独立配置中读取 CLI 选模。每次使用真实本机推理翻译 `Good morning.`，并核对页面显示的模型 ID。两次 NLLB 测试复用已校验权重和 Python 环境，测试配置中的 Gemma 端口故意设为无效值，验证译文来自 NLLB。

| 截图 | 实际结果 |
| --- | --- |
| [chrome-real-issue184-gemma-4b.png](chrome-real-issue184-gemma-4b.png) | `gemma-4b` 显示 `早上好。`。 |
| [chrome-real-issue184-nllb-600m.png](chrome-real-issue184-nllb-600m.png) | `nllb-600m` 显示 `您好.`。 |
| [chrome-real-issue184-nllb-1.3b.png](chrome-real-issue184-nllb-1.3b.png) | `nllb-1.3b` 显示 `您好.`。 |

## Edge 开发包选模复验

Microsoft Edge 142.0.3595.94，Debian 13 amd64。测试使用 `dist/browser-model-integration/trn-extension-0.3.5-edge-linux-amd64-dev.zip`，SHA-256 `5e11d1d7ae2e7b6066a1a682f975c2f78d70b83c0d4108b0202d8d9d721b7147`。三次测试串行进行，每次使用独立 Xvfb 会话、临时浏览器配置、单独的 CLI 选模文件，以及开发包内的原样扩展和原生桥。

每次通过 Edge 工具栏的扩展菜单打开 trn，以 `activeTab` 启用合成网页，再点击边缘按钮并展开 `Good morning.` 的译文。表单文字未生成翻译按钮。两次 NLLB 测试使用已有校验权重，且临时配置的 Gemma 端口为无效值。耗时从点击边缘按钮到展开结果并核对模型 ID，包含浏览器和桥接开销。

| 截图 | 页面模型 ID | 实际译文 | 耗时 |
| --- | --- | --- | --- |
| [edge-real-issue184-gemma-4b.png](edge-real-issue184-gemma-4b.png) | `gemma-4b` | `早上好。` | 17.23 秒 |
| [edge-real-issue184-nllb-600m.png](edge-real-issue184-nllb-600m.png) | `nllb-600m` | `您好.` | 4.31 秒 |
| [edge-real-issue184-nllb-1.3b.png](edge-real-issue184-nllb-1.3b.png) | `nllb-1.3b` | `您好.` | 16.94 秒 |

## Edge 工具栏与当前标签页授权

Microsoft Edge 142.0.3595.94，Debian 13 amd64，独立 Xvfb 会话，解压加载原样扩展清单。以下为原验收保留画面，显示工具栏流程的不同阶段。

| 截图 | 操作与画面 |
| --- | --- |
| [edge-original-toolbar-before.png](edge-original-toolbar-before.png) | 启动测试浏览器，停在 `about:blank`，工具栏扩展菜单尚未打开。 |
| [edge-original-toolbar-menu.png](edge-original-toolbar-menu.png) | 打开 Edge 的扩展菜单，确认 `trn Local Translate` 可选。 |
| [edge-original-after-popup.png](edge-original-after-popup.png) | 在合成页面中通过扩展弹窗启用当前标签页。弹窗出现停用按钮，页面右侧出现 `trn` 控件。画面拍在发起推理前。 |

## Firefox 模拟后端诊断

Firefox ESR 140.16.0，Debian 13 amd64，独立 Xvfb 会话，临时加载扩展并接模拟推理后端。以下原始截图记录兼容性诊断。修复后在最终清单上完成了启停、可视范围、展开收起、缓存和取消复测。模拟用例的通过结果见[安装和验证说明](../../browser-extension.md)。

| 截图 | 操作与画面 |
| --- | --- |
| [firefox-mock-original-popup.png](firefox-mock-original-popup.png) | 在合成页面打开扩展弹窗，显示语言、句段和边缘位置选项。 |
| [firefox-mock-original-before-click.png](firefox-mock-original-before-click.png) | 启用前的弹窗，主按钮显示 `Enable on this tab`。 |
| [firefox-mock-original-after-toggle.png](firefox-mock-original-after-toggle.png) | 初次点击启用后弹窗报告无法在该页启用，记录样式兼容修复前的失败。 |
| [firefox-mock-original-enabled.png](firefox-mock-original-enabled.png) | 结束弹窗操作后的测试页面，只显示合成原文。该画面未捕捉到译文。 |

## 官网本地草稿

Chrome for Testing 159.0.8154.6，Debian 13 amd64。构建报告后在隔离浏览器打开本地 `site/index.html`，用页面语言选择器切换并截取扩展下载区。每种语言均检查四个浏览器状态和零下载链接。所有截图均为本地草稿画面。

| 截图 | 操作与结果 |
| --- | --- |
| [site-draft-zh-1200.png](site-draft-zh-1200.png) | 选中文，1200 px 视口，四行状态以桌面双列布局显示。 |
| [site-draft-zh-320.png](site-draft-zh-320.png) | 选中文，320 px 视口，状态单列显示，无横向溢出。 |
| [site-draft-en-1200.png](site-draft-en-1200.png) | 选英文，1200 px 视口，标题及四行状态正确切换。 |
| [site-draft-en-320.png](site-draft-en-320.png) | 选英文，320 px 视口，状态单列显示，无横向溢出。 |
| [site-draft-ja-1200.png](site-draft-ja-1200.png) | 选日文，1200 px 视口，标题及四行状态正确切换。 |
| [site-draft-ja-320.png](site-draft-ja-320.png) | 选日文，320 px 视口，标题和说明换行，状态无横向溢出。 |
| [site-draft-zh-320-no-js.png](site-draft-zh-320-no-js.png) | 禁用 JavaScript 后打开本地页面，320 px 视口，中文标题和四行状态可读。 |

## 公开检查与验收边界

图片仅保留隔离测试界面、合成文字、回环地址或官网公开文案。逐图核对了账户、凭据、私人内容及无关桌面窗口。原有截图剥离了 PNG 附带元数据。此前留存的两个官网首页截图来自旧版 CLI 首页，未显示本次扩展区，未纳入目录。

Safari 尚无可运行的容器应用，因此暂无 Safari 验收截图。线上官网扩展下载区尚未部署，因此暂无线上验收截图。正式商店安装、签名和更新仍见发布清单。
