package di //nolint:testpackage // Private composition seams are verified without exporting test APIs.

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/config"
	"github.com/bdtfs/go-tg-bot-template/internal/deps"
)

var (
	errConfig = errors.New("config")
	errClient = errors.New("client")
)

type clientStub struct {
	message deps.OutboundMessage
	update  deps.Update
}

func (c *clientStub) Run(ctx context.Context, handler deps.UpdateHandler) error {
	return handler(ctx, c.update)
}

func (c *clientStub) Send(_ context.Context, message deps.OutboundMessage) error {
	c.message = message
	return nil
}

func (c *clientStub) AnswerCallback(context.Context, string, string) error { return nil }

func (c *clientStub) Edit(context.Context, int64, int, string) error { return nil }

func TestRunComposesRuntimeHandlersAndUseCase(t *testing.T) {
	client := &clientStub{update: deps.Update{Message: &deps.Message{
		ChatID: 42, FirstName: "Ada", IsCommand: true, Command: "start",
	}}}
	err := run(
		context.Background(),
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		func() (config.Config, error) { return config.Config{TelegramBotToken: "token"}, nil },
		func(config.Config, *slog.Logger) (telegramClient, error) { return client, nil },
	)
	require.NoError(t, err)
	require.Equal(t, deps.OutboundMessage{
		ChatID: 42,
		Text:   "Hello, Ada!\n\nI'm your bot. Use /help or pick an option.",
		Buttons: [][]deps.Button{{
			{Text: "Option A", Data: "cmd_option_a"},
			{Text: "Option B", Data: "cmd_option_b"},
		}},
	}, client.message)
}

func TestRunWrapsConfigError(t *testing.T) {
	err := run(
		context.Background(),
		slog.Default(),
		func() (config.Config, error) { return config.Config{}, errConfig },
		func(config.Config, *slog.Logger) (telegramClient, error) { return nil, errClient },
	)
	require.ErrorIs(t, err, errConfig)
}

func TestRunWrapsClientError(t *testing.T) {
	err := run(
		context.Background(),
		slog.Default(),
		func() (config.Config, error) { return config.Config{}, nil },
		func(config.Config, *slog.Logger) (telegramClient, error) { return nil, errClient },
	)
	require.ErrorIs(t, err, errClient)
}
