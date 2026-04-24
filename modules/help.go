package modules

import (
	"context"
	"fmt"
	"strings"
)

type HelpMod struct{}

func (m *HelpMod) GetName() string     { return "help" }
func (m *HelpMod) GetCommands() []string { return []string{"help", "помощь", "commands"} }

func (m *HelpMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "help" || text == "помощь" || text == "commands" {
		return true, m.showHelp(ctx, msg)
	}
	return false, nil
}

func (m *HelpMod) showHelp(ctx context.Context, msg *BotMessage) error {
	text := fmt.Sprintf("🤖 EquiDex UserBot %s\n\n", Version)
	text += "📦 Modules:\n\n"

	mods := GetAllModules()
	for name, mod := range mods {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("[PANIC RECOVERED] in help showHelp for %s: %v\n", name, r)
				}
			}()
			cmds := mod.GetCommands()
			if len(cmds) > 0 {
				text += fmt.Sprintf("📦 %s: %s\n", name, strings.Join(cmds, ", "))
			}
		}()
	}

	text += fmt.Sprintf("\nTotal: %d modules\n\n", len(mods))
	text += "💡 System:\n"
	text += "• modules - list modules\n"
	text += "• reload [name] - reload module\n"
	text += "• reload all - reload all\n"
	text += "• stats - usage statistics"

	return msg.Reply(ctx, text)
}