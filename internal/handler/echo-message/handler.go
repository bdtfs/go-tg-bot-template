package echo_message

import (
	"context"
	"fmt"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

type sender interface {
	Send(ctx context.Context, message deps.OutboundMessage) error
}

type useCase interface {
	Echo(text string) model.Echo
}

type Handler struct {
	sender sender
	uc     useCase
}

func New(sender sender, uc useCase) *Handler { return &Handler{sender: sender, uc: uc} }

func (h *Handler) Handle(ctx context.Context, chatID int64, text string) error {
	echo := h.uc.Echo(text)
	return h.sender.Send(ctx, deps.OutboundMessage{ChatID: chatID, Text: fmt.Sprintf("You said: %s", echo.Text)})
}
