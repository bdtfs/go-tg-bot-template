package help_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/help"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

type sender struct{ message deps.OutboundMessage }

func (s *sender) Send(_ context.Context, message deps.OutboundMessage) error {
	s.message = message
	return nil
}

type useCase struct{ help model.Help }

func (u useCase) Help() model.Help { return u.help }

func TestHandleMapsHelpExactly(t *testing.T) {
	s := &sender{}
	h := help.New(s, useCase{help: model.Help{Commands: []model.Command{
		{Name: "start", Description: "Welcome message"},
		{Name: "help", Description: "This help text"},
		{Name: "ping", Description: "Health check"},
	}}})
	require.NoError(t, h.Handle(context.Background(), 42))
	require.Equal(t, deps.OutboundMessage{
		ChatID:    42,
		Text:      "<b>Available commands:</b>\n\n/start - Welcome message\n/help - This help text\n/ping - Health check",
		ParseMode: "HTML",
	}, s.message)
}
