package di

import (
	"context"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	acknowledge_unknown_callback "github.com/bdtfs/go-tg-bot-template/internal/handler/acknowledge-unknown-callback"
	cancel_action "github.com/bdtfs/go-tg-bot-template/internal/handler/cancel-action"
	confirm_action "github.com/bdtfs/go-tg-bot-template/internal/handler/confirm-action"
	echo_message "github.com/bdtfs/go-tg-bot-template/internal/handler/echo-message"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/help"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/ping"
	select_option "github.com/bdtfs/go-tg-bot-template/internal/handler/select-option"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/start"
	"github.com/bdtfs/go-tg-bot-template/internal/pkg/usecase/conversation"
	telegramruntime "github.com/bdtfs/go-tg-bot-template/internal/runtime/telegram"
)

type telegramClient interface {
	Run(ctx context.Context, handler deps.UpdateHandler) error
	Send(ctx context.Context, message deps.OutboundMessage) error
	AnswerCallback(ctx context.Context, callbackID, text string) error
	Edit(ctx context.Context, chatID int64, messageID int, text string) error
}

type container struct {
	client  telegramClient
	runtime *telegramruntime.Runtime
}

func newContainer(client telegramClient) (*container, error) {
	uc := conversation.New()
	startHandler := start.New(client, uc)
	helpHandler := help.New(client, uc)
	pingHandler := ping.New(client, uc)
	echoMessageHandler := echo_message.New(client, uc)
	selectOptionHandler := select_option.New(client, uc)
	confirmActionHandler := confirm_action.New(client, uc)
	cancelActionHandler := cancel_action.New(client, uc)
	unknownCallbackHandler := acknowledge_unknown_callback.New(client)

	runtime, err := telegramruntime.New(telegramruntime.Routes{
		Start:                      startHandler.Handle,
		Help:                       helpHandler.Handle,
		Ping:                       pingHandler.Handle,
		EchoMessage:                echoMessageHandler.Handle,
		SelectOption:               selectOptionHandler.Handle,
		ConfirmAction:              confirmActionHandler.Handle,
		CancelAction:               cancelActionHandler.Handle,
		AcknowledgeUnknownCallback: unknownCallbackHandler.Handle,
	})
	if err != nil {
		return nil, err
	}
	return &container{client: client, runtime: runtime}, nil
}

func (c *container) run(ctx context.Context) error {
	return c.client.Run(ctx, c.runtime.Handle)
}
