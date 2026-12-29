# 参与插件开发

[English](CONTRIBUTING.md) · 简体中文

## 开始修改

从最新 `main` 创建独立 worktree。较大的行为或数据改动先在 Issue 说明使用场景和预期结果。新增依赖前，说明必要性与替代方案并取得维护者批准。

工具链与验证命令见[源码开发](docs/development/zh-CN/README.md)，写法和测试范围见[编码规范](docs/standards/zh-CN/README.md)。保留其他贡献者的工作。

## 提交 PR

提交消息、PR 标题与最终 squash 消息统一遵循 [Core 贡献规范](https://github.com/AlonaBot/AlonaBot/blob/main/CONTRIBUTING.zh-CN.md)。

1. 使用 `type(scope): 中文摘要`，例如 `fix(config): 修复配置读取`。类型采用 Core 支持的 Conventional Commits 类型；scope 为实际修改的模块名，使用小写英文字母或数字，可用连字符连接。摘要说明技术变化，省略任务编号、模型与执行工具署名。
2. 破坏性变更使用 `type(scope)!: 中文摘要`，并在提交正文、PR 的兼容性段落及最终 squash 正文中独立写一行 `BREAKING CHANGE: 具体影响及迁移方式`。
3. PR 指向 `main`，按 [PR 模板](.github/PULL_REQUEST_TEMPLATE.md)填写变更原因、实际验证、兼容性与风险，并完成清单。写明提交的测试新增行数与本地未提交测试结果，关联 Issue 使用 `Closes #编号`。
4. [PR metadata](.github/workflows/pr-metadata.yml) 校验标题、正文及相对 base 的全部新增提交；工作流读取受信 base，PR 内容与 head Git 对象仅作为数据校验。维护者核对确认项与实际改动。
5. 合并前用 `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <消息文件>` 校验最终 squash 消息。`main` 要求当前 head 的必需检查通过、同步主分支并解决讨论；仅开放 squash merge，规则同样约束管理员。

在仓库根执行 `git config --local core.hooksPath scripts/hooks` 启用提交消息校验；该设置对本仓库及关联 worktree 生效。Dependabot 保持每日 SDK 升级，生成的提交与 PR 同样遵循上述规范。

## 报告问题

附上插件版本、Core 版本、系统和复现步骤，日志及配置先脱敏。AlonaBot 的安全问题请通过[私密安全报告](https://github.com/AlonaBot/AlonaBot/security/advisories/new)提交。

目录、命名与测试以插件编码规范为准，仓库专用约定写在规范文末。维护者流程见[发布指南](docs/development/zh-CN/releasing.md)。贡献采用 [MIT License](LICENSE)，按要求保留第三方版权声明。
