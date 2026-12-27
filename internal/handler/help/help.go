// Package help 按当前会话的可用命令绘制帮助菜单，图片无法交付时回复同级 Markdown 文本。
package help

import (
	"bytes"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/command"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/menu"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/render"
	"github.com/AlonaBot/alonabot-plugin-builtin/internal/reply"
)

// Handler 为一个插件实例处理 /help；字体的首次加载结果不会跨实例共享。
type Handler struct {
	fonts menu.FontCache
}

// New 创建帮助菜单处理器，不预加载字体。
//
// 返回值：在首次收到帮助命令时加载字体的处理器。
func New() *Handler { return &Handler{} }

// Arguments 保留两级可选选择器，Core 负责命令参数解析。
type Arguments struct {
	Plugin  *string `arg:"plugin"`
	Command *string `arg:"command"`
}

// Show 查询当前会话可用命令，选择菜单层级并在图片链路失败时回复同层 Markdown 文本。
//
// 参数：
//   - c：提供当前会话的配置、命令目录、翻译和回复通道。
//   - arguments：依次选择插件与命令；省略时显示上一级菜单。
//
// 返回值：成功回复时返回 nil，否则返回目录查询或最终发送错误。
func (h *Handler) Show(c *sdk.CommandContext, arguments Arguments) error {
	// 1. 只使用 Core 已完成会话准入、权限筛选和本地化的命令。
	dark := c.Config().Bool("dark")
	entries, err := command.List(c)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return reply.Markdown(c, c.T("help.empty"))
	}
	plugins := menu.Group(entries)
	var markdownText string
	var draw func(*render.Fonts, render.Theme) ([]byte, error)
	if arguments.Plugin == nil {
		data := render.IndexContent{Title: c.T("help.title"), Subtitle: c.T("help.index_hint")}
		items := make([]string, 0, len(plugins))
		for i, p := range plugins {
			countLabel := c.T("help.count", "count", strconv.Itoa(len(p.Commands)))
			data.Plugins = append(data.Plugins, render.PluginCard{Name: p.Name, Description: p.Description, Count: countLabel})
			items = append(items, fmt.Sprintf("%d. %s", i+1, helpLine(c, "**"+reply.Escape(p.Name)+"**", reply.Escape(p.Description))))
		}
		markdownText = strings.Join([]string{
			"**" + reply.Escape(data.Title) + "**",
			"> " + c.T("help.index_hint_md"),
			strings.Join(items, "\n"),
		}, "\n\n")
		draw = func(f *render.Fonts, t render.Theme) ([]byte, error) { return render.Index(f, t, data) }
	} else {
		keys := make([][]string, len(plugins))
		labels := make([]string, len(plugins))
		for i, p := range plugins {
			keys[i] = []string{p.ID, p.Name}
			labels[i] = "**" + reply.Escape(p.Name) + "** (" + reply.InlineCode(p.ID) + ")"
		}
		matches := menu.Match(*arguments.Plugin, keys)
		if len(matches) != 1 {
			return helpMatches(c, *arguments.Plugin, matches, labels)
		}
		plugin := plugins[matches[0]]
		if arguments.Command == nil {
			indexText := strconv.Itoa(matches[0] + 1)
			data := render.DetailContent{Title: plugin.Name, Description: plugin.Description, Subtitle: c.T("help.detail_hint", "plugin", indexText)}
			items := make([]string, 0, len(plugin.Commands))
			for i, entry := range plugin.Commands {
				aliases := menu.Aliases(entry)
				aliasText := ""
				aliasMarkdown := ""
				if len(aliases) > 0 {
					aliasText = c.T("help.aliases", "aliases", strings.Join(aliases, ", "))
					aliasMarkdown = c.T("help.aliases", "aliases", joinInlineCodes(aliases))
				}
				data.Commands = append(data.Commands, render.CommandRow{Usage: menu.Usage(entry), Aliases: aliasText, Description: entry.Description})
				line := fmt.Sprintf("%d. %s", i+1, helpLine(c, reply.InlineCode(menu.Usage(entry)), reply.Escape(entry.Description)))
				if aliasMarkdown != "" {
					line += "\n   " + aliasMarkdown
				}
				items = append(items, line)
			}
			blocks := []string{"**" + reply.Escape(plugin.Name) + "**"}
			if plugin.Description != "" {
				blocks = append(blocks, reply.Escape(plugin.Description))
			}
			blocks = append(blocks, "> "+c.T("help.detail_hint_md", "plugin", indexText), strings.Join(items, "\n"))
			markdownText = strings.Join(blocks, "\n\n")
			draw = func(f *render.Fonts, t render.Theme) ([]byte, error) { return render.Detail(f, t, data) }
		} else {
			keys := make([][]string, len(plugin.Commands))
			labels := make([]string, len(plugin.Commands))
			for i, entry := range plugin.Commands {
				paths := append([]string{menu.Path(entry.Path)}, menu.Aliases(entry)...)
				for _, path := range paths {
					keys[i] = append(keys[i], path, strings.TrimPrefix(path, "/"))
				}
				labels[i] = helpLine(c, reply.InlineCode(menu.Path(entry.Path)), reply.Escape(entry.Description))
			}
			matches := menu.Match(*arguments.Command, keys)
			if len(matches) != 1 {
				return helpMatches(c, *arguments.Command, matches, labels)
			}
			entry := plugin.Commands[matches[0]]
			aliasList := menu.Aliases(entry)
			aliases := strings.Join(aliasList, ", ")
			aliasesMarkdown := joinInlineCodes(aliasList)
			if aliases == "" {
				aliases = c.T("help.none")
				aliasesMarkdown = reply.Escape(aliases)
			}
			description := entry.Description
			if description == "" {
				description = c.T("help.no_description")
			}
			data := render.CommandContent{
				Title: menu.Path(entry.Path), Usage: menu.Usage(entry), Aliases: aliases, Description: description, Plugin: plugin.Name + " (" + plugin.ID + ")",
				UsageLabel: c.T("help.usage_label"), AliasesLabel: c.T("help.aliases_label"), DescriptionLabel: c.T("help.description_label"), PluginLabel: c.T("help.plugin_label"),
			}
			fields := []string{
				"- " + c.T("help.field", "label", "**"+reply.Escape(data.UsageLabel)+"**", "value", reply.InlineCode(data.Usage)),
				"- " + c.T("help.field", "label", "**"+reply.Escape(data.AliasesLabel)+"**", "value", aliasesMarkdown),
				"- " + c.T("help.field", "label", "**"+reply.Escape(data.DescriptionLabel)+"**", "value", reply.Escape(data.Description)),
				"- " + c.T("help.field", "label", "**"+reply.Escape(data.PluginLabel)+"**", "value", reply.Escape(plugin.Name)+" ("+reply.InlineCode(plugin.ID)+")"),
			}
			markdownText = "**" + reply.InlineCode(data.Title) + "**\n\n" + strings.Join(fields, "\n")
			draw = func(f *render.Fonts, t render.Theme) ([]byte, error) { return render.Command(f, t, data) }
		}
	}

	// 2. 字体首次失败由缓存记录警告；绘制、上传与发图失败保留对应原因并回复 Markdown 文本。
	fonts, err := h.fonts.Load(c)
	if err != nil {
		return reply.Markdown(c, markdownText)
	}
	theme := render.Light
	if dark {
		theme = render.Dark
	}
	data, err := draw(fonts, theme)
	if err == nil {
		var ref *message.MediaRef
		ref, err = media.Upload(c, bytes.NewReader(data), "image/png")
		if err == nil {
			_, err = c.Send(message.Image(ref.Source()), send.Options{ReplyConfig: true})
		}
	}
	if err == nil {
		return nil
	}
	slog.Warn(fmt.Sprintf("Builtin help could not deliver an image; using the text menu: %v", err))
	return reply.Markdown(c, markdownText)
}

// joinInlineCodes 将别名或命令列表逐项安全包裹为行内代码并用逗号连接。
func joinInlineCodes(items []string) string {
	formatted := make([]string, len(items))
	for i, item := range items {
		formatted[i] = reply.InlineCode(item)
	}
	return strings.Join(formatted, ", ")
}

// helpLine 将名字与可选说明拼成当前语言的一行菜单文本。
func helpLine(c *sdk.CommandContext, name, description string) string {
	if description == "" {
		return c.T("help.line", "names", name)
	}
	return c.T("help.line.description", "names", name, "description", description)
}

// helpMatches 为无匹配或多匹配的查询回复 Markdown 提示，返回发送错误。
func helpMatches(c *sdk.CommandContext, query string, matches []int, labels []string) error {
	if len(matches) == 0 {
		return reply.Markdown(c, c.T("help.not_found", "query", reply.InlineCode(query)))
	}
	items := make([]string, 0, len(matches))
	for _, i := range matches {
		items = append(items, fmt.Sprintf("%d. %s", i+1, labels[i]))
	}
	return reply.Markdown(c, c.T("help.ambiguous", "query", reply.InlineCode(query))+"\n\n"+strings.Join(items, "\n"))
}
