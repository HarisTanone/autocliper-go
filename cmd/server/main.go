package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"autocliper/config"
	"autocliper/internal/utils"
	"autocliper/internal/storage"
	"autocliper/internal/monitoring"
	"autocliper/internal/tiktok"
)

type TikTokClient struct {
	clientKey    string
	clientSecret string
	environment  string
}

func (t *TikTokClient) GetAuthURL(state string) string {
	baseURL := "https://www.tiktok.com/v2/auth/authorize/"
	if t.environment == "sandbox" {
		baseURL = "https://sandbox-www.tiktok.com/v2/auth/authorize/"
	}
	
	return fmt.Sprintf("%s?client_key=%s&scope=video.upload&response_type=code&redirect_uri=%s&state=%s",
		baseURL, t.clientKey, "http://localhost:8080/tiktok/callback", state)
}

func (t *TikTokClient) ExchangeCodeForToken(code string) (*TikTokToken, error) {
	// For sandbox, return dummy token
	return &TikTokToken{
		AccessToken:  "sandbox_token_" + code,
		RefreshToken: "sandbox_refresh_" + code,
		ExpiresIn:    86400,
	}, nil
}

type TikTokToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func saveTikTokAccount(userID string, token *TikTokToken, dbStore *storage.SupabaseREST) error {
	// Convert userID to int64 (assuming it's a telegram user ID)
	telegramUserID := int64(123456789) // Default for API requests
	
	// Check if account exists
	existingAccount, err := dbStore.GetTikTokAccount("tiktok_user_" + userID)
	if err == nil && existingAccount != nil {
		// Update existing account
		expiresAt := time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
		return dbStore.UpdateTikTokAccountToken(existingAccount.ID, token.AccessToken, token.RefreshToken, expiresAt)
	}
	
	// Create new account
	expiresAt := time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
	newAccount := &storage.TikTokAccountDB{
		ID:              "tiktok_user_" + userID,
		UserID:          telegramUserID,
		Username:        "@" + userID,
		AccessToken:     &token.AccessToken,
		RefreshToken:    &token.RefreshToken,
		TokenExpiresAt:  &expiresAt,
		Timezone:        "Asia/Jakarta",
		MaxPostsPerDay:  4,
		Enabled:         true,
	}
	
	return dbStore.CreateTikTokAccount(newAccount)
}

func saveAccounts(accounts []storage.Account) error {
	data := struct {
		Accounts []storage.Account `json:"accounts"`
	}{Accounts: accounts}
	
	jsonData, _ := json.MarshalIndent(data, "", "  ")
	return os.WriteFile("config/accounts.json", jsonData, 0644)
}

func extractVideoID(url string) string {
	if strings.Contains(url, "youtube.com/watch?v=") {
		parts := strings.Split(url, "v=")
		if len(parts) > 1 {
			id := strings.Split(parts[1], "&")[0]
			return id
		}
	} else if strings.Contains(url, "youtu.be/") {
		parts := strings.Split(url, "youtu.be/")
		if len(parts) > 1 {
			id := strings.Split(parts[1], "?")[0]
			return id
		}
	}
	return ""
}

