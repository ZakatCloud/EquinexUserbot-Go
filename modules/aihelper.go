package modules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/tg"
	"github.com/joho/godotenv"
)

const (
	NvidiaAPIURL = "https://integrate.api.nvidia.com/v1/chat/completions"
	MaxMsgLen    = 4096
	ChunkDelay   = 500 * time.Millisecond
)

type AIModel struct {
	ID     string
	Name   string
	IsFast bool
}

var AvailableModels = []AIModel{
	{ID: "meta/llama-3.1-70b-instruct", Name: "Llama 3.1 70B", IsFast: false},
	{ID: "meta/llama-3.1-8b-instruct", Name: "Llama 3.1 8B", IsFast: true},
	{ID: "mistralai/mistral-nemo-12b-instruct", Name: "Mistral 12B", IsFast: true},
}

type AIHelperMod struct {
	mu            sync.RWMutex
	token         string
	selectedModel string
	modelName     string
	chatHistories map[int64][]AIChatMsg
	pendingMsgs   map[int64]int64
	pendingMu     sync.RWMutex
	pendingChatID map[int64]int64
	streamDelay   time.Duration
	maxRetries    int
}

type AIChatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AIRequest struct {
	Model       string       `json:"model"`
	Messages    []AIChatMsg `json:"messages"`
	MaxTokens   int         `json:"max_tokens,omitempty"`
	Temperature float64    `json:"temperature,omitempty"`
}

type AIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewAIHelperMod() *AIHelperMod {
	return &AIHelperMod{
		token:         "",
		selectedModel: "meta/llama-3.1-8b-instruct",
		modelName:     "Llama 3.1 8B",
		streamDelay:   ChunkDelay,
		maxRetries:    3,
		chatHistories: make(map[int64][]AIChatMsg),
		pendingMsgs:   make(map[int64]int64),
		pendingChatID: make(map[int64]int64),
	}
}

func (m *AIHelperMod) GetName() string { return "ai_helper" }
func (m *AIHelperMod) GetCommands() []string {
	return []string{"ai", "нейро", "aisettings", "ии-настройки"}
}

func (m *AIHelperMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "aisettings" || text == "ии-настройки" {
		return true, m.showAISettings(ctx, msg)
	}

	if text == "ai" || text == "нейро" {
		return true, msg.Reply(ctx, "✏️ Использование:\n`ai [ваш вопрос]`\n`нейро [ваш вопрос]`\n\nПример: `ai Привет, как дела?`")
	}

	if strings.HasPrefix(text, "ai ") || strings.HasPrefix(text, "нейро ") {
		query := strings.TrimPrefix(text, "ai ")
		query = strings.TrimPrefix(query, "нейро ")
		query = strings.TrimSpace(query)
		if query == "" {
			return true, msg.Reply(ctx, "✏️ Использование:\n`ai [ваш вопрос]`\n`нейро [ваш вопрос]`")
		}
		go m.processAIRequest(ctx, msg, query)
		return true, nil
	}

	if strings.HasPrefix(text, "ai модель ") || strings.HasPrefix(text, "ai model ") {
		numStr := strings.TrimPrefix(text, "ai модель ")
		numStr = strings.TrimPrefix(numStr, "ai model ")
		numStr = strings.TrimSpace(numStr)
		num := 0
		if _, err := fmt.Sscanf(numStr, "%d", &num); err == nil && num > 0 && num <= len(AvailableModels) {
			m.mu.Lock()
			m.selectedModel = AvailableModels[num-1].ID
			m.modelName = AvailableModels[num-1].Name
			m.mu.Unlock()
			return true, msg.Reply(ctx, fmt.Sprintf("✅ Модель изменена на: %s", m.modelName))
		}
		return true, msg.Reply(ctx, "❌ Неверный номер модели. Используйте `ai модель [1-"+fmt.Sprintf("%d", len(AvailableModels))+"]`")
	}

	return false, nil
}

func (m *AIHelperMod) showAISettings(ctx context.Context, msg *BotMessage) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	text := "🤖 AI Helper — Настройки\n\n"
	text += fmt.Sprintf("📌 Текущая модель: `%s`\n", m.modelName)
	text += fmt.Sprintf("🔑 Токен: %s\n\n", func() string {
		if m.token != "" {
			return "✅ Настроен"
		}
		return "❌ Не настроен"
	}())

	text += "📋 Доступные модели:\n\n"
	for i, model := range AvailableModels {
		marker := "  "
		if m.selectedModel == model.ID {
			marker = "▶ "
		}
		speed := ""
		if model.IsFast {
			speed = " (быстрая)"
		}
		text += fmt.Sprintf("%s%d. %s%s\n", marker, i+1, model.Name, speed)
	}

	text += "\n💡 Сменить модель: `ai модель [номер]`\n"
	text += "📝 Установить токен: добавьте `NVIDIA_TOKEN=...` в `.env`"

	return msg.Reply(ctx, text)
}

