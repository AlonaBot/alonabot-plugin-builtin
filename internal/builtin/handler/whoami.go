// Package handler 处理内置命令的输入与本地化回复，每个命令单独登记处理函数。
package handler

import (
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
)

// Whoami 回复触发者可复制的完整 UID 与用途说明，再列出适配器、实例、外部用户 ID 和权限；没有触发者时只回复提示。
func Whoami(c *sdk.CommandContext) error {
	user := c.User()
	if user == "" {
		return c.Reply(c.T("help.whoami.no_actor"))
	}
	adapterID, externalUserID, parseErr := message.ParseUID(user)

	var out identityBuilder
	out.writeField(c.T("whoami.label.uid"), user, true)
	out.writeLine(c.T("whoami.hint"))

	out.writeBlankLine()
	out.writeLine(c.T("whoami.details"))
	if parseErr == nil {
		out.writeField(c.T("identity.label.adapter"), adapterID, true)
	}
	if instance := c.Instance(); instance != "" {
		out.writeField(c.T("identity.label.instance"), instance, true)
	}
	if parseErr == nil {
		out.writeField(c.T("whoami.label.user_id"), externalUserID, true)
	}
	out.writeField(c.T("whoami.label.permissions"), actorPermissions(c), false)

	return replyIdentity(c, out.segment())
}

// actorPermissions 返回触发者权限的本地化描述，多项以 " / " 连接：先列管理员和会话管理员，
// 再列 Actor 携带的自定义权限（排序去重，跳过内置的 admin、chat_admin、user）；
// 没有以上任何一项时，持有 permission.User 返回普通用户，否则返回未知。
func actorPermissions(c *sdk.CommandContext) string {
	var labels []string
	if c.Has(permissionapi.Admin) {
		labels = append(labels, c.T("whoami.role.admin"))
	}
	if c.Has(permissionapi.ChatAdmin) {
		labels = append(labels, c.T("whoami.role.chat_admin"))
	}

	if event := c.Event(); event != nil && event.Actor != nil {
		var custom []string
		for _, permission := range event.Actor.Permissions {
			switch permission {
			case "admin", "chat_admin", "user":
			default:
				custom = append(custom, permission)
			}
		}
		slices.Sort(custom)
		labels = append(labels, slices.Compact(custom)...)
	}

	if len(labels) == 0 {
		if c.Has(permissionapi.User) {
			return c.T("whoami.role.user")
		}
		return c.T("sid.unknown")
	}
	return strings.Join(labels, " / ")
}
