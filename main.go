package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/telegram/message/styling"
	"github.com/gotd/td/tg"
	"github.com/joho/godotenv"

	"equidex-userbot/modules"
)

const (
	BotName     = "EquiDex UserBot"
	Version     = "2.0.0"
	SessionFile = "session.txt"
)

var (
	apiID       int
	apiHash     string
	botUserID   int64
	startTime   int64
	phone       string
	password    string
	ownerID     int64
	ownerSet    bool
	moduleStats = make(map[string]int)
	statsMu     sync.RWMutex
	rateLimits  = make(map[int64][]int64)
	rateMu      sync.RWMutex
)

func main() {
	flagAPIID := flag.Int("api-id", 0, "Telegram API ID")
	flagAPIHash := flag.String("api-hash", "", "Telegram API Hash")
	flag.Parse()

	godotenv.Load()

	apiID = *flagAPIID
	apiHash = *flagAPIHash

	if apiID == 0 {
		if i := os.Getenv("API_ID"); i != "" {
			if parsed, err := strconv.Atoi(i); err == nil {
				apiID = parsed
			}
		}
	}
	if apiHash == "" {
		apiHash = os.Getenv("API_HASH")
	}

	if apiID == 0 || apiHash == "" {
		fmt.Println("Error: API_ID and API_HASH required")
		os.Exit(1)
	}

	startTime = time.Now().UnixMilli()
fmt.Printf("[%s] Starting %s v%s\n", time.Now().Format("15:04:05"), BotName, Version)

	modules.LoadAll()

	reader := bufio.NewReader(os.Stdin)

	hasValidSession := false
	if data, err := os.ReadFile(SessionFile); err == nil && len(data) > 0 {
		hasValidSession = true
	}

	if !hasValidSession {
		fmt.Print("Phone (+xxx): ")
		phoneNumber, _ := reader.ReadString('\n')
		phone = strings.TrimSpace(phoneNumber)

		fmt.Print("Password (optional): ")
		passwordInput, _ := reader.ReadString('\n')
		password = strings.TrimSpace(passwordInput)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\nShutting down...")
		cancel()
	}()

	sessionStorage := &telegram.FileSessionStorage{
		Path: SessionFile,
	}

	dispatcher := tg.NewUpdateDispatcher()
	client := telegram.NewClient(apiID, apiHash, telegram.Options{
		SessionStorage: sessionStorage,
		UpdateHandler:  dispatcher,
	})

	dispatcher.OnNewMessage(func(ctx context.Context, e tg.Entities, update *tg.UpdateNewMessage) error {
		msg, ok := update.Message.(*tg.Message)
		if !ok || msg.Message == "" {
			return nil
		}

		var senderID int64 = 0

		if msg.FromID != nil {
			if pu, ok := msg.FromID.(*tg.PeerUser); ok {
				senderID = int64(pu.UserID)
			}
		}

		if senderID == 0 && len(e.Users) > 0 {
			for _, u := range e.Users {
				if u != nil {
					senderID = int64(u.ID)
					break
				}
			}
		}

		text := strings.ToLower(strings.TrimSpace(msg.Message))

		if senderID != ownerID && senderID != 0 {
			return nil
		}

		if !checkRateLimit(senderID) {
			return nil
		}

		handled := handleModuleMessage(ctx, client, msg, text)

		if !handled {
			switch {
			case text == "modules" || text == "модули":
				showModules(ctx, client, msg)
			case strings.HasPrefix(text, "reload "):
				reloadModule(ctx, client, msg, strings.TrimPrefix(text, "reload "))
			case text == "reload all" || text == "перезагрузить все":
				reloadAllModules(ctx, client, msg)
			case text == "stats" || text == "статистика":
				showStats(ctx, client, msg)
			case text == "help" || text == "помощь" || text == "/start":
				showHelp(ctx, client, msg)
			}
		}

		return nil
	})

	fmt.Println("Starting client...")

	if err := client.Run(ctx, func(ctx context.Context) error {
		authClient := client.Auth()

		status, err := authClient.Status(ctx)
		if err != nil {
			return fmt.Errorf("auth status error: %w", err)
		}

		if !status.Authorized {
			if phone == "" {
				reader := bufio.NewReader(os.Stdin)
				fmt.Print("Phone (+xxx): ")
				phoneNumber, _ := reader.ReadString('\n')
				phone = strings.TrimSpace(phoneNumber)

				fmt.Print("Password (optional): ")
				passwordInput, _ := reader.ReadString('\n')
				password = strings.TrimSpace(passwordInput)
			}

			code, err := authClient.SendCode(ctx, phone, auth.SendCodeOptions{})
			if err != nil {
				return fmt.Errorf("send code failed: %w", err)
			}
			sentCode := code.(*tg.AuthSentCode)

			fmt.Print("Code: ")
			receivedCode, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			receivedCode = strings.TrimSpace(receivedCode)

			_, err = authClient.SignIn(ctx, phone, receivedCode, sentCode.PhoneCodeHash)
			if err != nil {
				if password != "" {
					_, err = authClient.Password(ctx, password)
					if err != nil {
						return fmt.Errorf("password auth failed: %w", err)
					}
				} else {
					return fmt.Errorf("sign in failed: %w", err)
				}
			}
		}

		selfCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		me, err := client.Self(selfCtx)
		if err != nil {
			me, err = client.Self(ctx)
		}
		if err != nil {
			if _, sErr := os.Stat(SessionFile); sErr == nil {
				os.Remove(SessionFile)
			}
			return fmt.Errorf("get self failed: %w", err)
		}

		botUserID = me.ID
		ownerID = int64(me.ID)
		ownerSet = true

		fmt.Printf("[%s] Connected as: %s (%s)\n",
			time.Now().Format("15:04:05"), me.FirstName, me.Username)

		modules.LoadAll()
		fmt.Printf("[%s] Loaded %d modules\n",
			time.Now().Format("15:04:05"), modules.GetModuleCount())

		fmt.Printf("[%s] %s v%s ready!\n", time.Now().Format("15:04:05"), BotName, Version)

		<-ctx.Done()
		return nil
	}); err != nil {
		fmt.Printf("Fatal: %v\n", err)
		os.Exit(1)
	}
}

