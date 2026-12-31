# 开发 Builtin

使用 [go.mod](../../../go.mod) 指定的 Go 工具链。在仓库根目录运行：

```sh
alonabot build ./cmd/alonabot-plugin-builtin --out bin
./bin/alonabot-plugin-builtin
```

发送 `/whoami` 或 `/help`，用 Ctrl-C 停止。库模式缺打包字体时会使用文字菜单。想验证完整资源，用匹配 SDK 的 CLI 执行 `alonabot run . --data-dir ./data`。

## 源码职责

- [plugin.go](../../../plugin.go) 组装聊天命令、RPC 和 Agent 工具。
- [handler](../../../internal/handler/) 管理聊天入口。只有帮助处理器保存实例的字体状态，身份命令直接使用函数。
- [menu](../../../internal/menu/) 负责解析菜单选择，[render](../../../internal/render/) 负责制图。发送与文本回退由命令处理器负责。
- [tool](../../../internal/tool/) 维护共享操作契约，调用 Core 或 [store](../../../internal/store/)；[rpc](../../../internal/rpc/) 绑定同一组操作且保留原 SDK 上下文。商店校验、镜像取消和匹配不进入注册代码。

## 验证改动

```sh
go vet ./...
go test -race ./...
alonabot check .
alonabot test .
```

集成测试通过公开构造器、Core 和模拟 Adapter，不使用真实账号，但需要 loopback。CI 还检查格式、注释与 lint，发布流程另启用 race 并构建五个平台，均使用 `go.mod` 锁定的 SDK 和配套 CLI，见 [CI 配置](../../../.github/workflows/ci.yml)。更多见[编码规范](../../standards/zh-CN/README.md)与[发布指南](releasing.md)。
