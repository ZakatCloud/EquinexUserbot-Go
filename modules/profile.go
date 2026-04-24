package modules

import (
	"context"
	"fmt"
	"time"
)

type ProfileMod struct{}

func (m *ProfileMod) GetName() string     { return "profile" }
func (m *ProfileMod) GetCommands() []string { return []string{"профиль", "profile", "me"} }

func (m *ProfileMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "профиль" || text == "profile" || text == "me" {
		return true, m.showProfile(ctx, msg)
	}
	return false, nil
}

func (m *ProfileMod) showProfile(ctx context.Context, msg *BotMessage) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[PANIC RECOVERED] in showProfile: %v\n", r)
		}
	}()

	if msg == nil || msg.Client == nil {
		return msg.Reply(ctx, "❌ Ошибка: клиент не инициализирован")
	}

	me, err := msg.Client.Self(ctx)
	if err != nil {
		return msg.Reply(ctx, "❌ Ошибка получения профиля")
	}

	uptimeSeconds := (time.Now().UnixMilli() - startTime) / 1000
	hours := uptimeSeconds / 3600
	mins := (uptimeSeconds % 3600) / 60

	rank := "👤 Пользователь"
	if me.ID == 694936338 {
		rank = "👑 Разработчик"
	}

	name := me.FirstName
	if me.LastName != "" {
		name = me.FirstName + " " + me.LastName
	}
	if name == "" {
		name = "Не указано"
	}

	username := "@" + me.Username
	if me.Username == "" {
		username = "скрыт"
	}

	text := "👤 EQUIDEX PROFILE\n\n"
	text += fmt.Sprintf("🏷 Имя: %s\n", name)
	text += fmt.Sprintf("👤 Username: %s\n", username)
	text += fmt.Sprintf("🆔 ID: %d\n\n", me.ID)
	text += fmt.Sprintf("⏱ Время работы: %dh %dm\n\n", hours, mins)
	text += fmt.Sprintf("📦 Модули: %d\n\n", ModuleCount())
	text += rank

	return msg.Reply(ctx, text)
}

func init() {
	Register(&ProfileMod{})
}