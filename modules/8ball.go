package modules

import (
	"context"
	"math/rand"
)

type MagicBall struct {
	text string
	type_ string
}

type MagicBallMod struct {
	answers []MagicBall
}

func (m *MagicBallMod) GetName() string     { return "8ball" }
func (m *MagicBallMod) GetCommands() []string { return []string{"8ball", "шар", "магический шар"} }

func (m *MagicBallMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if contains(text, "8ball") || contains(text, "шар") || contains(text, "магическ") {
		return true, m.askBall(ctx, msg)
	}
	return false, nil
}

func (m *MagicBallMod) askBall(ctx context.Context, msg *BotMessage) error {
	answer := m.answers[rand.Intn(len(m.answers))]

	emojis := map[string][]string{
		"positive": {"✨", "⭐", "🌟"},
		"neutral":  {"🤔", "😐", "😶"},
		"negative": {"💔", "😔", "😢"},
	}

	emoji := emojis[answer.type_][rand.Intn(len(emojis[answer.type_]))]

	return msg.Reply(ctx, emoji+" "+answer.text)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && (s[:len(substr)] == substr || contains(s[1:], substr)))
}

func init() {
	m := &MagicBallMod{}
	m.answers = []MagicBall{
		{text: "🎱 Да!", type_: "positive"},
		{text: "🎱 Безусловно!", type_: "positive"},
		{text: "🎱 Определённо да", type_: "positive"},
		{text: "🎱 Можешь на это рассчитывать", type_: "positive"},
		{text: "🎱 Как мне кажется - да", type_: "positive"},
		{text: "🎱 Скорее всего", type_: "positive"},
		{text: "🎱 Перспективы хорошие", type_: "positive"},
		{text: "🎱 Да", type_: "positive"},
		{text: "🎱 Знаки указывают на да", type_: "positive"},
		{text: "🎱 Ответ туманный, попробуй снова", type_: "neutral"},
		{text: "🎱 Спроси позже", type_: "neutral"},
		{text: "🎱 Лучше не говори сейчас", type_: "neutral"},
		{text: "🎱 Сконцентрируйся и спроси снова", type_: "neutral"},
		{text: "🎱 Не могу сейчас ответить", type_: "neutral"},
		{text: "🎱 Не рассчитывай на это", type_: "negative"},
		{text: "🎱 Мой ответ - нет", type_: "negative"},
		{text: "🎱 Перспективы не очень", type_: "negative"},
		{text: "🎱 Сомневаюсь", type_: "negative"},
		{text: "🎱 Нет", type_: "negative"},
		{text: "🎱 Очень сомнительно", type_: "negative"},
	}
	Register(m)
}