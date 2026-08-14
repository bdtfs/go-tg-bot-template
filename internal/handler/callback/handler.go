package callback

import (
	"context"

	"github.com/bdtfs/tg-bot-template/internal/model"
)

type client interface {
	Send(context.Context, int64, model.Reply) error
	AnswerCallback(context.Context, string, string) error
	Edit(context.Context, int64, int, string) error
}

type useCase interface {
	Callback(string) model.CallbackReply
}

type Input struct {
	ID        string
	ChatID    int64
	MessageID int
	Data      string
}

type Handler struct {
	client client
	uc     useCase
}

func New(client client, uc useCase) *Handler { return &Handler{client: client, uc: uc} }

func (h *Handler) Handle(ctx context.Context, in Input) error {
	reply := h.uc.Callback(in.Data)
	if err := h.client.AnswerCallback(ctx, in.ID, reply.Acknowledgement); err != nil {
		return err
	}
	if reply.Message == "" {
		return nil
	}
	if reply.Edit {
		return h.client.Edit(ctx, in.ChatID, in.MessageID, reply.Message)
	}
	return h.client.Send(ctx, in.ChatID, model.Reply{Text: reply.Message, ParseMode: "HTML"})
}
