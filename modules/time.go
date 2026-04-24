package modules

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type TimeMod struct {
	timezones map[string]string
}

func NewTimeMod() *TimeMod {
	return &TimeMod{
		timezones: map[string]string{
			"москва":     "Europe/Moscow",
			"moscow":     "Europe/Moscow",
			"лондон":     "Europe/London",
			"london":     "Europe/London",
			"нью-йорк":   "America/New_York",
			"ny":         "America/New_York",
			"токио":      "Asia/Tokyo",
			"tokyo":      "Asia/Tokyo",
			"дубай":      "Asia/Dubai",
			"dubai":      "Asia/Dubai",
			"екатеринбург": "Asia/Yekaterinburg",
		},
	}
}

func (m *TimeMod) GetName() string     { return "time" }
func (m *TimeMod) GetCommands() []string { return []string{"time", "время", "дата"} }

func (m *TimeMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "time" || text == "время" || text == "дата" {
		return true, m.showTime(ctx, msg, "москва")
	}

	if strings.HasPrefix(text, "time ") {
		tz := strings.TrimPrefix(text, "time ")
		return true, m.showTime(ctx, msg, tz)
	}
	if strings.HasPrefix(text, "время ") {
		tz := strings.TrimPrefix(text, "время ")
		return true, m.showTime(ctx, msg, tz)
	}
	if strings.HasPrefix(text, "дата ") {
		tz := strings.TrimPrefix(text, "дата ")
		return true, m.showTime(ctx, msg, tz)
	}

	return false, nil
}

func (m *TimeMod) showTime(ctx context.Context, msg *BotMessage, tzName string) error {
	tz, ok := m.timezones[strings.ToLower(tzName)]
	if !ok {
		tz = "Europe/Moscow"
	}

	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.FixedZone("UTC", 0)
	}

	now := time.Now().In(loc)

	cityName := tzName
	for k, v := range m.timezones {
		if v == tz {
			cityName = k
			break
		}
	}

	text := fmt.Sprintf("🕐 %s\n\n%s",
		strings.ToUpper(cityName),
		now.Format("02.01.2006 15:04:05"))

	return msg.Reply(ctx, text)
}

func init() {
	m := &TimeMod{}
	m.timezones = map[string]string{
		"москва":          "Europe/Moscow",
		"лондон":          "Europe/London",
		"нью-йорк":        "America/New_York",
		"токио":           "Asia/Tokyo",
		"пекин":           "Asia/Shanghai",
		"дубай":           "Asia/Dubai",
		"париж":           "Europe/Paris",
		"сидней":          "Australia/Sydney",
		"берлин":          "Europe/Berlin",
		"киев":            "Europe/Kiev",
		"алматы":          "Asia/Almaty",
		"ташкент":         "Asia/Tashkент",
	}
	Register(m)
}