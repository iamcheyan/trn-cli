# 浏览器翻译扩展准备方案

## 实施更新

> 通信层已被 issue 187 取代：扩展不再使用 Native Messaging 与原生桥，改为 `trn start` 提供的本机 HTTP API（默认 `http://127.0.0.1:47831`，端口占用时自动顺延），仅允许浏览器扩展来源的跨域请求。下文相关章节保留为调研记录。



用户随后授权基于现有 TranslateGemma 服务实施。当前开发版、安装说明及构建命令见 [浏览器扩展](./browser-extension.md)。下文保留最初的调研和方案，包含尚未交付的发布计划。原生桥兼容范围仍为现有 TranslateGemma，前置需求的模型与接口未纳入。

## 首轮调研状态

本轮交付为独立调研与设计。调研在独立工作树进行，基线 `75f6752`（v0.3.5）。已通过 GitHub 授权只读接口核对需求 184 与前置 183，二者目前均为 OPEN。本文按功能重新组织方案，私有任务原文保留在原系统。

前置任务 `6aa0097a-7322-46b6-bce9-1a4d27caea5b` 的供应商策略拒绝及 errored 状态来自委派方报告。本轮未独立查询该任务运行记录。前置尚无交付证据，因此本轮截至方案，不实现依赖接口的插件代码，不发布。后续收到前置完成证据后再继续，无轮询或调度。

## 仓库事实与依赖

- `cmd/trn/main.go` 当前只有终端命令入口，支持 zh/ja/en。`fast/quality` 映射 TranslateGemma 4B/12B，CLI 负责下载、启动及调用本地 llama-server。
- llama-server 地址为 `127.0.0.1:47831`，可通过 `TRN_PORT` 改端口。`/health` 和 `/v1/chat/completions` 是当前推理运行时接口。源码没有扩展认证、配对、模型枚举或请求取消契约。
- `cmd/trn/chunks.go` 当前按段落和最多 700 Unicode 码点拆分。此限制与现有上下文有关，未来须按实际模型能力协商。
- 前置将引入 NLLB-200 600M/1.3B、`-model` 切换和状态信息，并调整模型参数。扩展模型列表、语言组合、加载进度、分块限制都依赖其最终实现。
- `.github/workflows/release.yml` 当前构建 Go CLI，`site/` 通过 Pages 工作流发布。扩展发布需增加独立构建产物和浏览器实测门槛，官网三语入口必须指向已存在的版本化资产。

恢复实施所需证据包括前置合入提交、CLI/API 使用方式、模型及语言能力说明、实际测试结果。先审阅这些交付，再固化扩展契约。

## 官方平台约束

| 浏览器 | 拟构建与发布 | 实际安装及验证边界 |
| --- | --- | --- |
| Chrome 桌面 | Manifest V3 构建 ZIP、校验和、安装说明，后续 Chrome Web Store 包 | ZIP 解压后可用于开发者模式测试。普通 Windows/macOS 外部安装受商店限制，Release ZIP 应标注开发者安装用途。商店审核及商店更新另有流程。 |
| Edge 桌面 | 独立 manifest/稳定扩展 ID，构建 ZIP，Edge Add-ons 提交包 | 官方 Partner Center 流程上传 ZIP。商店安装和解压加载需分别验收。 |
| Firefox 桌面 | 固定 Gecko ID，适配后台脚本生命周期，构建并经 Mozilla 签名的 XPI | 常规发行版分发需要签名。可走 AMO 上架或 unlisted 自分发签名。临时加载仅供开发测试，重启持久性和更新必须用签名包验证。 |
| Safari macOS | Safari Web Extension 容器 App + 扩展，Xcode 打包及 archive | Apple 当前工具名为 `safari-web-extension-packager`，旧名 converter。macOS 上实际构建、运行、签名和分发验证仍待具备环境。App Store 分发需开发者计划、签名及审核，站外分发可用 Developer ID 签名和公证的 App。通用扩展 ZIP 只能标作共享资源或源码包。 |