func extractUserID(msg *tg.Message) int64 {
	if pu, ok := msg.FromID.(*tg.PeerUser); ok {
		return int64(pu.UserID)
	}
	if pu, ok := msg.PeerID.(*tg.PeerUser); ok {
		return int64(pu.UserID)
	}
	return 0
}

func extractChatID(peer tg.PeerClass) int64 {
	switch p := peer.(type) {
	case *tg.PeerUser:
		return int64(p.UserID)
	case *tg.PeerChat:
		return int64(p.ChatID)
	case *tg.PeerChannel:
		return -int64(p.ChannelID)
	}
	return 0
}

func getInputPeer(peer tg.PeerClass) tg.InputPeerClass {
	switch p := peer.(type) {
	case *tg.PeerUser:
		return &tg.InputPeerUser{UserID: p.UserID, AccessHash: 0}
	case *tg.PeerChat:
		return &tg.InputPeerChat{ChatID: p.ChatID}
	case *tg.PeerChannel:
		return &tg.InputPeerChannel{ChannelID: p.ChannelID, AccessHash: 0}
	}
	return nil
}

func handleModuleMessage(ctx context.Context, client *telegram.Client, msg *tg.Message, text string) bool {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[PANIC] handleModuleMessage: %v\n", r)
		}
	}()

	sender := message.NewSender(client.API())

	replyFunc := func(ctx context.Context, text string) error {
		peer := getInputPeer(msg.PeerID)
		if peer == nil {
			return nil
		}
		_, err := sender.To(peer).StyledText(ctx, styling.Plain(text))
		return err
	}

	botMsg := &modules.BotMessage{
		ID:        int64(msg.ID),
		Text:      msg.Message,
		ChatID:    extractChatID(msg.PeerID),
		SenderID:  extractUserID(msg),
		PeerID:    msg.PeerID,
		Date:      time.Now().UnixMilli(),
		Client:    client,
		ReplyFunc: replyFunc,
	}

	allMods := modules.GetAllModules()
	handled := false
	for name, mod := range allMods {
		func(n string, m modules.Module) {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("[PANIC] module %s: %v\n", n, r)
				}
			}()
			if h, err := m.HandleMessage(ctx, botMsg, text); err == nil && h {
				handled = true
				statsMu.Lock()
				moduleStats[n]++
				statsMu.Unlock()
			}
		}(name, mod)
	}
	return handled
}

func showModules(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	text := "Modules:\n\n"
	allMods := modules.GetAllModules()
	for name, mod := range allMods {
		text += fmt.Sprintf("- %s (%d commands)\n", name, len(mod.GetCommands()))
	}
	text += fmt.Sprintf("\nTotal: %d", len(allMods))

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func showHelp(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	text := fmt.Sprintf("%s v%s\n\nModules:\n\n", BotName, Version)

	allMods := modules.GetAllModules()
	for _, mod := range allMods {
		cmds := mod.GetCommands()
		if len(cmds) > 0 {
			text += fmt.Sprintf("%s: %s\n", mod.GetName(), strings.Join(cmds, ", "))
		}
	}

	text += "\nSystem: modules, reload, stats, help"

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func showStats(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	statsMu.RLock()
	defer statsMu.RUnlock()

	text := "Statistics:\n\n"
	for name, count := range moduleStats {
		text += fmt.Sprintf("- %s: %d\n", name, count)
	}

	uptime := time.Now().UnixMilli() - startTime
	h := uptime / 3600000
	m := (uptime % 3600000) / 60000

	text += fmt.Sprintf("\nUptime: %dh %dm\n", h, m)
	text += fmt.Sprintf("Modules: %d", modules.GetModuleCount())

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func reloadModule(ctx context.Context, client *telegram.Client, msg *tg.Message, name string) {
	success := modules.ReloadModule(name)
	text := fmt.Sprintf("%s Module reloaded: %s", map[bool]string{true: "OK", false: "FAIL"}[success], name)

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func reloadAllModules(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	modules.ReloadAll()
	text := fmt.Sprintf("OK. %d modules loaded", modules.GetModuleCount())

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func checkRateLimit(senderID int64) bool {
	now := time.Now().UnixMilli()
	rateMu.Lock()
	defer rateMu.Unlock()

	times := rateLimits[senderID]
	var recent []int64
	for _, t := range times {
		if now-t < 60000 {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 30 {
		return false
	}
	rateLimits[senderID] = append(recent, now)
	return true
}