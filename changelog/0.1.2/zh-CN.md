# alonabot-plugin-builtin 0.1.2 - 未发布

### 变更

- 命令权限与组件目录改用 SDK 分类包 ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384))。
- 升级到 AlonaBot 0.6.0 的协议 2.0 SDK。四个 Agent 工具独立登记，原有 JSON RPC 路径及权限保留。构建时使用配套的 `alonabot` CLI，运行时使用 AlonaBot 0.6.0 Core。
- `/sid` 现在返回 `实例:类型:会话ID[#话题]`，例如 `tg1:group:-100123#45`。升级后可在原会话重发 `/sid`，用返回值替换保存在外部配置中的旧 SID。`/whoami` 的 UID 仍采用 `平台:用户ID`。
- `commands_list` 的参数元数据使用 `RawTail` 表示接收剩余原文的参数。读取此字段的客户端需将 `Variadic` 改为 `RawTail`。
