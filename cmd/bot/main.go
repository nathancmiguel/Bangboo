package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nathancmiguel/Bangboo/internal/bot"
	"github.com/nathancmiguel/Bangboo/internal/config"
	"github.com/nathancmiguel/Bangboo/internal/data"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	appData, err := data.Load("data")
	if err != nil {
		logger.Error("failed to load data files", slog.Any("error", err))
		os.Exit(1)
	}

	b, err := bot.New(cfg, appData, logger)
	if err != nil {
		logger.Error("failed to initialize bot", slog.Any("error", err))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := b.Start(ctx); err != nil {
		logger.Error("failed to start bot", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("press CTRL-C to exit")
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	b.Close(shutdownCtx)
}
