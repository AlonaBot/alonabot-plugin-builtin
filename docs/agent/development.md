# 开发官方 Builtin 插件

在仓库根目录运行 `go build ./...`，即可编译纯 Go 图片帮助、身份命令与 Agent 工具。Go 版本由 [go.mod](../../go.mod) 指定，本机使用 asdf 管理。

## SDK 版本

`go.mod` 声明 SDK 最低版本，Dependabot 每天检查 Core 更新并创建升级 PR，直接运行 Go 命令即可下载依赖并构建。使用 Go 1.27 或更新版本构建的 `gopls`，旧版工具链构建的 `gopls` 会对 SDK 泛型方法误报 `method must have no type parameters`。依赖使用已批准的 `golang.org/x/image v0.48.0`，无需浏览器或额外运行时。

## 源码职责

| 入口 | 职责 |
| --- | --- |
| `plugin.go` | 绑定嵌入资源，依次登记聊天命令、JSON RPC 和 Agent 工具 |
| `internal/handler/root.go` | 登记 help、whoami、sid 和仅限 Core 管理员的 clear |
| `internal/handler/help/`、`internal/handler/identity/` | 处理帮助菜单、用户身份和会话身份 |
| `internal/rpc/rpc.go`、`internal/tool/tool.go` | 分别登记具名 RPC 和 Agent 工具，保留公开名称与权限 |
| `internal/menu/` | 按插件分组、匹配、参数提示及字体懒加载缓存 |
| `internal/render/` | 1080 px 宽度的 PNG，向量圆角卡片与 OpenType 文本排版 |
| `internal/tool/` | 工具绑定、共用载荷及 SDK 调用 |
| `internal/store/` | 读取并筛选远程组件商店索引 |
| `assets/fonts/` | OFL 字体文件及许可，随安装包原样分发 |
| `cmd/alonabot-plugin-builtin/main.go` | `embedded.New().Plugin(builtin.New()).Console().Run()` 终端运行入口 |
| `plugin_test.go` | 通过公开 `New()` 与 plugintest 驱动真实 Core 和测试 Adapter |

全部业务登记在一个根插件。字体解析后按插件实例缓存；每次渲染创建独立 `font.Face`。字体失败也缓存。包目录为空或资源缺失会记录一次英文 warn，并使用文本菜单。`render.ParseFonts` 接受调用方的字体字节，测试也可以直接传入字体；运行时由 `component.PackageDir(ctx)` 定位 `assets/fonts/`，字体随资源分发。

## 直接运行与嵌入

在仓库根目录运行：

```fish
go run ./cmd/alonabot-plugin-builtin
```

在终端输入 `/whoami` 或 `/help`，按 Ctrl-C 停止。Core 默认使用 `data/` 存放运行数据。宿主应用可导入 `github.com/AlonaBot/alonabot-plugin-builtin`，通过 `embedded.New().Plugin(builtin.New()).Start(ctx)` 启动，取消 context 后调用返回的 Core 的 `Wait()`。

`New()` 通过 `component.FromFS` 载入嵌入的 `plugin.yaml`、配置 Schema、`i18n/` 与 `assets/icons/`。普通 Go 构建与嵌入宿主不包含字体，帮助命令沿用文本回退。使用 `alonabot run .` 可开发调试图片菜单。`alonabot pack` 生成自己的组件进程入口并注入完整工程资源，CLI 注入优先，安装包保留原始字体。

## SDK 调用契约

帮助数据来自 `command.List(c)`，保留 Core 的准入、权限和本地化结果。图片通过 `media.Upload(c, bytes.NewReader(png), "image/png")` 上传，再发送 `message.Image(ref.Source())`。图片与身份富文本回复通过 `c.Send(content, send.Options{ReplyConfig: true})` 套用 Core 回复配置。SDK 0.6 中，省略选项的 `c.Send(content)` 会直接发送。渲染、上传或发送失败记录原因并回复同层文本。

SDK 当前提供的 HTTP 能力为入站路由。商店使用 `http.DefaultClient` 和继承父请求的 context，同时请求 GitHub Raw 与 jsDelivr，首个成功索引取消另一请求；两端均失败时保留全部错误。请求沿用调用期限。

