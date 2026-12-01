# 官网维护

站点发布目录是 `site/`。GitHub Actions 的 `Project website` 工作流先用 Python 3.10+（仅标准库）生成 `site/report/index.html`，再上传到 GitHub Pages。变更推送到 `main` 后会自动发布，也可以在 Actions 手动运行。

翻译实测的内容以 `docs/go-translation-report-0.3.2.md` 和长文原文 `benchmarks/long_zh.txt` 为准。排版在 `scripts/report/`；不要手动编辑生成的单文件 HTML。

本地预览（从仓库根目录执行）：

```sh
python3 scripts/build_report.py
python3 -m http.server --bind 127.0.0.1 --directory site 8000
```

首页的中文原文在 `site/index.html`，英文和日文用 `site/language.js` 的同名键维护。命令、数字和实测原文不随页面语言改写。关闭 JavaScript 时首页仍显示中文和完整链接。使用指南在 `docs/guide-go.zh-CN.md`、`docs/guide-go.en.md` 和 `docs/guide-go.ja.md`。首页按当前语言链接到对应指南和更新章节，实测报告保留中文原文。首页和报告共用 `site/palette.css`、`site/theme.js` 和 `site/mark.svg`；构建脚本会把这些资源内嵌到报告，保留单文件阅读体验。社交分享图 `site/cover.png` 为 `scripts/report/cover.svg` 的 1200 × 630 导出，修改标志时同步重导出。

在 `http://127.0.0.1:8000/` 与 `http://127.0.0.1:8000/report/` 检查桌面、320px 和 390px 手机宽度；测试三语切换、系统亮暗主题、键盘操作、刷新后保留人工选择，以及禁用 JavaScript 后的首页。修改首页的 CSS、脚本或图标后，同步更新其 URL 上的版本号，避免缓存旧资源。更新版本时，请根据 Release 中实际上传的资产同步首页三语的版本、下载入口和文档链接，不要使用可能跳过预发行版的 `releases/latest`。

## 自定义域名

官网是 <https://trn.iamcheyan.com/>。GitHub Actions 发布模式不读取仓库里的 `CNAME` 文件；域名绑定在本仓库的 Settings → Pages → Custom domain。Cloudflare 中只管理 `trn` 这条记录：类型 `CNAME`，目标 `iamcheyan.github.io`（不带 `/trn-cli/`），启用 Proxied。若需重新绑定，先用 DNS only 让 GitHub Pages 验证 CNAME、签发源站证书，再启用代理。

发布后应检查对应提交的 Pages 工作流、线上 HTML 和样式、代理状态、证书是否覆盖新域名，以及 HTTP 是否跳转到 HTTPS。若需配置 Cloudflare 的重定向，限制到该主机，不要为一个项目更改整个 zone 的策略。
