package cancel_action

import (
	"context"
	"errors"
	"fmt"

	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

var ErrUnexpectedStatus = errors.New("unexpected action status")

type client interface {
	AnswerCallback(ctx context.Context, callbackID, text string) error
	Edit(ctx context.Context, chatID int64, messageID int, text string) error
}

type useCase interface {
	CancelAction() model.Action
}

type Handler struct {
	client client
	uc     useCase
}

func New(client client, uc useCase) *Handler { return &Handler{client: client, uc: uc} }

func (h *Handler) Handle(ctx context.Context, callbackID string, chatID int64, messageID int) error {
	result := h.uc.CancelAction()
	if result.Status != model.ActionCancelled {
		return fmt.Errorf("%w: %s", ErrUnexpectedStatus, result.Status)
	}
	if err := h.client.AnswerCallback(ctx, callbackID, "Cancelled"); err != nil {
		return err
	}
	return h.client.Edit(ctx, chatID, messageID, "Cancelled.")
}
