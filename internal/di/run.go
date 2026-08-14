package di

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/bdtfs/go-tg-bot-template/internal/config"
	telegramclient "github.com/bdtfs/go-tg-bot-template/internal/pkg/clients/telegram"
)

type configLoader func() (config.Config, error)

type clientFactory func(config.Config, *slog.Logger) (telegramClient, error)

func Run(ctx context.Context, version, commit string) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger.InfoContext(ctx, "starting bot", "version", version, "commit", commit)
	return run(ctx, logger, config.New, func(cfg config.Config, logger *slog.Logger) (telegramClient, error) {
		return telegramclient.New(cfg.TelegramBotToken, telegramclient.Config{
			WebhookURL: cfg.WebhookURL,
			Port:       cfg.Port,
		}, logger)
	})
}

func run(ctx context.Context, logger *slog.Logger, loadConfig configLoader, newClient clientFactory) error {
	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	client, err := newClient(cfg, logger)
	if err != nil {
		return fmt.Errorf("build Telegram client: %w", err)
	}
	container, err := newContainer(client)
	if err != nil {
		return fmt.Errorf("compose bot: %w", err)
	}
	return container.run(ctx)
}
