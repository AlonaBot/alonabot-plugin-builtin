// Package identity 从命令上下文生成可复制的用户与会话标识，并处理富文本降级。
package identity

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

const (
	quoteOpen  = "「"
	quoteClose = "」"
	fieldGlue  = ": "
)

// identityBuilder 逐行拼接 /sid 与 /whoami 的回复文本，并为可复制的值记录行内代码实体；零值可直接使用。
type identityBuilder struct {
	text     strings.Builder
	utf16Pos uint32               // text 当前的 UTF-16 码元长度，即下一个实体的起始偏移
	entities []message.TextEntity // 只含 writeField 为可复制值记录的 EntityCode，偏移相对整段 text
}

// writePlain 追加 s 并同步推进 utf16Pos，不记录实体；所有写入都经过它，以保持偏移与文本一致。
func (b *identityBuilder) writePlain(s string) {
	b.text.WriteString(s)
	b.utf16Pos += utf16Units(s)
}

// writeLine 在已有内容后换行再写入 s，不记录实体。
func (b *identityBuilder) writeLine(s string) {
	if b.text.Len() > 0 {
		b.writePlain("\n")
	}
	b.writePlain(s)
}

// writeBlankLine 在已有内容后只写入一个换行，与随后 writeLine 或 writeField 自带的换行合成一个空行；文本为空时不写入。
func (b *identityBuilder) writeBlankLine() {
	if b.text.Len() > 0 {
		b.writePlain("\n")
	}
}

// writeField 在已有内容后换行，再写入 “label: 「value」”；copyable 为 true 且 value 非空时，只为 value 本身（不含括号）附加 EntityCode。
func (b *identityBuilder) writeField(label, value string, copyable bool) {
	if b.text.Len() > 0 {
		b.writePlain("\n")
	}
	b.writePlain(label)
	b.writePlain(fieldGlue)
	b.writePlain(quoteOpen)

	start := b.utf16Pos
	b.writePlain(value)
	length := b.utf16Pos - start
	if copyable && length > 0 {
		b.entities = append(b.entities, message.TextEntity{
			Type:        message.EntityCode,
			OffsetUTF16: start,
			LengthUTF16: length,
		})
	}

	b.writePlain(quoteClose)
}

// segment 返回已写入的文本及其实体；没有可复制值时 Entities 为 nil。
func (b *identityBuilder) segment() message.TextSegment {
	return message.TextSegment{Text: b.text.String(), Entities: b.entities}
}

// utf16Units 返回 s 的 UTF-16 码元数：协议 TextEntity 的偏移和长度按 UTF-16 码元计（见 Core 的 message.proto），
// 不能直接用 Go 字符串的 UTF-8 字节下标；BMP 以外的字符占两个码元。
func utf16Units(s string) uint32 {
	var total uint32
	for _, r := range s {
		if r > 0xFFFF {
			total += 2
		} else {
			total++
		}
	}
	return total
}

// replyIdentity 优先发送带行内代码实体的文本，目标适配器不支持富文本时回退纯文本。
func replyIdentity(c *sdk.CommandContext, segment message.TextSegment) error {
	if _, err := c.Send(segment, send.Options{ReplyConfig: true}); err != nil {
		if len(segment.Entities) > 0 && errcode.Of(err) == errcode.Unsupported {
			return c.Reply(segment.Text)
		}
		return err
	}

	return nil
}
