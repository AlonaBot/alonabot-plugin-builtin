# 发布 Builtin

试运行及兼容性验证见[开发指南](development.md)。获得维护者批准后修改组件版本，准备 `changelog/<版本>/en-US.md` 与 `zh-CN.md`，并推送对应 `v*` 标签。[发布流程](../../../.github/workflows/release.yml)使用 `go.mod` 锁定的 SDK 构建 CLI，调用[发布脚本](../../../scripts/release.sh)打包发布归档。检查版本、源仓库、五目标归档，再发布。

工作流核对五个平台的归档，在临时 Core 中安装并启用 Linux amd64 包。完整检查通过且草稿就绪后，由 `FlanChanXwO` 在 `release-approval` 批准公开发行。