四个 Agent 工具通过 `p.Tool(name).Description(text).Access(tool.AccessPublic).DefaultPolicy(tool.DefaultAllow).Effect(effect).Handle(fn)` 登记，使用 `*sdk.ToolContext`，声明公开访问、默认允许及 ReadOnly/Write 副作用。公开 JSON RPC 通过 `p.RPC(rpc.JSON[In, Out]("/<名称>")).Handle(fn)` 登记，使用 `*sdk.RPCContext`。组件列表和安装在两类入口均声明 `permission.Admin`，Core 根据原消息 Actor 执行权限检查。组件安装保留部分结果、affected 和完整错误。

JSON 输入输出必须是包级具名非泛型类型。schema ID 来自完整包路径与类型名；RPC 请求与响应同时校验 ID 和版本，同形结构体也各有身份。Agent 通过 `tool.Invoke` 调用工具，由 Core 派发到独立工具路由。使用与 SDK 配套的 `alonabot` CLI 生成构建所需资源。开始新对话的命令归官方 Agent。

## 验证改动

仓库根的 [`.pre-commit-config.yaml`](../../.pre-commit-config.yaml) 在提交时对暂存的 Go 文件运行 `gofmt -w` 与 Core 的[注释检查](https://github.com/AlonaBot/AlonaBot/blob/main/scripts/commentcheck/main.go)（`-fix` 自动补正 step 注释的空行，并报告编号与文档注释写法的问题），再运行 `golangci-lint run`。安装 [pre-commit](https://pre-commit.com/) 与 golangci-lint 后在仓库根执行一次 `pre-commit install`；钩子修改了文件时提交会中止，检查改动后重新暂存并提交。CI 运行同样的检查。

```fish
gofmt -w plugin.go plugin_test.go internal cmd
gofmt -l .
go build ./...
go vet ./...
golangci-lint run
go test ./...
go test -race ./...
alonabot check .
alonabot test .
```

集成测试通过 `plugintest.New(t).Plugin(p).Config(p, config).Start()` 启动，验证 `/whoami`、私聊与群聊 `/sid`、三级菜单、序号与名称匹配、歧义与未命中、图片发送失败的文本回退，以及通过真实工具调用链执行 `commands_list`。测试 Adapter 替代外部平台，保留真实 Core 与 SDK。沙箱禁止监听 loopback 端口时，记录原始错误，由具备端口权限的本机环境复测。

本地渲染测试位于已忽略的 `internal/render/render_local_test.go`，读取真实字体，生成浅色与深色的一级、二级、三级共六张 PNG，检查宽度 1080 px、字符换行和省略号。仅运行该测试：

```fish
go test ./internal/render -run TestRenderMenusLocal -v
```

图片位于 `tmp/render/{light,dark}-{index,detail,command}.png`，人工检查文字、边框和卡片布局。本地商店测试使用内存 HTTP Transport 验证双源竞速取消、过滤、无效输入和双源失败，运行 `go test ./internal/store`。本地测试使用 `*_local_test.go`，只保留真实入口集成测试作为提交内容。

CI 使用五平台 pure-Go 构建。手动执行：

```fish
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64
    set -l parts (string split / $target)
    env GOOS=$parts[1] GOARCH=$parts[2] CGO_ENABLED=0 go build ./...
end
```

维护文档只保留中文；面向用户的双语 README 和词典随行为改动同步更新。依赖与字体例外见[编码规范末尾](coding-standards.md#本插件的约定)，贡献流程见[贡献指南](../../CONTRIBUTING.zh-CN.md)。

## SDK 与质量门禁

CI 与发布先执行 `go get github.com/AlonaBot/AlonaBot@latest`，后续使用同一 SDK 和对应 CLI。代码检查包括格式、注释检查、vet、lint、竞态测试、五平台构建及组件声明与离线加载。既有 Dependabot 继续维护依赖更新。

本仓 PR 元数据和标签工作流沿用仓库允许的 `pull_request_target` 事件；校验器从受信 base 读取，PR 内容只作为数据，工作流保持与贡献代码隔离。
