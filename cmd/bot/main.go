package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/nullphosphor/my-own-tutor-english-bot/internal/config"
	"github.com/nullphosphor/my-own-tutor-english-bot/internal/logger"
	"github.com/nullphosphor/my-own-tutor-english-bot/internal/repository"
	"github.com/nullphosphor/my-own-tutor-english-bot/internal/telegram"
)

func main() {
	cfg := config.NewConfigMust()
	time.Local = &cfg.Timezone

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()

	logger, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		log.Fatalf("create logger: %v", err)
	}
	defer logger.Close()

	logger.Debug("application time zone", slog.Any("zone", time.Local))

	logger.Info("initializing postgresql")
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to initializing pool", "err", err)
	}
	defer pool.Close()

	logger.Info("initializing telegram bot")
	bot, err := telegram.NewBot(cfg.Token)
	if err != nil {
		slog.Error("failed to initializing bot", "err", err)
	}

	bot.RegisterHandlers(
		cfg.AdminTelegramID,
	)

	bot.Start()
}
