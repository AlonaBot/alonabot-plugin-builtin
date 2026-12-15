# 发布 Builtin

试运行及兼容性验证见[开发指南](development.md)。获得维护者批准后修改组件版本，准备 `changelog/<版本>/en-US.md` 与 `zh-CN.md`，并推送对应 `v*` 标签。[发布流程](../../../.github/workflows/release.yml)使用 `go.mod` 锁定的 SDK 构建 CLI，调用[发布脚本](../../../scripts/release.sh)打包发布归档。检查版本、源仓库、五目标归档以及其中的许可证，再发布。
