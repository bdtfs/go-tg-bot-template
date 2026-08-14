package telegram

import (
	"context"
	"errors"
	"strings"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
)

var ErrIncompleteRoutes = errors.New("incomplete Telegram routes")

type Routes struct {
	Start                      func(context.Context, int64, string) error
	Help                       func(context.Context, int64) error
	Ping                       func(context.Context, int64) error
	EchoMessage                func(context.Context, int64, string) error
	SelectOption               func(context.Context, string, int64, string) error
	ConfirmAction              func(context.Context, string, int64, int, string) error
	CancelAction               func(context.Context, string, int64, int) error
	AcknowledgeUnknownCallback func(context.Context, string) error
}

type Runtime struct{ routes Routes }

func New(routes Routes) (*Runtime, error) {
	if routes.Start == nil || routes.Help == nil || routes.Ping == nil || routes.EchoMessage == nil ||
		routes.SelectOption == nil || routes.ConfirmAction == nil || routes.CancelAction == nil ||
		routes.AcknowledgeUnknownCallback == nil {
		return nil, ErrIncompleteRoutes
	}
	return &Runtime{routes: routes}, nil
}

func (r *Runtime) Handle(ctx context.Context, update deps.Update) error {
	if update.Callback != nil && update.Callback.Message != nil {
		return r.handleCallback(ctx, update.Callback)
	}
	if update.Message == nil {
		return nil
	}
	message := update.Message
	if !message.IsCommand {
		return r.routes.EchoMessage(ctx, message.ChatID, message.Text)
	}
	switch message.Command {
	case "start":
		return r.routes.Start(ctx, message.ChatID, message.FirstName)
	case "ping":
		return r.routes.Ping(ctx, message.ChatID)
	default:
		return r.routes.Help(ctx, message.ChatID)
	}
}

func (r *Runtime) handleCallback(ctx context.Context, callback *deps.Callback) error {
	message := callback.Message
	switch {
	case callback.Data == "cmd_option_a", callback.Data == "cmd_option_b":
		return r.routes.SelectOption(ctx, callback.ID, message.ChatID, callback.Data)
	case strings.HasPrefix(callback.Data, "confirm_"):
		return r.routes.ConfirmAction(ctx, callback.ID, message.ChatID, message.MessageID, strings.TrimPrefix(callback.Data, "confirm_"))
	case strings.HasPrefix(callback.Data, "cancel_"):
		return r.routes.CancelAction(ctx, callback.ID, message.ChatID, message.MessageID)
	default:
		return r.routes.AcknowledgeUnknownCallback(ctx, callback.ID)
	}
}
