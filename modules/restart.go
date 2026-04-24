package modules

import (
	"context"
	"os"
	"os/exec"
	"syscall"
)

type RestartMod struct{}

func (m *RestartMod) GetName() string     { return "restart" }
func (m *RestartMod) GetCommands() []string { return []string{"restart", "перезагрузка", "reboot"} }

func (m *RestartMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "restart" || text == "перезагрузка" || text == "reboot" {
		msg.Reply(ctx, "🔄 Перезагрузка...")
		restartBot()
		return true, nil
	}
	return false, nil
}

func restartBot() {
	go func() {
		cmd := exec.Command("go", "run", ".")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Run()
		syscall.Exit(0)
	}()
}

func init() {
	Register(&RestartMod{})
}