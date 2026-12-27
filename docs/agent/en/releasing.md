# Release Builtin

See [development](development.md) for compatibility checks. With maintainer approval, update the component version, add notes in both `changelog/<version>/en-US.md` and `zh-CN.md`, and push the matching `v*` tag. The [release workflow](../../../.github/workflows/release.yml) builds the CLI from the SDK pinned in `go.mod` and invokes the [release script](../../../scripts/release.sh). Check the version, source, five target archives before release.

The workflow verifies all five targets and installs and activates the Linux amd64 archive in a temporary Core. Once checks pass and the draft is ready, `FlanChanXwO` approves publication in `release-approval`.
