package modules

import (
	"context"
	"os"
	"path/filepath"
	"plugin"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

const Version = "2.0.0"

var (
	apiID   int
	apiHash string
)

type ReplyFunc func(ctx context.Context, text string) error

type BotMessage struct {
	ID        int64
	Text      string
	ChatID    int64
	SenderID  int64
	PeerID    tg.PeerClass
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

type Module interface {
	GetName() string
	GetCommands() []string
	HandleMessage(ctx context.Context, msg *BotMessage, text string) (bool, error)
}

type ModuleRegistry struct {
	mu      sync.RWMutex
	modules map[string]Module
	stats   map[string]int
}

var registry = &ModuleRegistry{
	modules: make(map[string]Module),
	stats:   make(map[string]int),
}

var (
	registerHook func(Module)
	muRegister   sync.Once
)

func SetRegisterHook(h func(Module)) {
	registerHook = h
}

func Register(m Module) {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	if m == nil {
		return
	}

	name := m.GetName()
	if name == "" {
		return
	}

	registry.modules[name] = m
	if _, ok := registry.stats[name]; !ok {
		registry.stats[name] = 0
	}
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

	_, ok := registry.modules[name]
	if ok {
		delete(registry.modules, name)
		delete(registry.stats, name)
		return true
	}
	return false
}

func ReloadAll() {
	registry.mu.Lock()
	registry.modules = make(map[string]Module)
	registry.stats = make(map[string]int)
	registry.mu.Unlock()
}

func LoadAll() {}

var (
	lastCheck   int64
	checkedDirs = make(map[string]int64)
	muCheck     sync.Mutex
)

func CheckNewModules() {
	muCheck.Lock()
	defer muCheck.Unlock()

	now := time.Now().UnixMilli()
	if now-lastCheck < 5000 {
		return
	}
	lastCheck = now

	dir := GetModulesDir()
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, f := range files {
		if f.IsDir() && !strings.HasPrefix(f.Name(), ".") {
			modPath := filepath.Join(dir, f.Name())
			info, _ := os.Stat(modPath)
			if info != nil {
				mt := info.ModTime().UnixMilli()
				key := f.Name()
				if t, ok := checkedDirs[key]; !ok || t < mt {
					checkedDirs[key] = mt
				}
			}
		}
	}
}

func LoadExternalModules() {
	dir := GetModulesDir()
	files, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, f := range files {
		if f.IsDir() && !strings.HasPrefix(f.Name(), ".") {
			soPath := filepath.Join(dir, f.Name(), f.Name()+".so")
			if _, err := os.Stat(soPath); err == nil {
				loadPlugin(soPath)
			}
		}
	}
}

func loadPlugin(path string) {
	p, err := plugin.Open(path)
	if err != nil {
		return
	}

	sym, err := p.Lookup("Module")
	if err != nil {
		return
	}

	if m, ok := sym.(Module); ok {
		Register(m)
	}
}

func GetModulesDir() string {
	if dir := os.Getenv("MODULES_DIR"); dir != "" {
		return dir
	}
	exe, _ := os.Executable()
	if exe != "" {
		return filepath.Join(filepath.Dir(exe), "modules")
	}
	wd, _ := os.Getwd()
	return filepath.Join(wd, "modules")
}

func IsOwner(senderID, botUserID int64) bool {
	return senderID == botUserID
}

func Lower(text string) string {
	return strings.ToLower(strings.TrimSpace(text))
}

func init() {
	RegisterHook(func(m Module) {
		Register(m)
	})
}

func RegisterHook(h func(Module)) {
	muRegister.Do(func() {
		RegisterAll()
	})
}

func RegisterAll() {}