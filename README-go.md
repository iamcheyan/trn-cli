# trn-cli Go 使用说明

Go CLI 已成为仓库 `main` 主线，当前版本是 **0.3.3-go**。从这里开始阅读：

- 使用指南：[简体中文](docs/guide-go.zh-CN.md) · [English](docs/guide-go.en.md) · [日本語](docs/guide-go.ja.md)
- [中文、英文、日文六个方向的翻译实测和质量点评](docs/go-translation-report-0.3.2.md)
- [下载当前版本](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.3-go)
- [项目网站](https://trn.iamcheyan.com/)
- [用 `trn update` 从 GitHub 更新](docs/guide-go.zh-CN.md#更新程序)

程序本身是单个可执行文件。用户不需要预装 Go、Python、llama.cpp、编译器或 API Key。首次翻译需要联网自动下载并验证 CPU 推理运行时和模型；缓存好以后即可完全离线使用。模型不包含在发布包中。

每次正式发布前更新仓库根目录的 `VERSION`，并检查 README、使用说明和网站上的版本及下载链接同步更新。
