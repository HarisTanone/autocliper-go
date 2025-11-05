package telegram

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Bot struct {
	token        string
	logger       *slog.Logger
	sessions     map[int64]*UserSession
	lastUpdateID int
}

type UserSession struct {
	TelegramID      int64     `json:"telegram_id"`
	SelectedAccount string    `json:"selected_account"`
	CurrentVideo    string    `json:"current_video"`
	Step           string    `json:"step"`
	LastActivity   time.Time `json:"last_activity"`
}

type Update struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		MessageID int `json:"message_id"`
		From      struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"from"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		Text string `json:"text"`
	} `json:"message"`
}

func NewBot(token string, logger *slog.Logger) (*Bot, error) {
	return &Bot{
		token:    token,
		logger:   logger,
		sessions: make(map[int64]*UserSession),
	}, nil
}

func (b *Bot) Start() error {
	b.logger.Info("Telegram bot started", slog.String("token", b.token[:10]+"..."))
	
	offset := 0
	for {
		updates, err := b.getUpdates(offset)
		if err != nil {
			b.logger.Error("Failed to get updates", slog.String("error", err.Error()))
			time.Sleep(5 * time.Second)
			continue
		}

		for _, update := range updates {
			offset = update.UpdateID + 1
			
			// Skip if we've already processed this update
			if update.UpdateID <= b.lastUpdateID {
				continue
			}
			b.lastUpdateID = update.UpdateID
			
			b.handleUpdate(update) // Remove goroutine to prevent race conditions
		}

		time.Sleep(1 * time.Second)
	}
}

func (b *Bot) getUpdates(offset int) ([]Update, error) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?offset=%d", b.token, offset)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		OK     bool     `json:"ok"`
		Result []Update `json:"result"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Result, nil
}

func (b *Bot) handleUpdate(update Update) {
	userID := update.Message.From.ID
	text := update.Message.Text
	
	b.logger.Info("Received message",
		slog.Int64("user_id", userID),
		slog.String("text", text))

	session := b.getOrCreateSession(userID)
	
	// Handle commands
	if text == "/start" {
		session.Step = "account_select"
		session.SelectedAccount = ""
		session.CurrentVideo = ""
		b.handleStart(userID)
		return
	}
	
	if text == "/progress" {
		b.handleProgress(userID)
		return
	}
	
	if text == "/schedule" {
		b.handleSchedule(userID)
		return
	}
	
	if text == "/connect" {
		b.handleConnect(userID)
		return
	}
	
	// Handle user input based on session step
	if session.Step == "account_select" {
		b.handleAccountSelect(userID, text)
		return
	}
	
	if session.Step == "url_input" {
		b.handleURLInput(userID, text)
		return
	}
	
	// Default case
	b.sendMessage(userID, "❌ Unknown command. Use /start to begin.")
}

func (b *Bot) getOrCreateSession(userID int64) *UserSession {
	if session, exists := b.sessions[userID]; exists {
		session.LastActivity = time.Now()
		return session
	}
	
	session := &UserSession{
		TelegramID:   userID,
		Step:        "start",
		LastActivity: time.Now(),
	}
	b.sessions[userID] = session
	return session
}

func (b *Bot) sendMessage(chatID int64, text string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", b.token)
	
	payload := map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
		"parse_mode": "HTML",
	}
	
	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", strings.NewReader(string(jsonData)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	return nil
}