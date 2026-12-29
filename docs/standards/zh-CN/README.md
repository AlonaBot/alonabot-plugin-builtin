# Builtin 编码规范

通用约定见 [Core 编码规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/standards/README.md)。本仓只记录 Builtin 的例外。

- 根入口文件按角色固定为 `plugin.go`（`package builtin`）。聊天命令少，直接注册，不建路由表；`internal/` 下直接按领域平铺 `handler`、`menu`、`render`、`tool`、`rpc` 和 `store`，不设与组件同名的包裹层，也不将持久层塞到入口包。
- Tool/RPC 保留原权限和 SDK 上下文。JSON 具名载荷不能仅为整理目录搬包，包路径和类型名参与 schema ID。
- 具名函数使用简体中文 Go doc，按步骤解释多阶段操作；日志和错误字符串用英文，不记录凭据或完整输入。
- 通过[开发指南](../../development/zh-CN/README.md)中的命令检查；外部平台使用模拟端，临时本机用例不进入 PR。
