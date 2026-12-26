// Package component 处理 Core 管理员在聊天里安装和更新组件的命令。
//
// 下载和重启可能超过事件处理期限，命令在延续调用中先回复进度，再回复结果。
package component

import (
	"errors"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/packages"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/menu"
)

// builtinID 标识本插件；命令由本插件执行，因此不能用它更新本插件。
const builtinID = "alonabot-plugin-builtin-official"

// UpdateArguments 接收可含空格的组件名称、ID 或序号。
type UpdateArguments struct {
	Component string `arg:"component,raw"`
}

// Install 从 GitHub 仓库安装组件，并说明是否还需在 WebUI 启用。
//
// 参数：
//   - c：提供管理员身份、翻译和回复通道。
//   - source：owner/repo 格式的 GitHub 仓库。
//
// 返回值：成功回复时返回 nil，否则返回安装或发送错误。
func Install(c *sdk.ContinuationContext, source string) error {
	if err := c.Reply(c.T("plugin.installing", "source", source)); err != nil {
		return err
	}
	installed, affected, err := packages.Install(c, source)
	if errcode.Of(err) == errcode.AlreadyExists {
		return c.Reply(c.T("plugin.already_installed", "source", source))
	}
	if err != nil {
		return replyFailure(c, "plugin.install_failed", source, affected, err)
	}
	key := "plugin.installed"
	if !installed.Enabled {
		key = "plugin.installed_disabled"
	}
	return c.Reply(c.T(key, "name", installed.Name, "version", installed.Version))
}

// Update 按名称、ID 或序号选出一个已安装组件，并更新到最新发布。
//
// 参数：
//   - c：提供管理员身份、翻译和回复通道。
//   - arguments：组件选择器；有多个匹配时回复候选，不更新。
//
// 返回值：成功回复时返回 nil，否则返回查询、更新或发送错误。
func Update(c *sdk.ContinuationContext, arguments UpdateArguments) error {
	// 1. 只在唯一匹配时继续，避免更新到别的组件。
	installed, err := packages.List(c)
	if err != nil {
		return err
	}
	names := make([][]string, len(installed))
	for i, entry := range installed {
		names[i] = []string{entry.ID, entry.Name}
	}
	matches := menu.Match(arguments.Component, names)
	if len(matches) == 0 {
		return c.Reply(c.T("help.not_found", "query", arguments.Component))
	}
	if len(matches) > 1 {
		lines := []string{c.T("help.ambiguous", "query", arguments.Component)}
		for _, i := range matches {
			lines = append(lines, fmt.Sprintf("%d. %s (%s)", i+1, installed[i].Name, installed[i].ID))
		}
		return c.Reply(strings.Join(lines, "\n"))
	}
	current := installed[matches[0]]
	if current.ID == builtinID {
		return c.Reply(c.T("plugin.update_self", "name", current.Name))
	}

	// 2. 更新并比较版本；版本不变表示已是最新。
	if err := c.Reply(c.T("plugin.updating", "name", current.Name)); err != nil {
		return err
	}
	updated, affected, err := packages.Update(c, current.ID)
	if err != nil {
		return replyFailure(c, "plugin.update_failed", current.Name, affected, err)
	}
	if updated.Version == current.Version {
		return c.Reply(c.T("plugin.up_to_date", "name", current.Name, "version", current.Version))
	}
	return c.Reply(c.T("plugin.updated", "name", updated.Name, "from", current.Version, "to", updated.Version))
}

// replyFailure 回复失败原因与受影响的组件，并返回原始错误供日志记录。
func replyFailure(c *sdk.ContinuationContext, key, name string, affected []string, err error) error {
	reason := err.Error()
	if code := errcode.Of(err); code != 0 {
		reason = strings.ReplaceAll(reason, code.String()+": ", "")
	}
	text := c.T(key, "name", name, "reason", reason)
	if len(affected) > 0 {
		text += "\n" + c.T("plugin.affected", "components", strings.Join(affected, ", "))
	}
	return errors.Join(err, c.Reply(text))
}
