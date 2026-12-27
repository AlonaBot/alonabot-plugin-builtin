package identity

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/reply"
)

// SID 以标准 Markdown 卡片回复可直接复制的会话标识、用途说明与拆解明细。
//
// 参数：
//   - c：提供当前会话及事件来源的命令上下文。
//
// 返回值：成功时返回 nil，否则返回 SID 解析或发送错误。
func SID(c *sdk.CommandContext) error {
	// 1. 从可信会话解析目标并选取本地化的类型标签。
	session := c.Session()
	instance, chatType, chatID, threadID, err := message.ParseSID(session)
	if err != nil {
		return err
	}

	chatKey := "sid.unknown"
	switch chatType {
	case message.ChatPrivate:
		chatKey = "sid.private"
	case message.ChatGroup:
		chatKey = "sid.group"
	case message.ChatChannel:
		chatKey = "sid.channel"
	}

	// 2. 输出可复制的会话标识、群聊标识和事件来源明细。
	var out card
	out.heading(c.T("sid.title"))
	out.field(c, c.T("sid.label.sid"), session, true)
	if threadID != "" {
		out.field(c, c.T("sid.label.chat_sid"), message.SID(instance, chatType, chatID, ""), true)
		out.quote(c.T("sid.hint.thread"))
	} else {
		out.quote(c.T("sid.hint"))
	}

	out.heading(c.T("sid.details"))
	out.field(c, c.T("identity.label.adapter"), c.Event().AdapterID, true)
	out.field(c, c.T("identity.label.instance"), instance, true)
	out.field(c, c.T("sid.label.chat_type"), c.T(chatKey), false)
	out.field(c, c.T("sid.label.chat_id"), chatID, true)
	if threadID != "" {
		out.field(c, c.T("sid.label.thread_id"), threadID, true)
	}
	return reply.Markdown(c, out.markdown())
}