上述为文档支持范围，本轮尚无四浏览器实际运行结果。最低浏览器版本须由后续 API 兼容检查及实际版本矩阵确定。Safari iOS 属于待明确的平台范围，手机无法直接使用桌面本机进程，需独立容器内推理方案及设备验证，本轮不宣称支持。

Apple 也提供 App Store Connect 的网页打包路径。该路径的可用性不会替代本项目原生连接适配与 macOS 实际运行验证。[Chrome 安装说明](https://developer.chrome.com/docs/extensions/how-to/distribute/install-extensions) · [Edge 发布](https://learn.microsoft.com/en-us/microsoft-edge/extensions/publish/publish-extension) · [Firefox 签名](https://extensionworkshop.com/documentation/publish/signing-and-distribution-overview/) · [Safari 打包](https://developer.apple.com/documentation/safariservices/packaging-a-web-extension-for-safari) · [Safari 分发](https://developer.apple.com/documentation/safariservices/distributing-your-safari-web-extension)

## 同类交互参考

Immersive Translate 的官方使用文档提供段落悬停、按 Shift 显示双语和翻译样式设置，可参考段落定位、局部显示和用户显式触发的交互。其页面翻译功能范围更广，本需求采用边缘按钮触发的当前可视内容快照。[使用文档](https://immersivetranslate.com/en/docs/usage/)

Translate Web Pages 的公开仓库说明其页面文本交给 Google/Yandex 翻译，并记录浏览器受限页面等限制。可参考页面兼容问题和安装说明组织方式，本方案将翻译路由至用户浏览器所在电脑的 trn 进程。尚未审计或移植其源码。[公开仓库](https://github.com/FilipePS/Traduzir-paginas-web)

本轮搜索插件返回 `QUOTA_EXHAUSTED`，随后直接读取上述公开资料和官方文档。调研覆盖两项公开参考，交互判断来自其文档，尚未安装体验。

## 连接方式与拟定接口

### 本机边界

扩展的“本机”指运行浏览器的电脑。用户从另一台电脑访问网页时，Debian 上的 trn 进程无法自动成为那台电脑的 localhost 服务。各目标电脑需要安装匹配平台的 CLI/桥接程序。

拟优先使用 Native Messaging。内容脚本仅提取用户启动的文本，通过扩展后台调用原生桥，桥复用前置完成后的翻译和模型管理实现。Chrome/Edge 原生 host manifest 使用精确 `allowed_origins`，Firefox 使用 `allowed_extensions`。桥接受结构化翻译操作，拒绝页面指定命令、文件路径和任意 URL。扩展 ID 和原生 host 安装路径需随正式包稳定。注册动作由用户明确运行安装程序完成。[Chrome 原生通信](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging) · [Firefox 原生通信](https://developer.mozilla.org/en-US/docs/Mozilla/Add-ons/WebExtensions/Native_messaging)

Safari 使用包含扩展的原生 App 消息通道，原生 App 与 trn 后端的连接及沙箱权限需要在 macOS 原型验证后确定。共享消息语义可以复用，Chrome 的 host manifest 安装方式不能直接套用 Safari。[Apple 原生消息示例](https://developer.apple.com/documentation/safariservices/messaging-a-web-extension-s-native-app)

若前置交付了适合扩展的认证本地 HTTP 服务，可在审阅后重新选择 transport。启用该路径需明确回环地址、配对凭据、来源白名单、请求大小、超时、取消和版本协商。本轮没有新建服务或补写前置接口。

### 消息语义提案

以下是扩展需要的能力，均待前置交付后确认，当前 CLI 尚未提供这些操作。

- `capabilities` 返回协议版本、CLI 版本、稳定模型 ID、可用语言组合、最大文本长度及加载状态。
- `translate` 接收请求 ID、模型 ID、源/目标语言、文本、页面 generation 及本地块 ID。返回对应 ID、实际模型 ID、纯文本译文和可分类错误。
- `cancel` 取消请求 ID。若底层尚无推理取消，只移除排队请求并丢弃迟到结果，UI 如实报告正在结束。
- 错误类别包括后端缺失、版本不兼容、模型未下载、加载中、不支持语言、队列满、超时和取消。模型下载及切换需用户明确操作，页面预加载不隐式触发数 GB 下载。
- 消息不携带完整 URL、页面 HTML、表单值或浏览历史。日志仅记录计数、耗时和错误类型。

## 权限与首次使用

拟申请 `activeTab`、`scripting`、`storage` 和必要的 `nativeMessaging`。首次通过浏览器工具栏启用当前标签页，再注入页面边缘按钮。若用户希望网站加载时直接显示边缘按钮，可按网站单独授予可选 host permission。该模式注入按钮时仍需等待用户点击后才提取及翻译文本。四个边缘位置可选，默认右侧中央，按钮支持键盘、屏幕阅读器和避让网页控件。

`activeTab` 依赖明确用户操作，跨源导航会撤销访问，受限页面无法注入。按钮持续显示与权限模式的关系应写入安装说明。默认不申请全站读取、cookies、历史、webRequest、剪贴板或下载权限。隐私模式默认关闭。[activeTab 官方说明](https://developer.chrome.com/docs/extensions/develop/concepts/activeTab)

## 当前可视内容与句段处理

1. 用户点击边缘按钮时捕获当前 viewport、页面 generation、可见候选块和文本版本。每次点击是一次快照，后续滚动只更新按钮定位，不自动启动新内容翻译。下一屏需再次点击。
2. 用 DOM 文本遍历和块语义寻找正文段落，限定工作量，跳过脚本、样式、导航、编辑区、表单控件、隐藏/折叠及扩展自身节点。排除 `input`、`textarea`、`select`、`contenteditable` 和整个表单子树。页面可见正文仍可能含私密信息，默认仅交给本机后端且不持久保存正文。
3. `IntersectionObserver` 的 `rootMargin` 为零，用作几何可见性筛选，辅以 computed style、client rect 和局部命中检测。其结果并不保证没有遮挡，需用遮罩、滚动容器、缩放和 sticky 元素样例实测。跨域 iframe、关闭的 shadow root 和受限页面显示能力提示。[IntersectionObserver](https://developer.mozilla.org/en-US/docs/Web/API/Intersection_Observer_API)
4. 段落模式只接受完整可见段落。部分进入视口的长段落按 `Intl.Segmenter` 句子边界和 Range 几何拆分，仅预加载完整可见句子。跨屏句子先跳过，手动选择局部文字的功能留待另行确认。避免通过一个相交像素发送屏外长文。缺少 Segmenter 时使用保守的中英日标点后备分句，并按后端能力限制长度。[Intl.Segmenter](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/Segmenter)
5. 每个候选句段右侧显示翻译按钮，状态区分排队、翻译中、已就绪、失败。边缘按钮触发后台预加载，句段按钮只在原文下方展开/收起结果，也支持提前展开等待状态。

## 缓存、并发与动态页面

拟定初始资源预算为每次快照最多 20 块、总计 8000 Unicode 码点，单块上限服从后端能力。达到上限时明确提示再次点击继续。初始并发为 1，可按后端能力提高到 2。队列只接收本次快照文本，用户关闭翻译、导航、标签页隐藏或候选离屏时取消未开始项，并丢弃过期结果。所有数值为设计初值，后续通过实际模型延迟和内存测量调整。

缓存采用标签页会话内存 LRU，建议最多 200 条/2 MiB。键包含规范化文本摘要、源/目标语言、模型 ID、后端版本及翻译选项。跨标签页、跨网站不共享正文缓存，关闭标签页清空。持久 storage 仅保存设置及权限选择。失败与取消不写入成功缓存，重复请求合并后按引用计数取消。

用节流的 MutationObserver 检测原文变化、SPA 导航、虚拟列表节点复用及节点移除。变化后旧文本版本结果失效，新内容等待下一次用户触发。扩展自身插入节点单独标记，防止重复观察与递归翻译。后台 service worker 重启后进行会话握手，避免重复执行已过期快照。

## 样式和设置

译文作为单独节点紧随原文，使用安全 `textContent`，在隔离样式容器中复制原文的字体族、字号、字重、行高、颜色、方向和必要段间距。原文含多个行内样式时选取段落主体样式，保留原链接和事件行为。句子模式使用 DOM Range 锚点与独立译文行，无法安全锚定时提示该块暂不可展开。按钮使用独立定位层，支持 RTL、竖排和窄屏时避让。

设置包括边缘位置、段落/句子模式、源语言自动或手选、目标语言、模型、当前网站授权及缓存清空。模型列表从 capabilities 获取。字体跟随页面，结果显示原文与译文，失败提供局部重试。提供关闭当前页翻译并移除全部插入节点的操作。

## 发布、下载与更新方案

后续构建产物建议采用 `trn-extension-<version>-chrome.zip`、`-edge.zip`、签名 `-firefox.xpi` 和经 macOS 验证的 Safari 容器 App 分发包，各附 SHA-256、所需 CLI 最低版本、权限和安装说明。具体版本管理在前置合入后确定。

Chrome/Edge ZIP 用于开发者安装和商店提交，商店更新使用商店机制。Firefox 自分发需签名 XPI 和 HTTPS 更新元数据，后续验证实际更新流程。Safari 站外更新随已签名公证 App 分发，App Store 更新随商店。扩展执行代码全部随包分发。

官网 `site/index.html` 和 `site/language.js` 以后增加三语对应入口，展示平台、包类型、签名状态、安装方式和实际测试版本。只引用已经上传并可下载的 Release 资产。未完成的浏览器显示待验证状态。发布任务需要四浏览器验收证据与前置完成证据后才执行。

## 后续验收清单

- [ ] 前置合入及模型/语言能力核对，CLI 版本与扩展协议版本握手通过。
- [ ] 在隔离测试 profile 中验证 Chrome、Edge、Firefox，macOS 使用独立测试用户或 profile 验证 Safari。
- [ ] 使用真实本地模型完成中英日适用方向，逐项记录模型、OS、浏览器版本及耗时。
- [ ] 点击前零文本请求，点击后仅本次快照可视句段，滚动后新段落需再次点击。
- [ ] 表单、密码、编辑区、隐藏文本、超长跨屏段落、iframe 和遮罩样例的捕获边界通过。
- [ ] 句段右侧按钮可键盘访问，展开后译文安全显示且匹配原文主体样式，关闭后恢复页面。
- [ ] 动态页面、SPA、虚拟列表、RTL、竖排、320px、缩放和深浅色验证通过。
- [ ] 队列上限、缓存命中、语言/模型变更失效、离屏取消、导航取消、后端断开和恢复验证通过。
- [ ] 原生桥拒绝错误扩展 ID、畸形/超大消息和任意命令，页面无法直接调用后端桥。
- [ ] CLI 首次缺模型时显示用户操作入口，取消与超时行为和能力报告一致。
- [ ] 四浏览器实际安装、重启保留、升级、卸载验证通过，Firefox 签名 XPI 和 Safari 签名/公证证据齐备。
- [ ] Release 下载及 SHA-256 核对通过，官网三语入口与实际资产一致，记录商店审核状态。

## 尚需环境与本轮验证

尚需目标 Windows/macOS/Linux 上的测试浏览器与本机 CLI、macOS/Xcode/Safari、Apple 开发者签名及公证能力、Mozilla 签名账号，以及后续商店渠道所需的 Chrome/Edge 开发者账号。账号凭据应由各平台授权流程提供。本轮未查询其他机器，也未确认这些环境已经可用。

本轮完成 Git 工作树和基线检查、仓库入口及发布配置阅读、需求授权只读核对、官方文档 HTTP 读取及同类公开资料阅读。Apple 新打包文档和分发文档已通过其 Markdown 接口核对。公开 API 匿名读取私有需求返回 404，随后使用已授权 GitHub CLI 读取成功。

本轮只创建此方案文件，没有启动模型、安装扩展、运行浏览器、构建插件、推送代码或重启服务。当前未验证项为前置交付、接口实现、四浏览器功能、签名安装及发布，后续按上方清单完成。
