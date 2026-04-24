package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type NotesMod struct {
	notes     map[string]string
	mu        sync.RWMutex
	notesFile string
}

func (m *NotesMod) GetName() string     { return "notes" }
func (m *NotesMod) GetCommands() []string { return []string{"notes", "заметки", "заметка"} }

func (m *NotesMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if text == "notes" || text == "заметки" {
		return true, m.listNotes(ctx, msg)
	}

	if strings.HasPrefix(text, "заметка ") {
		content := strings.TrimPrefix(text, "заметка ")
		parts := strings.SplitN(content, ":", 2)
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			note := strings.TrimSpace(parts[1])
			if name != "" && note != "" {
				return true, m.addNote(ctx, msg, name, note)
			}
		}
	}

	if strings.HasPrefix(text, "посмотреть ") {
		name := strings.TrimPrefix(text, "посмотреть ")
		return true, m.viewNote(ctx, msg, name)
	}

	if strings.HasPrefix(text, "удалить ") {
		name := strings.TrimPrefix(text, "удалить ")
		return true, m.deleteNote(ctx, msg, name)
	}

	return false, nil
}

func (m *NotesMod) listNotes(ctx context.Context, msg *BotMessage) error {
	names := make([]string, 0, len(m.notes))
	for name := range m.notes {
		names = append(names, name)
	}

	if len(names) == 0 {
		return msg.Reply(ctx, "📝 Заметок пока нет\n\nДобавить: `заметка имя: текст`")
	}

	text := "📝 Заметки:\n\n"
	for _, name := range names {
		preview := m.notes[name]
		if len(preview) > 30 {
			preview = preview[:30] + "..."
		}
		text += fmt.Sprintf("• %s: %s\n", name, preview)
	}
	text += "\n📖 Читать: `посмотреть имя`"

	return msg.Reply(ctx, text)
}

func (m *NotesMod) addNote(ctx context.Context, msg *BotMessage, name, content string) error {
	m.notes[strings.ToLower(name)] = content
	m.saveNotes()
	return msg.Reply(ctx, fmt.Sprintf("✅ Заметка %q сохранена!", name))
}

func (m *NotesMod) viewNote(ctx context.Context, msg *BotMessage, name string) error {
	note, ok := m.notes[strings.ToLower(name)]
	if !ok {
		return msg.Reply(ctx, fmt.Sprintf("❌ Заметка %q не найдена", name))
	}
	return msg.Reply(ctx, fmt.Sprintf("📝 %s:\n\n%s", name, note))
}

func (m *NotesMod) deleteNote(ctx context.Context, msg *BotMessage, name string) error {
	nameLower := strings.ToLower(name)
	if _, ok := m.notes[nameLower]; ok {
		delete(m.notes, nameLower)
		m.saveNotes()
		return msg.Reply(ctx, fmt.Sprintf("✅ Заметка %q удалена", name))
	}
	return msg.Reply(ctx, fmt.Sprintf("❌ Заметка %q не найдена", name))
}

func (m *NotesMod) loadNotes() error {
	data, err := os.ReadFile(m.notesFile)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &m.notes)
}

func (m *NotesMod) saveNotes() error {
	data, err := json.MarshalIndent(m.notes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.notesFile, data, 0644)
}

func init() {
	dir, _ := os.Getwd()
	m := &NotesMod{
		notes:     make(map[string]string),
		notesFile: filepath.Join(dir, "notes.json"),
	}
	m.loadNotes()
	Register(m)
}