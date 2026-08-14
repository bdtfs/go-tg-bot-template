package ping

import (
	"context"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
)

type sender interface {
	Send(ctx context.Context, message deps.OutboundMessage) error
}

type useCase interface {
	Ping() string
}

type Handler struct {
	sender sender
	uc     useCase
}

func New(sender sender, uc useCase) *Handler { return &Handler{sender: sender, uc: uc} }

func (h *Handler) Handle(ctx context.Context, chatID int64) error {
	return h.sender.Send(ctx, deps.OutboundMessage{ChatID: chatID, Text: h.uc.Ping()})
}
