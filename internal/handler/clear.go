package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/history"
)

// clearHistory 让 Core 从当前调用确定清除目标，立即删除长期消息归档。
func clearHistory(c *sdk.CommandContext) error {
	return replyClearResult(c, history.ClearCurrent(c))
}

// replyClearResult 按清除结果回复本地化提示，失败时保留 SDK 错误摘要。
func replyClearResult(c *sdk.CommandContext, err error) error {
	if err == nil {
		return c.Reply(c.T("clear.success"))
	}
	return c.Reply(c.T("clear.failed", "error", err.Error()))
}
