package modules

import (
	"context"
	"strings"
)

type ShortLinkMod struct{}

func (m *ShortLinkMod) GetName() string     { return "shortlink" }
func (m *ShortLinkMod) GetCommands() []string { return []string{"short", "короче", "shortlink", "сократи"} }

func (m *ShortLinkMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "short" || text == "короче" {
		return true, msg.Reply(ctx, "🔗 Сокращатель ссылок\n\nИспользование:\n• `short https://example.com`\n• `короче https://example.com`\n• `сократи https://example.com`")
	}

	if strings.HasPrefix(text, "short ") || strings.HasPrefix(text, "короче ") || strings.HasPrefix(text, "сократи ") {
		url := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(text, "short "), "короче "), "сократи ")
		if strings.HasPrefix(url, "http") {
			return true, msg.Reply(ctx, "🔗 Результат:\n\n"+url+"\n\n(Сокращение ссылок требует HTTP запрос)")
		}
	}
	return false, nil
}

func init() {
	Register(&ShortLinkMod{})
}