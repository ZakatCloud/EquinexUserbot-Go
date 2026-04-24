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
	Version   = "2.0.0"
	SessionFile = "session.txt"
)

var (
	apiID       int
	apiHash     string
	botUserID   int64
	startTime  int64
	phone      string
	password   string

	moduleStats = make(map[string]int)
	statsMu     sync.RWMutex

	rateLimits = make(map[int64][]int64)
	rateMu    sync.RWMutex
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
		fmt.Println("❌ Error: API_ID and API_HASH required")
		os.Exit(1)
	}

	reader := bufio.NewReader(os.Stdin)

	hasValidSession := false
	if data, err := os.ReadFile(SessionFile); err == nil && len(data) > 0 {
		fmt.Printf("[SESSION] Session file found (%d bytes)\n", len(data))
		hasValidSession = true
	} else {
		fmt.Println("[SESSION] No valid session file")
	}

	if !hasValidSession {
		fmt.Print("📱 Phone (+xxx): ")
		phoneNumber, _ := reader.ReadString('\n')
		phone = strings.TrimSpace(phoneNumber)

		fmt.Print("🔑 Password (optional): ")
		passwordInput, _ := reader.ReadString('\n')
		password = strings.TrimSpace(passwordInput)
	} else {
		fmt.Println("[SESSION] Will attempt to use existing session")
	}

	startTime = time.Now().UnixMilli()

	fmt.Printf("[%s] 🤖 %s v%s initializing...\n",
		time.Now().Format("2006-01-02T15:04:05"), BotName, Version)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n[!] Shutting down...")
		cancel()
	}()

	sessionStorage := &telegram.FileSessionStorage{
		Path: SessionFile,
	}

