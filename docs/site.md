# 官网维护

站点发布目录是 `site/`。GitHub Actions 的 `Project website` 工作流用 Python 3.10+（仅标准库）生成双设备四模型单文件对照页和三语浏览器扩展指南，再上传到 GitHub Pages。变更推送到 `main` 后会自动发布，也可以在 Actions 手动运行。

当前网站四模型对照以 `benchmarks/four-model-inputs.json` 和 `benchmarks/four-model-results.json` 为唯一结果数据，覆盖 Ryzen 9 5900HX 与 Apple M1 Max 两台设备的同 13 条输入；设备信息、人工质量复核和逐条计时见 `benchmarks/model-comparison-5900hx.md`。`scripts/build_model_tests.py` 从 JSON 生成 `site/model-tests.html`，并内嵌 CSS、主题脚本、原文、输出与计时，页面无需同目录资源。旧的 v0.3.2-go 历史结果不再进入 Pages 部署。

扩展图解位于 `site/extension/`，由 `scripts/build_extension_guide.py` 生成三语页面。文案、模板和样式分别在 `scripts/extension_guide.json`、`scripts/extension_guide.html` 和 `scripts/extension_guide.css`。

本地预览（从仓库根目录执行）：

```sh
python3 scripts/build_model_tests.py
python3 scripts/build_extension_guide.py
python3 -m http.server --bind 127.0.0.1 --directory site 8000
```

首页的中文原文在 `site/index.html`，英文和日文用 `site/language.js` 的同名键维护。命令、数字和实测原文不随页面语言改写。关闭 JavaScript 时首页仍显示中文和完整链接。使用指南在 `docs/guide.zh-CN.md`、`docs/guide.en.md` 和 `docs/guide.ja.md`。首页链接到双设备四模型实测页。该页包含两设备分开的质量、速度、内存排名，13 条原文和 104 条模型输出；所有样式、脚本、数据和标志都内嵌于 `site/model-tests.html`。旧 `/report/`、`/report/en/` 和 `/report/ja/` 入口仅做兼容跳转，不再发布旧机器的测试结果。社交分享图 `site/cover.png` 为 `scripts/report/cover.svg` 的 1200 × 630 导出，修改标志时同步重导出。

在 `http://127.0.0.1:8000/`、`/model-tests.html` 与 `/extension/` 检查桌面、320px 和 390px 手机宽度；测试首页三语切换、系统亮暗主题、键盘操作和禁用 JavaScript 后的首页；在模型页核对两台设备表格、13 个可展开样本和译文是否完整、无横向溢出。旧 `/report/` 路径应跳转到新版模型对照页。修改首页的 CSS、脚本或图标后，同步更新其 URL 上的版本号，避免缓存旧资源。更新版本时，请根据 Release 中实际上传的资产同步首页三语的版本、下载入口和文档链接，不要使用可能跳过预发行版的 `releases/latest`。

## 自定义域名

官网是 <https://trn.iamcheyan.com/>。GitHub Actions 发布模式不读取仓库里的 `CNAME` 文件；域名绑定在本仓库的 Settings → Pages → Custom domain。Cloudflare 中只管理 `trn` 这条记录：类型 `CNAME`，目标 `iamcheyan.github.io`（不带 `/trn-cli/`），启用 Proxied。若需重新绑定，先用 DNS only 让 GitHub Pages 验证 CNAME、签发源站证书，再启用代理。

发布后应检查对应提交的 Pages 工作流、线上 HTML 和样式、代理状态、证书是否覆盖新域名，以及 HTTP 是否跳转到 HTTPS。若需配置 Cloudflare 的重定向，限制到该主机，不要为一个项目更改整个 zone 的策略。
