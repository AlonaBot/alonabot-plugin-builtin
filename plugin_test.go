package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	builtintool "github.com/AlonaBot/alonabot-plugin-builtin/internal/tool"
)

// TestCommands 经公开 New、真实 Core 与测试 Adapter 验证身份、菜单和工具调用链。
func TestCommands(t *testing.T) {
	for _, scenario := range []struct {
		name         string
		config       string
		textFallback bool
	}{
		{name: "light", config: `{}`},
		{name: "dark_text_fallback", config: `{"dark":true}`, textFallback: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			p := New()
			p.Command("sample").Description("Sample command").Handle(func(*sdk.CommandContext) error { return nil })
			p.Command("sample-extra").Description("Another sample").Handle(func(*sdk.CommandContext) error { return nil })
			p.Command("test-commands").Handle(func(c *sdk.CommandContext) error {
				result, err := tool.Invoke(c, "alonabot-plugin-builtin-official/commands_list", json.RawMessage(`{}`))
				if err != nil {
					return err
				}
				method := rpc.JSON[builtintool.ListRequest, builtintool.CommandsResponse]("alonabot-plugin-builtin-official/commands_list")
				response, err := method.Call(c, builtintool.ListRequest{})
				if err != nil {
					return err
				}
				var invoked builtintool.CommandsResponse
				if err := json.Unmarshal(result, &invoked); err != nil {
					return err
				}
				if !reflect.DeepEqual(invoked, response) {
					return fmt.Errorf("commands_list RPC and Tool returned different responses: tool %+v; rpc %+v", invoked, response)
				}
				return c.Reply(string(result))
			})
			suite := plugintest.New(t).Plugin(p).Config(p, scenario.config).Admin("admin-user")
			if scenario.textFallback {
				suite.Operations(plugintest.Behavior{Send: func(_ context.Context, call plugintest.Call) (*message.SendResult, *errcode.Error) {
					for _, segment := range call.Chain {
						if _, ok := segment.(message.ImageSegment); ok {
							return nil, errcode.Unsupported.New("test adapter rejects images")
						}
						if text, ok := segment.(message.TextSegment); ok && len(text.Entities) > 0 {
							return nil, errcode.Unsupported.New("test adapter rejects rich text")
						}
					}
					return call.SendResult, nil
				}})
			}
			h := suite.Start()
			user := plugintest.User{ID: "example-user"}
			admin := plugintest.User{ID: "admin-user"}
			chat := plugintest.Private(user.ID)
			wantWhoami := fmt.Sprintf("UID: 「%s」\n* Use UID to configure Core administrators and user permissions\n\nUser details:\nAdapter: 「%s」\nInstance: 「%s」\nUser ID: 「%s」\nPermissions: 「User」",
				message.UID(plugintest.AdapterID, user.ID), plugintest.AdapterID, plugintest.InstanceID, user.ID)
			verifyIdentitySend(t, h.Text(chat, user, "/whoami"), wantWhoami, scenario.textFallback, []string{
				message.UID(plugintest.AdapterID, user.ID), plugintest.AdapterID, plugintest.InstanceID, user.ID,
			})
			wantAdminWhoami := fmt.Sprintf("UID: 「%s」\n* Use UID to configure Core administrators and user permissions\n\nUser details:\nAdapter: 「%s」\nInstance: 「%s」\nUser ID: 「%s」\nPermissions: 「Core admin」",
				message.UID(plugintest.AdapterID, admin.ID), plugintest.AdapterID, plugintest.InstanceID, admin.ID)
			verifyIdentitySend(t, h.Text(chat, admin, "/whoami"), wantAdminWhoami, scenario.textFallback, []string{
				message.UID(plugintest.AdapterID, admin.ID), plugintest.AdapterID, plugintest.InstanceID, admin.ID,
			})
			privateSID := plugintest.InstanceID + ":private:" + user.ID
			wantPrivateSID := fmt.Sprintf("SID: 「%s」\n* Use SID for session settings, allowlists, and plugin targets\n\nSession details:\nAdapter: 「%s」\nInstance: 「%s」\nChat type: 「Private」\nChat ID: 「%s」",
				privateSID, plugintest.AdapterID, plugintest.InstanceID, user.ID)
			verifyIdentitySend(t, h.Text(chat, user, "/sid"), wantPrivateSID, scenario.textFallback, []string{
				privateSID, plugintest.AdapterID, plugintest.InstanceID, user.ID,
			})
			const groupID = "room"
			groupSID := plugintest.InstanceID + ":group:" + groupID
			wantGroupSID := fmt.Sprintf("SID: 「%s」\n* Use SID for session settings, allowlists, and plugin targets\n\nSession details:\nAdapter: 「%s」\nInstance: 「%s」\nChat type: 「Group」\nChat ID: 「%s」",
				groupSID, plugintest.AdapterID, plugintest.InstanceID, groupID)
			verifyIdentitySend(t, h.Text(plugintest.Group(groupID), user, "/sid"), wantGroupSID, scenario.textFallback, []string{
				groupSID, plugintest.AdapterID, plugintest.InstanceID, groupID,
			})
			for _, test := range []struct{ command, contains string }{
				{"/help", "Help Menu"}, {"/菜单", "Help Menu"}, {"/help 1", "Builtin"}, {"/help BUILTIN", "Builtin"},
				{"/help alonabot-plugin-builtin-official", "Builtin"}, {"/help buil", "Builtin"}, {"/help uiltin", "Builtin"},
				{"/help 1 1", "/help"}, {"/help 1 help", "/help"}, {"/help 1 /菜单", "/help"},
				{"/help 1 WHOAMI", "/whoami"}, {"/help 1 who", "/whoami"}, {"/help 1 hoam", "/whoami"}, {"/help 1 sample", "/sample"},
			} {
				t.Run(test.command, func(t *testing.T) {
					result := h.Text(chat, user, test.command)
					for _, outcome := range result.Outcomes {
						if outcome.Err != nil {
							t.Fatalf("handler failed: %v", outcome.Err)
						}
					}
					sends := result.Sends
					if scenario.textFallback {
						if len(sends) != 2 || sends[0].Err == nil || sends[0].Err.Code != errcode.Unsupported {
							t.Fatalf("sends = %+v, want a rejected image followed by text", sends)
						}
						sends = sends[1:]
					}
					if len(sends) != 1 {
						t.Fatalf("sends = %+v, want one menu", result.Sends)
					}
					sent := sends[0]
					if sent.Err != nil {
						t.Fatalf("menu send failed: %v", sent.Err)
					}
					image := false
					for _, segment := range sent.Chain {
						if _, ok := segment.(message.ImageSegment); ok {
							image = true
						}
					}
					if image {
						if scenario.textFallback {
							t.Fatal("expected text after image rejection")
						}
						if len(sent.Media) != 1 {
							t.Fatalf("media = %+v, want one PNG", sent.Media)
						}
						decoded, format, err := sent.Media[0].Image()
						if err != nil {
							t.Fatal(err)
						}
						if format != "png" || decoded.Bounds().Dx() != 1080 {
							t.Fatalf("menu = %s %v, want PNG width 1080", format, decoded.Bounds())
						}
					} else if !strings.Contains(sent.Text(), test.contains) {
						t.Fatalf("reply = %q, want %q", sent.Text(), test.contains)
					}
				})
			}
			h.Text(chat, user, "/help missing").RequireReply(t, "No match found for “missing”.")
			h.Text(chat, user, "/help 1 missing").RequireReply(t, "No match found for “missing”.")
			h.Text(chat, user, "/help 1 sam").RequireReply(t, "Multiple matches for “sam”; choose a number or a more specific name:\n2. /sample — Sample command\n3. /sample-extra — Another sample")
			result := h.Text(chat, user, "/test-commands")
			for _, outcome := range result.Outcomes {
				if outcome.Err != nil {
					t.Fatalf("tool call failed: %v", outcome.Err)
				}
			}
			if len(result.Sends) != 1 {
				t.Fatalf("tool sends = %+v, want one", result.Sends)
			}
			var response builtintool.CommandsResponse
			if err := json.Unmarshal([]byte(result.Sends[0].Text()), &response); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, entry := range response.Commands {
				path := strings.Join(entry.Path, " ")
				if path == "new" || path == "reset" || path == "hello" {
					t.Fatalf("unexpected command %q", path)
				}
				if path != "help" {
					continue
				}
				found = true
				if entry.PluginID != "alonabot-plugin-builtin-official" || entry.PluginName != "Builtin" || entry.Description != "Show the image help menu" || len(entry.Params) != 2 || !entry.Params[0].Optional || !entry.Params[1].Optional || len(entry.Aliases) != 1 || strings.Join(entry.Aliases[0], " ") != "菜单" {
					t.Fatalf("help entry = %+v", entry)
				}
			}
			if !found {
				t.Fatalf("help missing from commands tool: %+v", response)
			}
		})
	}
}

