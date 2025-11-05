package telegram

import (
	"autocliper/config"
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func (b *Bot) handleStart(userID int64) {
	// Load TikTok accounts
	accounts, err := config.LoadAccounts()
	if err != nil {
		b.sendMessage(userID, "❌ Failed to load accounts")
		return
	}
	
	message := "🎬 <b>AutoCliperBot - TikTok Content Creator</b>\n\n"
	message += "Step 1: Select your TikTok account\n\n"
	
	for i, account := range accounts {
		if account.Enabled {
			message += fmt.Sprintf("[%d] <b>%s</b>\n", i+1, account.Username)
			message += fmt.Sprintf("    📊 %s\n", strings.Join(account.Topics, ", "))
			message += fmt.Sprintf("    ⏰ Max posts: %d/day\n\n", account.MaxPostsPerDay)
		}
	}
	
	message += "Reply with number (1-" + strconv.Itoa(len(accounts)) + ")\n\n"
	message += "🔗 Need to connect new TikTok account? Use /connect"
	
	b.sendMessage(userID, message)
}

func (b *Bot) handleAccountSelect(userID int64, text string) {
	session := b.sessions[userID]
	
	accounts, err := config.LoadAccounts()
	if err != nil {
		b.sendMessage(userID, "❌ Failed to load accounts")
		return
	}
	
	choice, err := strconv.Atoi(text)
	if err != nil || choice < 1 || choice > len(accounts) {
		b.sendMessage(userID, "❌ Invalid choice. Please select a valid number.")
		return
	}
	
	selectedAccount := accounts[choice-1]
	session.SelectedAccount = selectedAccount.ID
	session.Step = "url_input"
	
	message := fmt.Sprintf("✅ Selected: <b>%s</b>\n\n", selectedAccount.Username)
	message += "Now send YouTube URL to process\n"
	message += "Format: https://youtube.com/watch?v=VIDEO_ID"
	
	b.sendMessage(userID, message)
	
	b.logger.Info("Account selected",
		slog.Int64("user_id", userID),
		slog.String("account", selectedAccount.Username))
}

func (b *Bot) handleURLInput(userID int64, text string) {
	session := b.sessions[userID]
	
	// Validate YouTube URL
	videoID := b.extractVideoID(text)
	if videoID == "" {
		b.sendMessage(userID, "❌ Invalid YouTube URL\nPlease use format: https://youtube.com/watch?v=VIDEO_ID")
		return
	}
	
	session.CurrentVideo = videoID
	
	// Send to API
	err := b.sendToAPI(text, userID, session.SelectedAccount)
	if err != nil {
		b.sendMessage(userID, "❌ Failed to process video: "+err.Error())
		return
	}
	
	message := fmt.Sprintf("✅ Video queued for processing!\n\n")
	message += fmt.Sprintf("📺 Video ID: <code>%s</code>\n", videoID)
	message += fmt.Sprintf("🎯 Account: <b>%s</b>\n", session.SelectedAccount)
	message += fmt.Sprintf("🔄 Processing... Track progress: /progress\n\n")
	message += "⏱️ Estimated time: 2-3 minutes"
	
	b.sendMessage(userID, message)
	
	// Start monitoring progress
	go b.monitorProgress(userID, videoID)
	
	b.logger.Info("Video queued",
		slog.Int64("user_id", userID),
		slog.String("video_id", videoID),
		slog.String("account", session.SelectedAccount))
}

func (b *Bot) handleProgress(userID int64) {
	session := b.sessions[userID]
	
	if session.CurrentVideo == "" {
		b.sendMessage(userID, "❌ No video being processed. Use /start to begin.")
		return
	}
	
	// Get queue status from API
	resp, err := http.Get("http://localhost:8080/api/queue/status")
	if err != nil {
		b.sendMessage(userID, "❌ Failed to get status")
		return
	}
	defer resp.Body.Close()
	
	var status struct {
		Total     int `json:"total"`
		Pending   int `json:"pending"`
		Processed int `json:"processed"`
	}
	
	json.NewDecoder(resp.Body).Decode(&status)
	
	message := fmt.Sprintf("🔄 <b>Processing Status</b>\n\n")
	message += fmt.Sprintf("📺 Video ID: <code>%s</code>\n", session.CurrentVideo)
	message += fmt.Sprintf("🎯 Account: <b>%s</b>\n\n", session.SelectedAccount)
	message += fmt.Sprintf("📊 Queue Status:\n")
	message += fmt.Sprintf("• Total: %d videos\n", status.Total)
	message += fmt.Sprintf("• Pending: %d videos\n", status.Pending)
	message += fmt.Sprintf("• Processed: %d videos\n\n", status.Processed)
	message += "⏳ Check again in 1 minute..."
	
	b.sendMessage(userID, message)
}

func (b *Bot) handleConnect(userID int64) {
	authURL := fmt.Sprintf("http://localhost:8080/tiktok/auth?user_id=%d", userID)
	
	message := "🔗 <b>Connect Your TikTok Account</b>\n\n"
	message += "Click the link below to connect your TikTok account:\n\n"
	message += fmt.Sprintf("<a href=\"%s\">Connect TikTok Account</a>\n\n", authURL)
	message += "After connecting, you can use your account for posting."
	
	b.sendMessage(userID, message)
}

func (b *Bot) handleSchedule(userID int64) {
	session := b.sessions[userID]
	
	if session.CurrentVideo == "" {
		b.sendMessage(userID, "❌ No active video. Use /start to begin.")
		return
	}
	
	message := "📅 <b>Scheduled Posts</b>\n\n"
	message += fmt.Sprintf("📺 Video ID: <code>%s</code>\n", session.CurrentVideo)
	message += fmt.Sprintf("🎯 Account: <b>%s</b>\n\n", session.SelectedAccount)
	
	// Show next 5 posting times (18 minute intervals)
	startTime := time.Now().Add(18 * time.Minute)
	message += "<b>Upcoming Posts:</b>\n"
	
	for i := 0; i < 5; i++ {
		postTime := startTime.Add(time.Duration(i) * 18 * time.Minute)
		message += fmt.Sprintf("• Clip %d: %s ⏳\n", i+1, postTime.Format("15:04 (Jan 2)"))
	}
	
	message += "\n⏰ <b>Interval:</b> 18 minutes\n"
	message += "✅ <b>Status:</b> Auto-posting enabled"
	
	b.sendMessage(userID, message)
}

func (b *Bot) createAutoSchedule(userID int64, videoID, accountID string) {
	b.logger.Info("Creating auto-schedule",
		slog.Int64("user_id", userID),
		slog.String("video_id", videoID),
		slog.String("account_id", accountID),
		slog.String("interval", "18 minutes"))
	
	// Create actual schedule entries
	scheduleData := struct {
		Posts []ScheduledPost `json:"posts"`
	}{}
	
	// Create 5 scheduled posts (18 minute intervals)
	startTime := time.Now().Add(18 * time.Minute)
	for i := 0; i < 5; i++ {
		post := ScheduledPost{
			ID:             fmt.Sprintf("post_%s_%d", videoID, i+1),
			VideoID:        videoID,
			ClipID:         i + 1,
			AccountID:      accountID,
			TelegramUserID: userID,
			ScheduledTime:  startTime.Add(time.Duration(i) * 18 * time.Minute),
			Status:         "pending",
			ClipPath:       fmt.Sprintf("data/temp/clip_%d.mp4", i+1),
			Caption:        fmt.Sprintf("Auto-generated caption for clip %d", i+1),
		}
		scheduleData.Posts = append(scheduleData.Posts, post)
	}
	
	// Save to scheduled_posts.json
	jsonData, _ := json.Marshal(scheduleData)
	os.WriteFile("data/scheduled_posts.json", jsonData, 0644)
	
	b.logger.Info("📅 AUTO-SCHEDULE CREATED",
		slog.String("video_id", videoID),
		slog.String("account", accountID),
		slog.Int("total_posts", len(scheduleData.Posts)))
}

type ScheduledPost struct {
	ID            string    `json:"id"`
	VideoID       string    `json:"video_id"`
	ClipID        int       `json:"clip_id"`
	AccountID     string    `json:"account_id"`
	TelegramUserID int64    `json:"telegram_user_id"`
	ScheduledTime time.Time `json:"scheduled_time"`
	Status        string    `json:"status"`
	ClipPath      string    `json:"clip_path"`
	Caption       string    `json:"caption"`
}

func (b *Bot) extractVideoID(url string) string {
	patterns := []string{
		`youtube\.com/watch\?v=([^&]+)`,
		`youtu\.be/([^?]+)`,
		`youtube\.com/watch\?.*v=([^&]+)`,
	}
	
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(url)
		if len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}

func (b *Bot) sendToAPI(url string, telegramID int64, accountID string) error {
	payload := map[string]interface{}{
		"url": url,
		"telegram_user_id": telegramID,
		"selected_account": accountID,
	}
	
	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post("http://localhost:8080/api/process", 
		"application/json", bytes.NewReader(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		return fmt.Errorf("API error: %d", resp.StatusCode)
	}
	
	return nil
}

func (b *Bot) monitorProgress(userID int64, videoID string) {
	session := b.sessions[userID]
	
	// Wait for processing to complete
	for i := 0; i < 30; i++ { // Max 30 minutes
		time.Sleep(1 * time.Minute)
		
		// Check if video is processed (simplified check)
		resp, err := http.Get("http://localhost:8080/api/queue/status")
		if err != nil {
			continue
		}
		
		var status struct {
			Pending int `json:"pending"`
		}
		json.NewDecoder(resp.Body).Decode(&status)
		resp.Body.Close()
		
		if status.Pending == 0 {
			// Processing complete, auto-schedule with 18 minute intervals
			session.Step = "completed"
			
			// Auto-create schedule with 18 minute intervals
			b.createAutoSchedule(userID, session.CurrentVideo, session.SelectedAccount)
			
			message := "✅ <b>Processing Complete!</b>\n\n"
			message += "🎬 5 clips ready with modern subtitles\n\n"
			message += "⏰ <b>Auto-Schedule: 18 minute intervals</b>\n"
			message += "📅 Posting starts in 18 minutes\n"
			message += "🎯 Account: <b>" + session.SelectedAccount + "</b>\n\n"
			message += "📊 Use /schedule to view upcoming posts"
			
			b.sendMessage(userID, message)
			break
		}
	}
}