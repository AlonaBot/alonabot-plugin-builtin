# 0.2.0 - 2026-12-09

## 新增

- 可以脱离 Core 直接运行：`go run ./cmd/alonabot-plugin-builtin` 后在终端输入 `/whoami`、`/help` 等命令；Go 程序也可以用 `embedded.New().Plugin(builtin.New())` 嵌入本插件。普通构建和嵌入时 `/help` 显示文字菜单，安装包仍显示图片菜单。见[直接运行与嵌入](https://github.com/AlonaBot/alonabot-plugin-builtin/blob/v0.2.0/docs/development.zh-CN.md#直接运行与嵌入)。 ([#13](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/13))
- 用 Core 0.6.0 构建后，插件的日志自动归到对应的调用，可在管理端按调用查看。 ([#14](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/14), [Core #431](https://github.com/AlonaBot/AlonaBot/pull/431))

## 变更

- **需要 Core v0.6.0**：本版本使用组件协议 2.0，须与 Core 一起升级。 ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
- `/sid` 只输出会话身份，`/whoami` 只输出当前用户身份与权限角色；可复制的 SID、UID 放在 `「…」` 中，支持行内代码的平台可单击复制，其他平台显示同样的纯文本。 ([#6](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/6))
- `/sid` 返回 `实例:类型:会话ID[#话题]`，例如 `tg1:group:-100123#45`。升级后在原会话重发 `/sid`，用返回值替换外部配置中保存的旧 SID；`/whoami` 的 UID 仍为 `平台:用户ID`。 ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
- `commands_list` 的参数元数据用 `RawTail` 标记接收剩余原文的参数，读取此字段的客户端需将 `Variadic` 改为 `RawTail`。 ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