// verifyIdentitySend 核对身份回复的正文、富文本标记和显式降级结果。
func verifyIdentitySend(t *testing.T, result plugintest.Result, wantText string, textFallback bool, wantCodes []string) {
	t.Helper()
	for _, outcome := range result.Outcomes {
		if outcome.Err != nil {
			t.Fatalf("handler failed: %v", outcome.Err)
		}
	}
	sends := result.Sends
	if textFallback {
		if len(sends) != 2 || sends[0].Err == nil || sends[0].Err.Code != errcode.Unsupported {
			t.Fatalf("sends = %+v, want rejected rich text followed by plain text", sends)
		}
		sends = sends[1:]
	}
	if len(sends) != 1 || sends[0].Err != nil {
		t.Fatalf("sends = %+v, want one successful reply", result.Sends)
	}
	if got := sends[0].Text(); got != wantText {
		t.Fatalf("reply =\n%s\nwant:\n%s", got, wantText)
	}
	textSegment, ok := sends[0].Chain[0].(message.TextSegment)
	if !ok {
		t.Fatalf("segment = %#v, want TextSegment", sends[0].Chain[0])
	}
	if textFallback {
		if len(textSegment.Entities) != 0 {
			t.Fatalf("fallback entities = %+v, want none", textSegment.Entities)
		}
		return
	}
	encoded := utf16.Encode([]rune(textSegment.Text))
	if len(textSegment.Entities) != len(wantCodes) {
		t.Fatalf("entities = %+v, want %d code entities", textSegment.Entities, len(wantCodes))
	}
	for i, entity := range textSegment.Entities {
		if entity.Type != message.EntityCode {
			t.Fatalf("entity[%d].Type = %v, want EntityCode", i, entity.Type)
		}
		got := string(utf16.Decode(encoded[entity.OffsetUTF16 : entity.OffsetUTF16+entity.LengthUTF16]))
		if got != wantCodes[i] {
			t.Fatalf("entity[%d] = %q, want %q", i, got, wantCodes[i])
		}
	}
}
