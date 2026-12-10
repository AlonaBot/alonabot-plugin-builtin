package identity

import (
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	permissionapi "github.com/AlonaBot/AlonaBot/sdk/permission"
)

// Whoami 回复触发者可复制的完整 UID 与用途说明，再列出适配器、实例、外部用户 ID 和权限；没有触发者时只回复提示。
//
// 参数：
//   - c：提供当前触发者、适配器及权限的命令上下文。
//
// 返回值：回复成功时返回 nil，否则返回发送错误。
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

// actorPermissions 按管理员、会话管理员、自定义权限的顺序返回权限说明，项间以 " / " 连接。
// 自定义权限跳过内置权限名后排序去重；没有这些权限时，普通用户返回本地化用户说明，其余返回未知。
func actorPermissions(c *sdk.CommandContext) string {
	// 1. 按固定顺序追加本地化的内置管理权限。
	var labels []string
	if c.Has(permissionapi.Admin) {
		labels = append(labels, c.T("whoami.role.admin"))
	}
	if c.Has(permissionapi.ChatAdmin) {
		labels = append(labels, c.T("whoami.role.chat_admin"))
	}

	// 2. 从触发者权限中筛出自定义名称，排序去重后追加。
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

	// 3. 列表为空时返回普通用户或未知说明，否则连接全部权限。
	if len(labels) == 0 {
		if c.Has(permissionapi.User) {
			return c.T("whoami.role.user")
		}

		return c.T("sid.unknown")
	}

	return strings.Join(labels, " / ")
}
