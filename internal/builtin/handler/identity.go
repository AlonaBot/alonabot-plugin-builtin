package handler

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

const (
	quoteOpen  = "「"
	quoteClose = "」"
	fieldGlue  = ": "
)

type identityBuilder struct {
	text     strings.Builder
	utf16Pos uint32
	entities []message.TextEntity
}

func (b *identityBuilder) writePlain(s string) {
	b.text.WriteString(s)
	b.utf16Pos += utf16Units(s)
}

func (b *identityBuilder) writeLine(s string) {
	if b.text.Len() > 0 {
		b.writePlain("\n")
	}
	b.writePlain(s)
}

func (b *identityBuilder) writeBlankLine() {
	if b.text.Len() > 0 {
		b.writePlain("\n")
	}
}

// writeField 写入 “label: 「value」”，copyable 为 true 时仅为纯值附加 EntityCode。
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

func (b *identityBuilder) segment() message.TextSegment {
	return message.TextSegment{Text: b.text.String(), Entities: b.entities}
}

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
	if _, err := c.Send(segment); err != nil {
		if len(segment.Entities) > 0 && errcode.Of(err) == errcode.Unsupported {
			return c.Reply(segment.Text)
		}
		return err
	}
	return nil
}
