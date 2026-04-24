package modules

import (
	"context"
)

type SendMod struct{}

func (m *SendMod) GetName() string     { return "send" }
func (m *SendMod) GetCommands() []string { return []string{"send", "рассылка", "broadcast"} }

func (m *SendMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "send" || text == "рассылка" {
		return true, msg.Reply(ctx, "📨 Рассылка\n\nИспользование:\n• `send chat_id: сообщение` - отправить в чат\n• `broadcast сообщение` - всем контактам")
	}
	return false, nil
}

func init() {
	Register(&SendMod{})
}