dispatcher := tg.NewUpdateDispatcher()

	fmt.Println("🔧 Creating client...")

	client := telegram.NewClient(apiID, apiHash, telegram.Options{
		SessionStorage: sessionStorage,
		UpdateHandler:  dispatcher,
	})

	fmt.Println("🛰 Setting up dispatcher...")

	fmt.Println("🚀 Запуск клиента...")
	fmt.Println("[DEBUG] Dispatcher handler registered, about to call client.Run...")
	
	dispatcher.OnNewMessage(func(ctx context.Context, e tg.Entities, update *tg.UpdateNewMessage) error {
		fmt.Println("[DEBUG] Dispatcher received message")
		fmt.Printf("[DEBUG] Received message update: %+v\n", update)
		
		msg, ok := update.Message.(*tg.Message)
		if !ok {
			return nil
		}

		if msg.Message == "" {
			return nil
		}

		senderID := extractUserID(msg)
		
		me, err := client.Self(ctx)
		if err != nil {
			fmt.Printf("[DEBUG] Could not get self: %v\n", err)
			return nil
		}
		ownerID := me.ID

		if senderID == 0 {
			senderID = ownerID
		}

		text := strings.ToLower(strings.TrimSpace(msg.Message))
		fmt.Printf("[📨] From: %d (owner: %d), Text: %s\n", senderID, ownerID, text)

		if senderID != ownerID {
			fmt.Printf("[DEBUG] Ignored - ownerID: %d, senderID: %d\n", ownerID, senderID)
			return nil
		}

		if !checkRateLimit(senderID) {
			return nil
		}

		handled := handleModuleMessage(ctx, client, msg, text)

		if !handled {
			if text == "modules" || text == "модули" {
				showModules(ctx, client, msg)
				handled = true
			} else if strings.HasPrefix(text, "reload ") {
				name := strings.TrimPrefix(text, "reload ")
				reloadModule(ctx, client, msg, name)
				handled = true
			} else if text == "reload all" || text == "перезагрузить все" {
				reloadAllModules(ctx, client, msg)
				handled = true
			} else if text == "stats" || text == "статистика" {
				showStats(ctx, client, msg)
				handled = true
			} else if text == "help" || text == "помощь" || text == "/start" {
				showHelp(ctx, client, msg)
				handled = true
			}
		}

		return nil
	})

	codePrompt := func(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
		fmt.Print("📲 Code: ")
		code, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(code), nil
	}

	if err := client.Run(ctx, func(ctx context.Context) error {
		authClient := client.Auth()

		status, err := authClient.Status(ctx)
		if err != nil {
			fmt.Printf("❌ Auth status error: %v\n", err)
			return err
		}

		if !status.Authorized {
			fmt.Println("[!] Need authentication...")

			if phone == "" {
				reader := bufio.NewReader(os.Stdin)
				fmt.Print("📱 Phone (+xxx): ")
				phoneNumber, _ := reader.ReadString('\n')
				phone = strings.TrimSpace(phoneNumber)

				fmt.Print("🔑 Password (optional): ")
				passwordInput, _ := reader.ReadString('\n')
				password = strings.TrimSpace(passwordInput)
			}

			code, err := authClient.SendCode(ctx, phone, auth.SendCodeOptions{})
			if err != nil {
				return fmt.Errorf("failed to send code: %w", err)
			}
			sentCode := code.(*tg.AuthSentCode)

			receivedCode, err := codePrompt(ctx, sentCode)
			if err != nil {
				return fmt.Errorf("code prompt error: %w", err)
			}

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

			fmt.Println("[✅] Authentication successful!")
} else {
			fmt.Println("[💾] Using saved session")
		}

fmt.Println("📡 Connecting to Telegram...")
	
	var me *tg.User
	var selfErr error
	
	fmt.Println("📥 Getting self info...")

	me, selfErr = client.Self(ctx)
	if selfErr != nil {
		fmt.Printf("❌ Failed to get self: %v\n", selfErr)
		fmt.Println("💡 Deleting session and retrying with new auth...")
		os.Remove(SessionFile)
		hasValidSession = false
		
		authClient := client.Auth()
		if phone == "" {
			reader := bufio.NewReader(os.Stdin)
			fmt.Print("📱 Phone (+xxx): ")
			phoneNumber, _ := reader.ReadString('\n')
			phone = strings.TrimSpace(phoneNumber)
			fmt.Print("🔑 Password (optional): ")
			passwordInput, _ := reader.ReadString('\n')
			password = strings.TrimSpace(passwordInput)
		}
		
		code, codeErr := authClient.SendCode(ctx, phone, auth.SendCodeOptions{})
		if codeErr != nil {
			return fmt.Errorf("failed to send code: %w", codeErr)
		}
		sentCode := code.(*tg.AuthSentCode)
		
		fmt.Print("📲 Code: ")
		receivedCode, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		receivedCode = strings.TrimSpace(receivedCode)
		
		_, signInErr := authClient.SignIn(ctx, phone, receivedCode, sentCode.PhoneCodeHash)
		if signInErr != nil {
			if password != "" {
				_, signInErr = authClient.Password(ctx, password)
				if signInErr != nil {
					return fmt.Errorf("password failed: %w", signInErr)
				}
			} else {
				return fmt.Errorf("sign in failed: %w", signInErr)
			}
		}
		fmt.Println("[✅] Auth OK")
	}
	
	botUserID = me.ID
	fmt.Printf("[%s] ✅ Connected as: %s (@%s) [ID: %d]\n",
		time.Now().Format("2006-01-02T15:04:05"), me.FirstName, me.Username, me.ID)

		modules.LoadAll()
		fmt.Printf("[%s] 📦 Modules loaded: %d\n",
			time.Now().Format("2006-01-02T15:04:05"), modules.GetModuleCount())

		fmt.Printf("\n[%s] ✅ %s v%s ready!\n",
			time.Now().Format("2006-01-02T15:04:05"), BotName, Version)

		go startModuleWatcher(ctx, client)

		<-ctx.Done()
		return nil
	}); err != nil {
		fmt.Printf("❌ Fatal: %v\n", err)
		os.Exit(1)
	}
}

func extractUserID(msg *tg.Message) int64 {
	if msg.FromID == nil {
		return 0
	}
	if pu, ok := msg.FromID.(*tg.PeerUser); ok {
		return int64(pu.UserID)
	}
	return 0
}

