# Develop Builtin

Use the Go version in [go.mod](../../../go.mod). To try the console locally:

```sh
alonabot build ./cmd/alonabot-plugin-builtin --out bin
./bin/alonabot-plugin-builtin
```

Send `/whoami` or `/help`, then stop with Ctrl-C. Library mode can show text when packaged fonts are unavailable. With a matching SDK CLI, use `alonabot run . --data-dir ./data` to exercise the packaged resources.

## Responsibilities

- [plugin.go](../../../plugin.go) assembles the command handlers, RPC routes, and Agent tools.
- [handler](../../../internal/handler/) owns chat entry points. Help alone holds instance-local font state; identity entry points are functions.
- [menu](../../../internal/menu/) resolves menu choices and [render](../../../internal/render/) builds images. The command handler owns delivery and fallback.
- [tool](../../../internal/tool/) owns shared operation contracts and delegates to Core or [store](../../../internal/store/); [rpc](../../../internal/rpc/) binds the same operations without replacing SDK context. Store input checks, mirror cancellation, and filtering stay out of registration code.

## Check changes

```sh
go vet ./...
go test -race ./...
alonabot check .
alonabot test .
```

The integration test goes through the public constructor, Core, and a mock adapter. It needs loopback, not a real chat account. CI also checks formatting, comments, and lint; the release workflow adds race detection and five-target builds. Both use the SDK and matching CLI pinned in `go.mod`; see [CI configuration](../../../.github/workflows/ci.yml). See [standards](../../standards/en/README.md) and [releasing](releasing.md).
