package modules

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/gotd/td/telegram"
	"github.com/joho/godotenv"
)

const Version = "2.0.0"

var (
	apiID   int
	apiHash string
)

func LoadEnv() {
	godotenv.Load()
	if id := os.Getenv("API_ID"); id != "" {
		if parsed, err := strconv.Atoi(id); err == nil {
			apiID = parsed
		}
	}
	if hash := os.Getenv("API_HASH"); hash != "" {
		apiHash = hash
	}
}

func GetAPICreds() (int, string) {
	return apiID, apiHash
}

type ReplyFunc func(ctx context.Context, text string) error

type BotMessage struct {
	ID        int64
	Text      string
	ChatID    int64
	SenderID  int64
	Date      int64
	Client    *telegram.Client
	ReplyFunc ReplyFunc
}

func (m *BotMessage) Reply(ctx context.Context, text string) error {
	if m.ReplyFunc != nil {
		return m.ReplyFunc(ctx, text)
	}
	return nil
}

var msgPool = sync.Pool{
	New: func() interface{} {
		return &BotMessage{}
	},
}

func GetMessage() *BotMessage {
	return msgPool.Get().(*BotMessage)
}

func PutMessage(m *BotMessage) {
	m.Client = nil
	m.Text = ""
	m.ReplyFunc = nil
	msgPool.Put(m)
}

type Module interface {
	GetName() string
	GetCommands() []string
	HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error)
}

type ModuleRegistry struct {
	mu       sync.RWMutex
	modules  map[string]Module
	stats    map[string]int
	loaded   map[string]bool
}

var registry = &ModuleRegistry{
	modules: make(map[string]Module),
	stats:   make(map[string]int),
	loaded:  make(map[string]bool),
}

func Register(m Module) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.modules[m.GetName()] = m
	if _, ok := registry.stats[m.GetName()]; !ok {
		registry.stats[m.GetName()] = 0
	}
	registry.loaded[m.GetName()] = true
}

func GetModule(name string) Module {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return registry.modules[name]
}

func GetAllModules() map[string]Module {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	mods := make(map[string]Module, len(registry.modules))
	for k, v := range registry.modules {
		mods[k] = v
	}
	return mods
}

func GetStats() map[string]int {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	stats := make(map[string]int, len(registry.stats))
	for k, v := range registry.stats {
		stats[k] = v
	}
	return stats
}

func IncStat(name string) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.stats[name]++
}

func ModuleCount() int {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	return len(registry.modules)
}

func GetModuleCount() int {
	return ModuleCount()
}

func ReloadModule(name string) bool {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	if _, ok := registry.modules[name]; ok {
		delete(registry.modules, name)
		delete(registry.loaded, name)
	}

	return false
}

func ReloadAll() {
	registry.mu.Lock()
	registry.modules = make(map[string]Module)
	registry.loaded = make(map[string]bool)
	registry.mu.Unlock()

	LoadAll()
}

func CheckNewModules() {
	registry.mu.RLock()
	loaded := make(map[string]bool)
	for k, v := range registry.loaded {
		loaded[k] = v
	}
	registry.mu.RUnlock()

	_ = loaded
}

func LoadAll() {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	if len(registry.modules) > 0 {
		return
	}

	Register(&HelpMod{})
	Register(&PingMod{})
	Register(&PasswordMod{})
	Register(&FactMod{})
	Register(NewWeatherMod())
	Register(&UrbanMod{})
	Register(&MagicBallMod{})
	Register(&SendMod{})
	Register(&PDFMod{})
	Register(NewTimeMod())
	Register(&ShortLinkMod{})
	Register(&TranslateMod{})
	Register(&RemindsMod{})
	Register(&NotesMod{})
	Register(&SettingsMod{})
	Register(&ProfileMod{})
	Register(&WhoisMod{})
	Register(&CalculatorMod{})
	Register(&BaseMod{})
}

func GetModulesDir() string {
	dir, _ := os.Getwd()
	return filepath.Join(dir, "modules")
}

func IsOwner(senderID, botUserID int64) bool {
	return senderID == botUserID
}

func Lower(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}