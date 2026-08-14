package start_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/start"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

var errSend = errors.New("send")

type sender struct {
	message deps.OutboundMessage
	err     error
}

func (s *sender) Send(_ context.Context, message deps.OutboundMessage) error {
	s.message = message
	return s.err
}

type useCase struct{ welcome model.Welcome }

func (u useCase) Start(string) model.Welcome { return u.welcome }

func TestHandleMapsWelcomeExactly(t *testing.T) {
	s := &sender{}
	h := start.New(s, useCase{welcome: model.Welcome{
		FirstName: "Ada",
		Options:   []model.Option{model.OptionA, model.OptionB},
	}})
	require.NoError(t, h.Handle(context.Background(), 42, "ignored"))
	require.Equal(t, deps.OutboundMessage{
		ChatID: 42,
		Text:   "Hello, Ada!\n\nI'm your bot. Use /help or pick an option.",
		Buttons: [][]deps.Button{{
			{Text: "Option A", Data: "cmd_option_a"},
			{Text: "Option B", Data: "cmd_option_b"},
		}},
	}, s.message)
}

func TestHandleReturnsSendError(t *testing.T) {
	s := &sender{err: errSend}
	h := start.New(s, useCase{welcome: model.Welcome{FirstName: "Ada"}})
	require.ErrorIs(t, h.Handle(context.Background(), 42, "Ada"), errSend)
}
