package di

import (
	"context"
	"fmt"

	"github.com/bdtfs/tg-bot-template/internal/config"
	callbackhandler "github.com/bdtfs/tg-bot-template/internal/handler/callback"
	helphandler "github.com/bdtfs/tg-bot-template/internal/handler/help"
	messagehandler "github.com/bdtfs/tg-bot-template/internal/handler/message"
	pinghandler "github.com/bdtfs/tg-bot-template/internal/handler/ping"
	starthandler "github.com/bdtfs/tg-bot-template/internal/handler/start"
	telegramclient "github.com/bdtfs/tg-bot-template/internal/pkg/clients/telegram"
	"github.com/bdtfs/tg-bot-template/internal/pkg/usecase/reply"
	telegramruntime "github.com/bdtfs/tg-bot-template/internal/runtime/telegram"
)

type Container struct {
	start    *starthandler.Handler
	help     *helphandler.Handler
	ping     *pinghandler.Handler
	message  *messagehandler.Handler
	callback *callbackhandler.Handler
}

func New(client *telegramclient.Client) *Container {
	uc := reply.New()
	return &Container{
		start:    starthandler.New(client, uc),
		help:     helphandler.New(client, uc),
		ping:     pinghandler.New(client, uc),
		message:  messagehandler.New(client, uc),
		callback: callbackhandler.New(client, uc),
	}
}

func Run(ctx context.Context) error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	client, err := telegramclient.New(cfg.TelegramBotToken)
	if err != nil {
		return err
	}
	return telegramruntime.New(client.API(), cfg.WebhookURL, cfg.Port, New(client)).Run(ctx)
}

func (c *Container) Start(ctx context.Context, chatID int64, firstName string) error {
	return c.start.Handle(ctx, chatID, firstName)
}

func (c *Container) Help(ctx context.Context, chatID int64) error {
	return c.help.Handle(ctx, chatID)
}

func (c *Container) Ping(ctx context.Context, chatID int64) error {
	return c.ping.Handle(ctx, chatID)
}

func (c *Container) Message(ctx context.Context, chatID int64, text string) error {
	return c.message.Handle(ctx, chatID, text)
}

func (c *Container) Callback(ctx context.Context, input callbackhandler.Input) error {
	return c.callback.Handle(ctx, input)
}
