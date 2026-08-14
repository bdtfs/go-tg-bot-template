package start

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
	Start(firstName string) model.Welcome
}

type Handler struct {
	sender sender
	uc     useCase
}

func New(sender sender, uc useCase) *Handler { return &Handler{sender: sender, uc: uc} }

func (h *Handler) Handle(ctx context.Context, chatID int64, firstName string) error {
	welcome := h.uc.Start(firstName)
	buttons := make([]deps.Button, 0, len(welcome.Options))
	for _, option := range welcome.Options {
		button, ok := optionButton(option)
		if ok {
			buttons = append(buttons, button)
		}
	}
	return h.sender.Send(ctx, deps.OutboundMessage{
		ChatID: chatID,
		Text:   fmt.Sprintf("Hello, %s!\n\nI'm your bot. Use /help or pick an option.", welcome.FirstName),
		Buttons: [][]deps.Button{
			buttons,
		},
	})
}

func optionButton(option model.Option) (deps.Button, bool) {
	switch option {
	case model.OptionA:
		return deps.Button{Text: "Option A", Data: "cmd_option_a"}, true
	case model.OptionB:
		return deps.Button{Text: "Option B", Data: "cmd_option_b"}, true
	default:
		return deps.Button{}, false
	}
}
