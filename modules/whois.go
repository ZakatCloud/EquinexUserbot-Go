package modules

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gotd/td/tg"
)

type WhoisMod struct{}

func (m *WhoisMod) GetName() string     { return "whois" }
func (m *WhoisMod) GetCommands() []string { return []string{"whois", "кто"} }

func (m *WhoisMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "whois" || text == "кто" {
		return true, m.showSelfInfo(ctx, msg)
	}

	if strings.HasPrefix(text, "whois ") || strings.HasPrefix(text, "кто ") {
		target := strings.TrimPrefix(text, "whois ")
		target = strings.TrimPrefix(target, "кто ")
		target = strings.TrimSpace(target)
		if target != "" {
			return true, m.lookupUser(ctx, msg, target)
		}
	}
	return false, nil
}

func (m *WhoisMod) showSelfInfo(ctx context.Context, msg *BotMessage) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[PANIC RECOVERED] in showSelfInfo: %v\n", r)
		}
	}()

	if msg == nil || msg.Client == nil {
		return msg.Reply(ctx, "❌ Ошибка: клиент не инициализирован")
	}

	me, err := msg.Client.Self(ctx)
	if err != nil {
		return msg.Reply(ctx, "❌ Ошибка получения информации")
	}

	return m.formatUserInfo(ctx, msg, me)
}

func (m *WhoisMod) lookupUser(ctx context.Context, msg *BotMessage, target string) error {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[PANIC RECOVERED] in lookupUser: %v\n", r)
		}
	}()

	if msg == nil || msg.Client == nil {
		return msg.Reply(ctx, "❌ Ошибка: клиент не инициализирован")
	}

	inputUser, err := m.resolveTarget(ctx, msg, target)
	if err != nil {
		return msg.Reply(ctx, "❌ Пользователь не найден: "+target)
	}

	return m.formatUserInfo(ctx, msg, inputUser)
}

func (m *WhoisMod) resolveTarget(ctx context.Context, msg *BotMessage, input string) (*tg.User, error) {
	userID, err := strconv.ParseInt(input, 10, 64)
	if err == nil {
		users, err := msg.Client.API().UsersGetUsers(ctx, []tg.InputUserClass{&tg.InputUser{UserID: userID}})
		if err != nil {
			return nil, err
		}
		if len(users) > 0 {
			if u, ok := users[0].(*tg.User); ok {
				return u, nil
			}
		}
		return nil, fmt.Errorf("user not found")
	}

	username := strings.TrimPrefix(input, "@")

	peer, err := msg.Client.API().ContactsResolveUsername(ctx, username)
	if err == nil && len(peer.Users) > 0 {
		if u, ok := peer.Users[0].(*tg.User); ok {
			return u, nil
		}
	}

	return nil, fmt.Errorf("cannot resolve")
}

func (m *WhoisMod) formatUserInfo(ctx context.Context, msg *BotMessage, u *tg.User) error {
	name := u.FirstName
	if u.LastName != "" {
		name = u.FirstName + " " + u.LastName
	}
	if name == "" {
		name = "Не указано"
	}

	username := "@" + u.Username
	if u.Username == "" {
		username = "скрыт"
	}

	phone := u.Phone
	if phone == "" {
		phone = "скрыт"
	}

	status := "Offline"
	if u.Status != nil {
		switch u.Status.(type) {
		case *tg.UserStatusOnline:
			status = "🟢 Online"
		case *tg.UserStatusOffline:
			status = "🔴 Offline"
		case *tg.UserStatusRecently:
			status = "🟡 Недавно был"
		case *tg.UserStatusLastWeek:
			status = "🟠 Неделю назад"
		case *tg.UserStatusLastMonth:
			status = "🔵 Месяц назад"
		}
	}

	text := "👤 ИНФОРМАЦИЯ О ПОЛЬЗОВАТЕЛЕ\n\n"
	text += fmt.Sprintf("🏷 Имя: %s\n", name)
	text += fmt.Sprintf("👤 Username: %s\n", username)
	text += fmt.Sprintf("📱 Телефон: %s\n", phone)
	text += fmt.Sprintf("🆔 ID: %d\n", u.ID)
	text += fmt.Sprintf("🔹 Bot: %s\n", map[bool]string{true: "Да", false: "Нет"}[u.Bot])
	text += fmt.Sprintf("📊 Статус: %s\n", status)

	return msg.Reply(ctx, text)
}

func init() {
	Register(&WhoisMod{})
}