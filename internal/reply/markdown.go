// Package reply 提供官方内置插件统一的 Markdown 回复与安全转义辅助函数。
package reply

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

// Markdown 以通用 Markdown 回复当前命令，启用会话回复配置；在旧版 Core 或显式拒绝富文本的适配器上回退纯文本。
func Markdown(c *sdk.CommandContext, content string) error {
	md := message.Markdown(content)
	if _, err := c.Send(md, send.Options{ReplyConfig: true}); err != nil {
		if errcode.Of(err) == errcode.Unsupported {
			_, err = c.Send(md.PlainText(), send.Options{ReplyConfig: true})
		}
		return err
	}
	return nil
}

// InlineCode 将动态标识或命令片段安全包裹为 CommonMark 行内代码，防止反引号或换行破坏语法。
func InlineCode(text string) string {
	clean := strings.ReplaceAll(strings.ReplaceAll(text, "\r", " "), "\n", " ")
	longest, current := 0, 0
	for _, r := range clean {
		if r == '`' {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(clean, "`") || strings.HasSuffix(clean, "`") || (strings.HasPrefix(clean, " ") && strings.HasSuffix(clean, " ") && strings.TrimSpace(clean) != "") {
		return fence + " " + clean + " " + fence
	}
	return fence + clean + fence
}

// Escape 转义动态普通文本中的 CommonMark 行内控制字符，并压平换行以避免破坏标题或列表项结构。
func Escape(text string) string {
	clean := strings.ReplaceAll(strings.ReplaceAll(text, "\r", " "), "\n", " ")
	var out strings.Builder
	out.Grow(len(clean))
	for _, r := range clean {
		if strings.ContainsRune("\\`*_[]<>~", r) {
			out.WriteByte('\\')
		}
		out.WriteRune(r)
	}
	return out.String()
}
