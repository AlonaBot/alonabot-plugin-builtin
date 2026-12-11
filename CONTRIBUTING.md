# Contribute to the Builtin plugin

English · [简体中文](CONTRIBUTING.zh-CN.md)

## Start a change

Start from the latest `main` in a separate worktree. For larger behavior or data changes, open an issue with the use case and expected result. Explain the need and alternatives before asking the maintainer to approve a new dependency.

See [Development](docs/agent/development.md) for tools and verification, and [Coding standards](docs/agent/coding-standards.md) for code and test conventions. Maintainer docs use Simplified Chinese. Preserve other contributors' work.

## Submit a PR

Commit messages, PR titles, and final squash messages follow the [Core contribution rules](https://github.com/AlonaBot/AlonaBot/blob/main/CONTRIBUTING.md).

1. Use `type(scope): 中文摘要`, for example `fix(config): 修复配置读取`. Use a Conventional Commits type supported by Core. Name the actual module with lowercase English letters or digits, optionally joined by hyphens. Describe the technical change in Simplified Chinese and omit task numbers, model names, and tool attribution.
2. For breaking changes, use `type(scope)!: 中文摘要` and a separate, non-empty `BREAKING CHANGE: impact and migration` line in the commit body, the PR compatibility section, and the final squash body.
3. Target `main` and complete the [PR template](.github/PULL_REQUEST_TEMPLATE.md) with reasons, actual verification, compatibility, risks, and confirmations. State added committed test lines and local uncommitted test results. Link issues with `Closes #number`.
4. [PR metadata](.github/workflows/pr-metadata.yml) validates the title, body, and every commit added relative to the base. It reads the trusted base and treats PR content and head Git objects only as data. Maintainers verify that confirmations match the changes.
5. Validate the final squash message with `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <message-file>`. Merging to `main` requires current-head checks, an up-to-date branch, and resolved discussions. Squash is the only merge method, and protection also applies to administrators.

Run `git config --local core.hooksPath scripts/hooks` at the repository root to enable commit message validation for this repository and its linked worktrees. Dependabot continues daily SDK updates; its commits and PRs follow the same rules.

## Report an issue

Include the plugin version, Core version, OS, and steps to reproduce. Redact logs and configuration. Use [private reporting](https://github.com/AlonaBot/AlonaBot/security/advisories/new) for AlonaBot security issues.

Use the plugin standards for directory, naming and testing conventions; keep repository-specific decisions in that document. See [releasing (Chinese)](docs/agent/releasing.md) for maintainer steps. Contributions are provided under the [MIT License](LICENSE); retain third-party notices where required.
