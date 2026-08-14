package select_option

import (
	"context"
	"errors"
	"fmt"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

var ErrUnknownOption = errors.New("unknown option callback")

type client interface {
	Send(ctx context.Context, message deps.OutboundMessage) error
	AnswerCallback(ctx context.Context, callbackID, text string) error
}

type useCase interface {
	SelectOption(option model.Option) model.Selection
}

type Handler struct {
	client client
	uc     useCase
}

func New(client client, uc useCase) *Handler { return &Handler{client: client, uc: uc} }

func (h *Handler) Handle(ctx context.Context, callbackID string, chatID int64, data string) error {
	option, ok := optionFromCallback(data)
	if !ok {
		return ErrUnknownOption
	}
	selection := h.uc.SelectOption(option)
	label, ok := optionLabel(selection.Option)
	if !ok {
		return ErrUnknownOption
	}
	if err := h.client.AnswerCallback(ctx, callbackID, "Loading..."); err != nil {
		return err
	}
	return h.client.Send(ctx, deps.OutboundMessage{
		ChatID:    chatID,
		Text:      fmt.Sprintf("You picked <b>%s</b>.", label),
		ParseMode: "HTML",
	})
}

func optionFromCallback(data string) (model.Option, bool) {
	switch data {
	case "cmd_option_a":
		return model.OptionA, true
	case "cmd_option_b":
		return model.OptionB, true
	default:
		return "", false
	}
}

func optionLabel(option model.Option) (string, bool) {
	switch option {
	case model.OptionA:
		return "Option A", true
	case model.OptionB:
		return "Option B", true
	default:
		return "", false
	}
}
