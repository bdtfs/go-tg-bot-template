package cancel_action_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	cancel_action "github.com/bdtfs/go-tg-bot-template/internal/handler/cancel-action"
	"github.com/bdtfs/go-tg-bot-template/internal/model"
)

type client struct {
	ackID, ackText string
	chatID         int64
	messageID      int
	editText       string
}

func (c *client) AnswerCallback(_ context.Context, id, text string) error {
	c.ackID, c.ackText = id, text
	return nil
}

func (c *client) Edit(_ context.Context, chatID int64, messageID int, text string) error {
	c.chatID, c.messageID, c.editText = chatID, messageID, text
	return nil
}

type useCase struct{ called bool }

func (u *useCase) CancelAction() model.Action {
	u.called = true
	return model.Action{Status: model.ActionCancelled}
}

func TestHandleMapsCancellationExactly(t *testing.T) {
	client, uc := &client{}, &useCase{}
	h := cancel_action.New(client, uc)
	require.NoError(t, h.Handle(context.Background(), "callback-1", 42, 7))
	require.True(t, uc.called)
	require.Equal(t, "callback-1", client.ackID)
	require.Equal(t, "Cancelled", client.ackText)
	require.Equal(t, int64(42), client.chatID)
	require.Equal(t, 7, client.messageID)
	require.Equal(t, "Cancelled.", client.editText)
}

func TestHandleRejectsUnexpectedStatus(t *testing.T) {
	client := &client{}
	h := cancel_action.New(client, unexpectedUseCase{})
	require.ErrorIs(t, h.Handle(context.Background(), "callback-1", 42, 7), cancel_action.ErrUnexpectedStatus)
	require.Empty(t, client.ackText)
	require.Empty(t, client.editText)
}

type unexpectedUseCase struct{}

func (unexpectedUseCase) CancelAction() model.Action {
	return model.Action{Status: model.ActionConfirmed}
}
