package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/config"
)

func TestNewRequiresToken(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	_, err := config.New()
	require.EqualError(t, err, "TELEGRAM_BOT_TOKEN is required")
}

func TestNewPreservesDefaults(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "token")
	t.Setenv("WEBHOOK_URL", "")
	t.Setenv("PORT", "")
	got, err := config.New()
	require.NoError(t, err)
	require.Equal(t, config.Config{TelegramBotToken: "token", Port: "8443"}, got)
}

func TestNewReadsWebhookConfiguration(t *testing.T) {
	t.Setenv("TELEGRAM_BOT_TOKEN", "token")
	t.Setenv("WEBHOOK_URL", "https://example.com")
	t.Setenv("PORT", "9443")
	got, err := config.New()
	require.NoError(t, err)
	require.Equal(t, config.Config{
		TelegramBotToken: "token",
		WebhookURL:       "https://example.com",
		Port:             "9443",
	}, got)
}
