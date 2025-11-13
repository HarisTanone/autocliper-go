package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	"autocliper/config"
	"autocliper/internal/utils"
	"autocliper/internal/storage"
	"autocliper/internal/monitoring"
	"autocliper/internal/subtitle"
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
	
	// Use database store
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
	monitor, err := monitoring.NewYouTubeMonitorDB(cfg.YoutubeAPIKey, nil, logger, channels)
	if err != nil {
		logger.Error("failed to create monitor", slog.String("error", err.Error()))
		return
	}
	fmt.Println("Monitor created")
	
	// Initialize style manager
	styleManager := subtitle.NewStyleManager()
	if err := styleManager.LoadPresetsFromFile(); err != nil {
		logger.Warn("failed to load style presets, using defaults", slog.String("error", err.Error()))
	}
	fmt.Println("Style manager initialized")
	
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
			// No database available
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"total":0,"pending":0,"processed":0}`)
		}
	})
	

	
	mux.HandleFunc("/api/process", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req subtitle.ProcessingRequest
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		
		if req.URL == "" {
			http.Error(w, "URL is required", http.StatusBadRequest)
			return
		}
		
		// Get the style to use for processing
		usedStyle := styleManager.GetStyleForProcessing(req)
		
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
			fmt.Printf("❌ Database not available for video %s\n", videoID)
			http.Error(w, "Database not available", http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		response := subtitle.ProcessingResult{
			VideoID:   videoID,
			UsedStyle: usedStyle,
			Status:    "queued",
		}
		json.NewEncoder(w).Encode(response)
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
	
	// Style management endpoints
	mux.HandleFunc("/api/styles", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get all style presets
			presets := styleManager.GetAllPresets()
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(presets)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	
	mux.HandleFunc("/api/styles/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get specific style preset by ID
			idStr := strings.TrimPrefix(r.URL.Path, "/api/styles/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid style ID", http.StatusBadRequest)
				return
			}
			
			preset, err := styleManager.GetPresetByID(id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(preset)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	
	mux.HandleFunc("/api/styles/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			Title string                `json:"title"`
			Desc  string                `json:"desc"`
			Style subtitle.CaptionStyle `json:"style"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		
		if req.Title == "" {
			http.Error(w, "Title is required", http.StatusBadRequest)
			return
		}
		
		newPreset, err := styleManager.SaveStyleAsPreset(req.Title, req.Desc, req.Style)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(newPreset)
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