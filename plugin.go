// Package builtin 提供官方内置插件的公开构造入口。
package builtin

import (
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	implementation "github.com/AlonaBot/alonabot-plugin-builtin/internal/builtin"
)

//go:embed plugin.yaml plugin_config_schema.json i18n assets/icons
var projectFiles embed.FS

// New 创建独立插件，绑定工程资源并登记内置命令与工具。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(projectFiles))
	implementation.Register(p)
	return p
}
