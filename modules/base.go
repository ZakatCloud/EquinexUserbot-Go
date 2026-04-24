package modules

import (
	"context"
)

type BaseMod struct{}

func (m *BaseMod) GetName() string     { return "base" }
func (m *BaseMod) GetCommands() []string { return []string{"тест", "статус", "айди", "info"} }

func (m *BaseMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "тест" {
		return true, msg.Reply(ctx, "✅ EquiDex UserBot работает!\nМодульная система активна.")
	}

	if text == "статус" {
		return true, msg.Reply(ctx, "✅ Бот онлайн!\n📦 Модулей: "+itoa(ModuleCount()))
	}

	if text == "айди" || text == "info" {
		return true, msg.Reply(ctx, "👤 Информация\n\nID: "+itoa(int(msg.SenderID))+"\nChat ID: "+itoa(int(msg.ChatID)))
	}

	return false, nil
}

func init() {
	Register(&BaseMod{})
}