package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/history"
)

// clearHistory 让 Core 从当前调用确定清除目标，立即删除长期消息归档，并以本地化提示回复结果；失败时附带 SDK 错误摘要。
func clearHistory(c *sdk.CommandContext) error {
	if err := history.ClearCurrent(c); err != nil {
		return c.Reply(c.T("clear.failed", "error", err.Error()))
	}
	return c.Reply(c.T("clear.success"))
}