func extractChatID(peer tg.PeerClass) int64 {
	if pu, ok := peer.(*tg.PeerUser); ok {
		return int64(pu.UserID)
	}
	if pc, ok := peer.(*tg.PeerChat); ok {
		return int64(pc.ChatID)
	}
	if pch, ok := peer.(*tg.PeerChannel); ok {
		return -int64(pch.ChannelID)
	}
	return 0
}

func getInputPeer(peer tg.PeerClass) tg.InputPeerClass {
	if pu, ok := peer.(*tg.PeerUser); ok {
		return &tg.InputPeerUser{UserID: pu.UserID, AccessHash: 0}
	}
	if pc, ok := peer.(*tg.PeerChat); ok {
		return &tg.InputPeerChat{ChatID: pc.ChatID}
	}
	if pch, ok := peer.(*tg.PeerChannel); ok {
		return &tg.InputPeerChannel{ChannelID: pch.ChannelID, AccessHash: 0}
	}
	return nil
}

func handleModuleMessage(ctx context.Context, client *telegram.Client, msg *tg.Message, text string) bool {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[PANIC RECOVERED] in handleModuleMessage: %v\n", r)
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
					fmt.Printf("[PANIC RECOVERED] in module %s: %v\n", n, r)
				}
			}()
			h, err := m.HandleMessage(ctx, botMsg, text)
			if err == nil && h {
				statsMu.Lock()
				moduleStats[n]++
				statsMu.Unlock()
				handled = true
			}
		}(name, mod)
	}
	return handled
}

func showModules(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	text := "📦 Modules:\n\n"
	allMods := modules.GetAllModules()
	for name, mod := range allMods {
		cmds := mod.GetCommands()
		text += fmt.Sprintf("%s - %d commands\n", name, len(cmds))
	}
	text += fmt.Sprintf("\nTotal: %d modules", len(allMods))

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func showHelp(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	text := fmt.Sprintf("🤖 %s v%s\n\n", BotName, Version)
	text += "Commands:\n\n"

	allMods := modules.GetAllModules()
	for _, mod := range allMods {
		cmds := mod.GetCommands()
		if len(cmds) > 0 {
			text += fmt.Sprintf("📦 %s:\n", mod.GetName())
			for _, cmd := range cmds {
				text += fmt.Sprintf("  • %s\n", cmd)
			}
			text += "\n"
		}
	}

	text += "System:\n"
	text += "• modules - module list\n"
	text += "• reload [name] - reload module\n"
	text += "• reload all - reload all\n"
	text += "• stats - usage statistics"

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func showStats(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	statsMu.RLock()
	defer statsMu.RUnlock()

	text := "📊 Statistics:\n\n"
	for name, count := range moduleStats {
		text += fmt.Sprintf("• %s: %d\n", name, count)
	}

	uptime := time.Now().UnixMilli() - startTime
	hours := uptime / 3600000
	mins := (uptime % 3600000) / 60000

	text += fmt.Sprintf("\n⏱ Uptime: %dh %dm", hours, mins)
	text += fmt.Sprintf("\n📦 Modules: %d", modules.GetModuleCount())

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func reloadModule(ctx context.Context, client *telegram.Client, msg *tg.Message, name string) {
	success := modules.ReloadModule(name)
	text := fmt.Sprintf("%s Reloaded: %s", map[bool]string{true: "✅", false: "❌"}[success], name)

	sender := message.NewSender(client.API())
	peer := getInputPeer(msg.PeerID)
	if peer != nil {
		sender.To(peer).StyledText(ctx, styling.Plain(text))
	}
}

func reloadAllModules(ctx context.Context, client *telegram.Client, msg *tg.Message) {
	modules.ReloadAll()
	text := fmt.Sprintf("✅ Reloaded %d modules", modules.GetModuleCount())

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

func startModuleWatcher(ctx context.Context, client *telegram.Client) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			modules.CheckNewModules()
		}
	}
}