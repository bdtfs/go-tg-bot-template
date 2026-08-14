package confirm_action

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
	ConfirmAction(action string) model.Action
}

type Handler struct {
	client client
	uc     useCase
}

func New(client client, uc useCase) *Handler { return &Handler{client: client, uc: uc} }

func (h *Handler) Handle(ctx context.Context, callbackID string, chatID int64, messageID int, action string) error {
	result := h.uc.ConfirmAction(action)
	if result.Status != model.ActionConfirmed {
		return fmt.Errorf("%w: %s", ErrUnexpectedStatus, result.Status)
	}
	text := fmt.Sprintf("Confirmed: %s", result.Name)
	if err := h.client.AnswerCallback(ctx, callbackID, text); err != nil {
		return err
	}
	return h.client.Edit(ctx, chatID, messageID, text)
}
