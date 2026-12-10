# Develop the official Builtin plugin

[简体中文](development.zh-CN.md)

Run `go build ./...` from the repository root to compile the pure Go image menu, identity commands and Agent tools. Use the Go version declared in [go.mod](../go.mod), managed locally by asdf.

## SDK version

`go.mod` declares the minimum SDK version. Dependabot checks for Core updates daily and opens upgrade PRs. Run Go commands directly to download dependencies and build. Use `gopls` built with Go 1.27 or later. Builds made with older Go toolchains incorrectly report `method must have no type parameters` for generic SDK methods. The approved `golang.org/x/image v0.48.0` dependency provides drawing support without a browser or extra runtime.

## Source ownership

| Entry | Responsibility |
| --- | --- |
| `plugin.go` | Bind embedded resources and register commands, JSON RPCs, then Agent tools |
| `internal/handler/routes.go` | Register the menu command table in declaration order |
| `internal/handler/help/`, `internal/handler/identity/` | Handle the help menu, user identity and session identity |
| `internal/rpc/rpc.go`, `internal/tool/tool.go` | Register typed RPCs and Agent tools separately; preserve their public names and permissions |
| `internal/menu/` | Grouping, matching, parameter hints and lazy font caching |
| `internal/render/` | 1080 px PNGs, vector rounded cards and OpenType text layout |
| `internal/tool/` | Tool bindings, shared payloads and SDK calls |
| `internal/store/` | Read and filter the remote component store index |
| `assets/fonts/` | OFL fonts and license, copied into the installation package |
| `cmd/alonabot-plugin-builtin/main.go` | `embedded.New().Plugin(builtin.New()).Console().Run()` console entry |
| `plugin_test.go` | Real Core and test Adapter through public `New()` and plugintest |

All business routes use one root plugin. Parsed fonts are cached per plugin instance; each render owns its `font.Face` values. Failed loads are cached as well. A missing package directory or font logs one English warning and uses text menus. `render.ParseFonts` accepts caller-provided font bytes for direct tests. Runtime loading resolves `assets/fonts/` through `component.PackageDir(ctx)`; font files ship as resources.

## Run directly and embed in a host

From the repository root, run:

```fish
go run ./cmd/alonabot-plugin-builtin
```

Enter `/whoami` or `/help` in the terminal and press Ctrl-C to stop. Core stores runtime data in `data/` by default. Host applications can import `github.com/AlonaBot/alonabot-plugin-builtin` and start with `embedded.New().Plugin(builtin.New()).Start(ctx)`. Cancel the context and call `Wait()` on the returned Core to stop.

`New()` loads the embedded `plugin.yaml`, configuration schema, `i18n/` and `assets/icons/` through `component.FromFS`. Plain Go builds and embedded hosts omit fonts, so help uses the existing text fallback. Use `alonabot run .` to develop image menus. `alonabot pack` generates its own component process entry and injects the full project resources. CLI-injected resources take precedence, and installed packages retain the original fonts.

## SDK contracts

Help uses `command.List(c)` with Core admission, permission filtering and localization. Upload PNGs with `media.Upload(c, bytes.NewReader(png), "image/png")`, then send `message.Image(ref.Source())`. Image menus and rich identity replies apply Core reply settings with `c.Send(content, send.Options{ReplyConfig: true})`. In SDK 0.6, `c.Send(content)` delivers content directly by default. Rendering, upload or delivery errors log the cause and produce the same menu level as text.

The SDK currently exposes inbound HTTP routes. Store requests use `http.DefaultClient` and the parent's context, race GitHub Raw against jsDelivr, and cancel the other request when the first valid index arrives. If both fail, all errors are retained. Requests inherit the call deadline.

Register the four Agent tools with `p.Tool(name).Description(text).Access(tool.AccessPublic).DefaultPolicy(tool.DefaultAllow).Effect(effect).Handle(fn)`, with `*sdk.ToolContext`, public access, a default allow policy and ReadOnly/Write effects. Register public JSON RPCs with `p.RPC(rpc.JSON[In, Out]("/<name>")).Handle(fn)`, with `*sdk.RPCContext`. Both entry points for component listing and installation require `permission.Admin`. Core checks the original message actor. Installation preserves partial results, affected components and the full error.

JSON inputs and outputs must be package-level named, non-generic types. Schema IDs include the full package path and type name. RPC requests and responses check IDs and versions. Structurally identical types still have separate identities. Agents call tools with `tool.Invoke`, and Core dispatches calls to dedicated tool routes. Use the `alonabot` CLI that matches the SDK to generate build resources. The official Agent owns new-conversation commands.

## Verify changes

The root [`.pre-commit-config.yaml`](../.pre-commit-config.yaml) runs `gofmt -w` and Core's [comment check](https://github.com/AlonaBot/AlonaBot/blob/main/scripts/commentcheck/main.go) on staged Go files at commit time (`-fix` corrects blank lines around step comments and reports numbering and doc-comment wording problems), then `golangci-lint run`. After installing [pre-commit](https://pre-commit.com/) and golangci-lint, run `pre-commit install` once in the repository root. When a hook modifies files the commit stops; review the changes, stage them and commit again. CI runs the same checks.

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

Integration tests start with `plugintest.New(t).Plugin(p).Config(p, config).Start()` and cover `/whoami`, private/group `/sid`, all three menu levels, numeric/name matching, ambiguous and missing matches, text fallback after image rejection, and `commands_list` through the real tool invocation chain. The test Adapter replaces the external platform while Core and SDK remain real. If sandbox permissions prohibit loopback listeners, record the exact error and rerun on a local machine with port access.

The ignored `internal/render/render_local_test.go` loads real fonts and generates six PNGs: light/dark overview, plugin and command menus. It checks 1080 px width, character wrapping and ellipsis. Run it alone with:

```fish
go test ./internal/render -run TestRenderMenusLocal -v
```

Inspect `tmp/render/{light,dark}-{index,detail,command}.png` for text, borders and layout. Local store tests use an in-memory HTTP Transport to verify mirror cancellation, filtering, invalid input and dual failures; run `go test ./internal/store`. Local tests use `*_local_test.go`; only integration tests through real entry points are intended for submission.

CI builds pure Go for five platforms. To run these builds manually:

```fish
for target in linux/amd64 linux/arm64 windows/amd64 darwin/amd64 darwin/arm64
    set -l parts (string split / $target)
    env GOOS=$parts[1] GOARCH=$parts[2] CGO_ENABLED=0 go build ./...
end
```

Keep bilingual documentation and catalogs synchronized. See the [repository differences](coding-standards.md#repository-differences) for drawing/font exceptions and the [contribution guide](../CONTRIBUTING.md).
