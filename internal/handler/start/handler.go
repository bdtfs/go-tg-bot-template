package start

import (
	"context"

	"github.com/bdtfs/tg-bot-template/internal/model"
)

type sender interface {
	Send(context.Context, int64, model.Reply) error
}

type useCase interface {
	Start(string) model.Reply
}

type Handler struct {
	sender sender
	uc     useCase
}

func New(sender sender, uc useCase) *Handler { return &Handler{sender: sender, uc: uc} }

func (h *Handler) Handle(ctx context.Context, chatID int64, firstName string) error {
	return h.sender.Send(ctx, chatID, h.uc.Start(firstName))
}
