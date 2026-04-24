package modules

import (
	"context"
	"math/rand"
)

type UrbanMod struct {
	quotes []struct {
		quote  string
		author string
	}
}

func (m *UrbanMod) GetName() string     { return "urban" }
func (m *UrbanMod) GetCommands() []string { return []string{"urban", "цитата", "quote"} }

func (m *UrbanMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "urban" || text == "цитата" || text == "quote" {
		if len(m.quotes) == 0 {
			return true, msg.Reply(ctx, "⚠️ Цитаты загружаются...")
		}
		quote := m.quotes[rand.Intn(len(m.quotes))]
		return true, msg.Reply(ctx, "💬 "+quote.quote+"\n\n— "+quote.author)
	}
	return false, nil
}

func init() {
	m := &UrbanMod{}
	m.quotes = []struct {
		quote  string
		author string
	}{
		{"Код работает - не трогай", "Древняя мудрость"},
		{"Проще сломать чем починить", "T Murphy"},
		{"Существует 10 типов людей: те кто понимает двоичную систему и те кто нет", "Неизвестно"},
		{"Семь раз отмерь - один раз отладь", "Пограммисты"},
		{"Будущее уже здесь - оно просто неравномерно распределено", "William Gibson"},
		{"Любой дурак может написать код, понятный компьютеру. Хороший программист пишет код, понятный людям", "Martin Fowler"},
		{"Сначала они тебя игнорируют, потом смеются над тобой, потом борются с тобой, а потом ты побеждаешь", "Ганди"},
		{"Есть два способа писать программы: первый - делать это настолько просто, что очевидно, что нет ошибок; второй - делать это настолько сложно, что нет очевидных ошибок", "Tony Hoare"},
		{"Программирование - это как говорить на иностранном языке: если не знаешь хоть один, то не знаешь ни одного", "Неизвестно"},
		{"Не объясняй - покажи код", "LinTorvalds"},
		{"Тестирование показывает наличие багов, а не их отсутствие", "Edsger W. Dijkstra"},
		{"Просто работает - не трогай", "Древняя мудрость"},
		{"Преждевременная оптимизация - корень всего зла", "Donald Knuth"},
		{"Человек с молотком видит гвозди everywhere", "Abraham Maslow"},
		{"Компьютеры хороши в том, что делают то, что им говорят, а не то, что вы хотите", "Douglas Adams"},
	}
	Register(m)
}