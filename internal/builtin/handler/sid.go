package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// SID 回复可直接复制的会话标识、用途说明与拆解明细。
func SID(c *sdk.CommandContext) error {
	chatKey := "sid.unknown"
	switch c.ChatType() {
	case message.ChatPrivate:
		chatKey = "sid.private"
	case message.ChatGroup:
		chatKey = "sid.group"
	case message.ChatChannel:
		chatKey = "sid.channel"
	}

	session := c.Session()
	adapterID, chatID, threadID, parseErr := message.ParseSID(session)

	var out identityBuilder
	out.writeField(c.T("sid.label.sid"), session, true)
	if parseErr == nil && threadID != "" {
		out.writeField(c.T("sid.label.chat_sid"), message.SID(adapterID, chatID, ""), true)
		out.writeLine(c.T("sid.hint.thread"))
	} else {
		out.writeLine(c.T("sid.hint"))
	}

	out.writeBlankLine()
	out.writeLine(c.T("sid.details"))
	if parseErr == nil {
		out.writeField(c.T("identity.label.adapter"), adapterID, true)
	}
	if instance := c.Instance(); instance != "" {
		out.writeField(c.T("identity.label.instance"), instance, true)
	}
	out.writeField(c.T("sid.label.chat_type"), c.T(chatKey), false)
	if parseErr == nil {
		out.writeField(c.T("sid.label.chat_id"), chatID, true)
		if threadID != "" {
			out.writeField(c.T("sid.label.thread_id"), threadID, true)
		}
	}
	return replyIdentity(c, out.segment())
}
