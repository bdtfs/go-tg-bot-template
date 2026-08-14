package help

import (
	"context"
	"fmt"
	"strings"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

type sender interface {
	Send(ctx context.Context, message deps.OutboundMessage) error
}

type useCase interface {
	Help() model.Help
}

type Handler struct {
	sender sender
	uc     useCase
}

func New(sender sender, uc useCase) *Handler { return &Handler{sender: sender, uc: uc} }

func (h *Handler) Handle(ctx context.Context, chatID int64) error {
	help := h.uc.Help()
	var text strings.Builder
	text.WriteString("<b>Available commands:</b>\n")
	for _, command := range help.Commands {
		_, _ = fmt.Fprintf(&text, "\n/%s - %s", command.Name, command.Description)
	}
	return h.sender.Send(ctx, deps.OutboundMessage{ChatID: chatID, Text: text.String(), ParseMode: "HTML"})
}
