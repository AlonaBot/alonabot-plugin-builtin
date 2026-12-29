# 0.4.0 - 2026-12-29

## 新增

- Core 管理员可以用 `/plugin install <owner/repo>` 从 GitHub 安装组件，用 `/plugin update <名称或 ID>` 更新已安装的组件。Agent 也可以在管理员授权下调用更新工具。 ([#35](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/35))

## 变更

- `/whoami`、`/sid` 和 `/help` 的文本回复使用 Markdown 排版，配置表单补齐了中英文翻译。 ([#37](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/37), [#36](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/36))
