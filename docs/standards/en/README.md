# Builtin coding standards

Follow the [Core standards](https://github.com/AlonaBot/AlonaBot/blob/main/docs/standards/README.md). This page records Builtin-specific rules.

- Keep the role-based root entry file `plugin.go` (`package builtin`). Register the small command set directly, and keep flat domain packages (`handler`, `menu`, `render`, `tool`, `rpc`, `store`) directly under `internal/` without a component-named wrapper layer.
- Preserve Tool/RPC permissions and the SDK call context. Keep named RPC types in their original package: the package path and name determine schema identity.
- Write Go doc in Simplified Chinese, explain non-obvious workflow steps, and write English runtime errors and logs. Do not log credentials or whole inputs.
- Follow [development verification](../../development/en/README.md), use test adapters for external platforms, and leave local-only tests out of the PR.