func (m *AIHelperMod) processAIRequest(ctx context.Context, msg *BotMessage, query string) {
	m.mu.Lock()
	history := m.chatHistories[msg.SenderID]
	history = append(history, AIChatMsg{Role: "user", Content: query})
	m.chatHistories[msg.SenderID] = history
	m.mu.Unlock()

	m.sendTypingMessage(ctx, msg)

	response, err := m.callAI(ctx, query, history)
	if err != nil {
		m.clearPending(msg.SenderID)
		msg.Reply(ctx, fmt.Sprintf("❌ Ошибка AI: %v", err))
		return
	}

	m.mu.Lock()
	history = append(m.chatHistories[msg.SenderID], AIChatMsg{Role: "assistant", Content: response})
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	m.chatHistories[msg.SenderID] = history
	m.mu.Unlock()

	m.deleteUserMessage(ctx, msg)
	m.sendStreamingResponse(ctx, msg, response)
}

func (m *AIHelperMod) sendTypingMessage(ctx context.Context, msg *BotMessage) {
	sender := message.NewSender(msg.Client.API())
	peer := getInputPeer(msg)

	_, err := sender.To(peer).Text(ctx, "🧠 Думаю...")
	if err == nil {
		m.pendingMu.Lock()
		m.pendingMsgs[msg.SenderID] = msg.ID
		m.pendingChatID[msg.SenderID] = msg.ChatID
		m.pendingMu.Unlock()
	}
}

func extractSentMessageID(resp tg.UpdatesClass) int64 {
	return 0
}

func (m *AIHelperMod) callAI(ctx context.Context, query string, history []AIChatMsg) (string, error) {
	m.mu.RLock()
	model := m.selectedModel
	token := m.token
	m.mu.RUnlock()

	reqBody := AIRequest{
		Model:       model,
		Messages:    history,
		MaxTokens:   2048,
		Temperature: 0.7,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("json error: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt < m.maxRetries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", NvidiaAPIURL, bytes.NewReader(jsonData))
		if err != nil {
			return "", err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")

		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("api error: %d - %s", resp.StatusCode, string(body))
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}

		var aiResp AIResponse
		if err := json.Unmarshal(body, &aiResp); err != nil {
			lastErr = err
			continue
		}

		if aiResp.Error != nil {
			lastErr = fmt.Errorf("ai error: %s", aiResp.Error.Message)
			continue
		}

		if len(aiResp.Choices) > 0 {
			return aiResp.Choices[0].Message.Content, nil
		}

		lastErr = fmt.Errorf("empty response")
	}

	return "", lastErr
}

func (m *AIHelperMod) sendStreamingResponse(ctx context.Context, msg *BotMessage, fullResponse string) {
	chunks := m.splitResponse(fullResponse)
	peer := getInputPeer(msg)
	sender := message.NewSender(msg.Client.API())

	m.clearPending(msg.SenderID)

	for i, chunk := range chunks {
		header := ""
		if len(chunks) > 1 {
			header = fmt.Sprintf("📝 Часть %d/%d:\n\n", i+1, len(chunks))
		}

		sender.To(peer).StyledText(ctx, styling.Plain(header+chunk))
		time.Sleep(m.streamDelay)
	}
}

func (m *AIHelperMod) splitResponse(text string) []string {
	if len(text) <= MaxMsgLen {
		return []string{text}
	}

	var chunks []string
	paragraphs := strings.Split(text, "\n\n")

	var current strings.Builder
	for _, para := range paragraphs {
		if current.Len()+len(para)+2 > MaxMsgLen {
			if current.Len() > 0 {
				chunks = append(chunks, strings.TrimSpace(current.String()))
				current.Reset()
			}
		}

		if current.Len() > 0 {
			current.WriteString("\n\n")
		}
		current.WriteString(para)
	}

	if current.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(current.String()))
	}

	if len(chunks) == 0 && len(text) > 0 {
		chunks = append(chunks, text[:min(MaxMsgLen, len(text))])
	}

	return chunks
}

func (m *AIHelperMod) clearPending(senderID int64) {
	m.pendingMu.Lock()
	delete(m.pendingMsgs, senderID)
	delete(m.pendingChatID, senderID)
	m.pendingMu.Unlock()
}

func (m *AIHelperMod) deleteUserMessage(ctx context.Context, msg *BotMessage) {
	if msg.Client == nil || msg.ID == 0 {
		return
	}

	api := msg.Client.API()
	_, _ = api.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{
		Revoke: true,
		ID:     []int{int(msg.ID)},
	})
}

func getInputPeer(msg *BotMessage) tg.InputPeerClass {
	peer := msg.PeerID
	if pu, ok := peer.(*tg.PeerUser); ok {
		return &tg.InputPeerUser{UserID: pu.UserID, AccessHash: 0}
	}
	if pc, ok := peer.(*tg.PeerChat); ok {
		return &tg.InputPeerChat{ChatID: pc.ChatID}
	}
	if pch, ok := peer.(*tg.PeerChannel); ok {
		return &tg.InputPeerChannel{ChannelID: pch.ChannelID, AccessHash: 0}
	}
	return &tg.InputPeerUser{UserID: msg.SenderID, AccessHash: 0}
}

func init() {
	godotenv.Load()
	m := NewAIHelperMod()
	if token := os.Getenv("NVIDIA_TOKEN"); token != "" {
		m.mu.Lock()
		m.token = token
		m.mu.Unlock()
	}
	Register(m)
}