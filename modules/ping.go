package modules

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var startTime = time.Now().UnixMilli()

type PingMod struct{}

func (m *PingMod) GetName() string     { return "ping" }
func (m *PingMod) GetCommands() []string { return []string{"ping", "пинг"} }

func (m *PingMod) HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error) {
	if text == "ping" || text == "пинг" {
		now := time.Now().UnixMilli()
		latency := now - msg.Date

		uptimeSeconds := (now - startTime) / 1000
		h := uptimeSeconds / 3600
		m := (uptimeSeconds % 3600) / 60
		s := uptimeSeconds % 60

		response := fmt.Sprintf("🏓 Pong!\n\n• Latency: %dms\n• Uptime: %dh %dm %ds\n• Modules: %d",
			latency, h, m, s, ModuleCount())
		return true, msg.Reply(ctx, response)
	}
	return false, nil
}

type RateLimiter struct {
	mu       sync.RWMutex
	requests map[int64][]int64
	limit    int
	window   int64
}

var limiter = &RateLimiter{
	requests: make(map[int64][]int64),
	limit:    30,
	window:   60000,
}

func CheckRateLimit(senderID int64) bool {
	now := time.Now().UnixMilli()
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	times := limiter.requests[senderID]
	var recent []int64
	for _, t := range times {
		if now-t < limiter.window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= limiter.limit {
		return false
	}
	limiter.requests[senderID] = append(recent, now)
	return true
}

func init() {
	rand.Seed(time.Now().UnixNano())
	Register(&PingMod{})
}