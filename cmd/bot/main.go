package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/joho/godotenv/autoload"

	"github.com/bdtfs/tg-bot-template/internal/di"
)

var (
	appVersion = "v0.0.0"
	gitHash    = "unknown"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	slog.Info("starting bot", "version", appVersion, "commit", gitHash)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := di.Run(ctx); err != nil {
		slog.Error("bot run failed", "error", err)
		os.Exit(1)
	}
}
