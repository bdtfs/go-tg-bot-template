package select_option_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	select_option "github.com/bdtfs/go-tg-bot-template/internal/handler/select-option"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

var errCallback = errors.New("callback")

type client struct {
	ackID       string
	ackText     string
	message     deps.OutboundMessage
	callbackErr error
}

func (c *client) Send(_ context.Context, message deps.OutboundMessage) error {
	c.message = message
	return nil
}

func (c *client) AnswerCallback(_ context.Context, id, text string) error {
	c.ackID, c.ackText = id, text
	return c.callbackErr
}

type useCase struct{}

func (useCase) SelectOption(option model.Option) model.Selection {
	return model.Selection{Option: option}
}

func TestHandleMapsOptionsExactly(t *testing.T) {
	tests := []struct {
		data string
		text string
	}{
		{data: "cmd_option_a", text: "You picked <b>Option A</b>."},
		{data: "cmd_option_b", text: "You picked <b>Option B</b>."},
	}
	for _, tt := range tests {
		t.Run(tt.data, func(t *testing.T) {
			client := &client{}
			h := select_option.New(client, useCase{})
			require.NoError(t, h.Handle(context.Background(), "callback-1", 42, tt.data))
			require.Equal(t, "callback-1", client.ackID)
			require.Equal(t, "Loading...", client.ackText)
			require.Equal(t, deps.OutboundMessage{ChatID: 42, Text: tt.text, ParseMode: "HTML"}, client.message)
		})
	}
}

func TestHandleStopsAfterAcknowledgementError(t *testing.T) {
	client := &client{callbackErr: errCallback}
	h := select_option.New(client, useCase{})
	require.ErrorIs(t, h.Handle(context.Background(), "callback-1", 42, "cmd_option_a"), errCallback)
	require.Equal(t, deps.OutboundMessage{}, client.message)
}

func TestHandleRejectsUnknownOption(t *testing.T) {
	h := select_option.New(&client{}, useCase{})
	require.ErrorIs(t, h.Handle(context.Background(), "callback-1", 42, "unknown"), select_option.ErrUnknownOption)
}
