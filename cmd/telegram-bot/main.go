package main

import (
	"autocliper/config"
	"autocliper/internal/telegram"
	"autocliper/internal/utils"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	logger := utils.SetupLogger(cfg.LogLevel)
	
	bot, err := telegram.NewBot(cfg.TelegramBotToken, logger)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	logger.Info("Starting Telegram bot...")
	if err := bot.Start(); err != nil {
		log.Fatal("Bot error:", err)
	}
}