package modules

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
)

type PasswordMod struct {
	lowercase string
	uppercase string
	numbers   string
	symbols   string
}

func (m *PasswordMod) GetName() string     { return "password" }
func (m *PasswordMod) GetCommands() []string { return []string{"пароль", "password", "генпароль"} }

func (m *PasswordMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "пароль" || text == "password" || text == "генпароль" {
		return true, m.generatePassword(ctx, msg, 16)
	}

	if strings.HasPrefix(text, "пароль ") {
		lengthStr := strings.TrimPrefix(text, "пароль ")
		var length int
		if _, err := fmt.Sscanf(lengthStr, "%d", &length); err == nil {
			length = min(max(length, 4), 64)
			return true, m.generatePassword(ctx, msg, length)
		}
	}
	return false, nil
}

func (m *PasswordMod) generatePassword(ctx context.Context, msg *BotMessage, length int) error {
	lowercase := "abcdefghijklmnopqrstuvwxyz"
	uppercase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers := "0123456789"
	symbols := "!@#$%^&*()_+-"
	allChars := lowercase + uppercase + numbers + symbols

	password := string(lowercase[rand.Intn(len(lowercase))])
	password += string(uppercase[rand.Intn(len(uppercase))])
	password += string(numbers[rand.Intn(len(numbers))])
	password += string(symbols[rand.Intn(len(symbols))])

	for i := 4; i < length; i++ {
		password += string(allChars[rand.Intn(len(allChars))])
	}

	runes := []rune(password)
	for i := range runes {
		j := rand.Intn(len(runes))
		runes[i], runes[j] = runes[j], runes[i]
	}
	password = string(runes)

	strength := m.getStrength(password)

	text := "🔐 Пароль\n\n`" + password + "`\n\n"
	text += "📏 Длина: " + itoa(length) + " символов\n"
	text += "🔒 Надёжность: " + strength

	return msg.Reply(ctx, text)
}

func (m *PasswordMod) getStrength(password string) string {
	score := 0
	if len(password) >= 8 {
		score++
	}
	if len(password) >= 12 {
		score++
	}
	hasLower := false
	hasUpper := false
	hasDigit := false
	hasSpecial := false

	for _, c := range password {
		switch {
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= '0' && c <= '9':
			hasDigit = true
		case strings.Contains("!@#$%^&*()_+-=", string(c)):
			hasSpecial = true
		}
	}

	if hasLower {
		score++
	}
	if hasUpper {
		score++
	}
	if hasDigit {
		score++
	}
	if hasSpecial {
		score++
	}

	if score >= 6 {
		return "💪 Отличная"
	}
	if score >= 4 {
		return "👍 Хорошая"
	}
	if score >= 2 {
		return "😐 Средняя"
	}
	return "⚠️ Слабая"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var s string
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}