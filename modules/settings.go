package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type SettingsMod struct {
	settings    map[string]string
	settingsFile string
}

func (m *SettingsMod) GetName() string     { return "settings" }
func (m *SettingsMod) GetCommands() []string { return []string{"settings", "настройки"} }

func (m *SettingsMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "settings" || text == "настройки" {
		return true, m.showSettings(ctx, msg)
	}

	if strings.HasPrefix(text, "настройки ") {
		parts := strings.SplitN(strings.TrimPrefix(text, "настройки "), " ", 2)
		if len(parts) >= 2 {
			return true, m.setSetting(ctx, msg, parts[0], parts[1])
		}
	}

	return false, nil
}

func (m *SettingsMod) showSettings(ctx context.Context, msg *BotMessage) error {
	text := "⚙️ Настройки\n\n"
	for key, value := range m.settings {
		text += fmt.Sprintf("• %s: `%s`\n", key, value)
	}
	text += "\n💡 Изменить: `настройки [ключ] [значение]`"
	return msg.Reply(ctx, text)
}

func (m *SettingsMod) setSetting(ctx context.Context, msg *BotMessage, key, value string) error {
	m.settings[key] = value
	m.saveSettings()
	return msg.Reply(ctx, fmt.Sprintf("✅ Сохранено: %s = %s", key, value))
}

func (m *SettingsMod) loadSettings() error {
	data, err := os.ReadFile(m.settingsFile)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &m.settings)
}

func (m *SettingsMod) saveSettings() error {
	data, err := json.MarshalIndent(m.settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.settingsFile, data, 0644)
}

func init() {
	dir, _ := os.Getwd()
	m := &SettingsMod{
		settings: map[string]string{
			"language":      "ru",
			"notifications": "true",
			"timezone":      "Europe/Moscow",
		},
		settingsFile: filepath.Join(dir, "settings.json"),
	}
	m.loadSettings()
	Register(m)
}