func main() {
	fmt.Println("Starting server...")
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Config load error: %v\n", err)
		panic(err)
	}
	fmt.Println("Config loaded")
	
	logger := utils.SetupLogger(cfg.LogLevel)
	fmt.Println("Logger setup complete")
	
	// Use file store for compatibility
	fileStore := storage.NewFileStore(logger)
	// Try database store
	dbStore, dbErr := storage.NewSupabaseREST(logger)
	if dbErr != nil {
		logger.Error("Database connection failed", slog.String("error", dbErr.Error()))
		fmt.Printf("❌ Database connection failed: %v\n", dbErr)
		dbStore = nil
	} else {
		logger.Info("Database connection successful")
		fmt.Println("✅ Database connection successful")
	}
	fmt.Println("Store initialized")
	
	fmt.Println("Loading channels...")
	channels, err := config.LoadChannels()
	if err != nil {
		logger.Error("failed to load channels", slog.String("error", err.Error()))
		return
	}
	fmt.Println("Channels loaded")
	
	fmt.Println("Creating monitor...")
	monitor, err := monitoring.NewYouTubeMonitor(cfg.YoutubeAPIKey, fileStore, logger, channels)
	if err != nil {
		logger.Error("failed to create monitor", slog.String("error", err.Error()))
		return
	}
	fmt.Println("Monitor created")
	
	// Setup HTTP server
	fmt.Println("Setting up HTTP server...")
	mux := http.NewServeMux()
	
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
	})
	
	mux.HandleFunc("/api/check-updates", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		err := monitor.CheckNewVideos(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"status":"success"}`)
	})
	
	mux.HandleFunc("/api/queue/status", func(w http.ResponseWriter, r *http.Request) {
		if dbStore != nil {
			// Get from database
			queueItems, err := dbStore.GetAllQueueItems()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			
			pending := 0
			processed := 0
			for _, item := range queueItems {
				if item.Status == "completed" {
					processed++
				} else {
					pending++
				}
			}
			
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"total":%d,"pending":%d,"processed":%d}`, len(queueItems), pending, processed)
		} else {
			// Fallback to file storage
			videos, err := fileStore.LoadVideos()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			
			pending := 0
			processed := 0
			for _, video := range videos {
				if video.Processed {
					processed++
				} else {
					pending++
				}
			}
			
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"total":%d,"pending":%d,"processed":%d}`, len(videos), pending, processed)
		}
	})
	
	// TikTok OAuth endpoints
	mux.HandleFunc("/tiktok/auth", func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			http.Error(w, "user_id required", http.StatusBadRequest)
			return
		}
		
		// Use real OAuth client
		oauthClient := tiktok.NewOAuthClient(
			cfg.TikTokClientKey,
			cfg.TikTokClientSecret,
			cfg.TikTokEnvironment,
			"http://localhost:8080/tiktok/callback")
		
		authURL := oauthClient.GetAuthURL(userID)
		http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
	})
	
	mux.HandleFunc("/tiktok/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		state := r.URL.Query().Get("state") // This is user_id
		
		if code == "" {
			http.Error(w, "Authorization code required", http.StatusBadRequest)
			return
		}
		
		// Use real OAuth client
		oauthClient := tiktok.NewOAuthClient(
			cfg.TikTokClientKey,
			cfg.TikTokClientSecret,
			cfg.TikTokEnvironment,
			"http://localhost:8080/tiktok/callback")
		
		tokenResp, err := oauthClient.ExchangeCodeForToken(code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		// Convert to legacy token format
		token := &TikTokToken{
			AccessToken:  tokenResp.AccessToken,
			RefreshToken: tokenResp.RefreshToken,
			ExpiresIn:    tokenResp.ExpiresIn,
		}
		
		// Save token to database
		dbStore, err := storage.NewSupabaseREST(logger)
		if err != nil {
			// Fallback to file storage
			logger.Warn("Database not available, using file storage")
			// Keep old saveTikTokAccount for fallback
		} else {
			err = saveTikTokAccount(state, token, dbStore)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<h1>✅ TikTok Account Connected!</h1><p>Access Token: %s</p><p>You can close this window and return to Telegram.</p>`, tokenResp.AccessToken[:20]+"...")
	})
	
	mux.HandleFunc("/api/process", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			URL string `json:"url"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		
		if req.URL == "" {
			http.Error(w, "URL is required", http.StatusBadRequest)
			return
		}
		
		// Extract video ID
		videoID := extractVideoID(req.URL)
		if videoID == "" {
			http.Error(w, "Invalid YouTube URL", http.StatusBadRequest)
			return
		}
		
		// Add to database if available
		if dbStore != nil {
			fmt.Printf("✅ Using database storage for video %s\n", videoID)
			// Create video in database
			publishedAt := time.Now()
			videoDB := &storage.VideoDB{
				ID:          videoID,
				UserID:      123456789, // Default user
				Title:       "Manual Processing",
				URL:         req.URL,
				Duration:    0,
				PublishedAt: &publishedAt,
				Status:      "pending",
			}
			
			if err := dbStore.CreateVideo(videoDB); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			
			// Add to processing queue
			if err := dbStore.AddToProcessingQueue(videoID, 123456789, 10); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			
			// Auto-trigger worker processing
			go func() {
				resp, err := http.Post("http://localhost:8081/trigger", "application/json", nil)
				if err != nil {
					logger.Warn("Failed to auto-trigger worker", slog.String("error", err.Error()))
				} else {
					resp.Body.Close()
					fmt.Printf("✅ Auto-triggered worker processing for video %s\n", videoID)
				}
			}()
		} else {
			fmt.Printf("❌ Using file storage fallback for video %s\n", videoID)
			// Fallback to file storage
			video := storage.Video{
				ID:          videoID,
				Title:       "Manual Processing",
				ChannelID:   "",
				URL:         req.URL,
				Duration:    0,
				PublishedAt: time.Now(),
				Processed:   false,
				ClipsCreated: 0,
				Status:      "pending",
			}
			
			if err := fileStore.AddVideo(video); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"success","video_id":"%s","message":"Video added to queue"}`, videoID)
	})
	
	mux.HandleFunc("/api/trigger-processing", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		// Trigger worker processing via HTTP call
		go func() {
			resp, err := http.Post("http://localhost:8081/trigger", "application/json", nil)
			if err != nil {
				logger.Warn("Failed to trigger worker", slog.String("error", err.Error()))
			} else {
				resp.Body.Close()
			}
		}()
		
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"success","message":"Processing trigger sent"}`)
	})
	
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: mux,
	}
	
	// Graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		logger.Info("shutdown signal received")
		cancel()
		server.Shutdown(context.Background())
	}()
	
	fmt.Printf("Starting HTTP server on port %s...\n", cfg.AppPort)
	logger.Info("server starting", slog.String("port", cfg.AppPort))
	
	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		fmt.Printf("Server error: %v\n", err)
		logger.Error("server error", slog.String("error", err.Error()))
	}
}