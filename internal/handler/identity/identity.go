// Package identity 从命令上下文生成标准 Markdown 格式的用户与会话标识卡片。
package identity

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/reply"
)

// card 顺序拼接身份与会话卡片的标题、键值项与提示引用。
type card struct {
	blocks []string
	items  []string
}

// flush 将尚未落盘的列表项合为一个列表段落。
func (b *card) flush() {
	if len(b.items) == 0 {
		return
	}
	b.blocks = append(b.blocks, strings.Join(b.items, "\n"))
	b.items = nil
}

// heading 追加粗体小节标题段落。
func (b *card) heading(title string) {
	b.flush()
	b.blocks = append(b.blocks, "**"+reply.Escape(title)+"**")
}

// field 追加一条带加粗标签的列表字段；copyable 为 true 且 value 非空时使用行内代码包裹。
func (b *card) field(c *sdk.CommandContext, label, value string, copyable bool) {
	formatted := reply.Escape(value)
	if copyable && value != "" {
		formatted = reply.InlineCode(value)
	}
	b.items = append(b.items, "- "+c.T("help.field", "label", "**"+reply.Escape(label)+"**", "value", formatted))
}

// quote 追加一条引用提示段落。
func (b *card) quote(text string) {
	b.flush()
	b.blocks = append(b.blocks, "> "+reply.Escape(text))
}

// markdown 输出完整的 CommonMark 卡片正文。
func (b *card) markdown() string {
	b.flush()
	return strings.Join(b.blocks, "\n\n")
}
