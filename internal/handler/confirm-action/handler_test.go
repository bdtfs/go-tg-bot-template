package confirm_action_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	confirm_action "github.com/bdtfs/go-tg-bot-template/internal/handler/confirm-action"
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

type useCase struct{}

func (useCase) ConfirmAction(action string) model.Action {
	return model.Action{Name: action, Status: model.ActionConfirmed}
}

func TestHandleMapsConfirmationExactly(t *testing.T) {
	client := &client{}
	h := confirm_action.New(client, useCase{})
	require.NoError(t, h.Handle(context.Background(), "callback-1", 42, 7, "delete"))
	require.Equal(t, "callback-1", client.ackID)
	require.Equal(t, "Confirmed: delete", client.ackText)
	require.Equal(t, int64(42), client.chatID)
	require.Equal(t, 7, client.messageID)
	require.Equal(t, "Confirmed: delete", client.editText)
}

func TestHandleRejectsUnexpectedStatus(t *testing.T) {
	client := &client{}
	h := confirm_action.New(client, unexpectedUseCase{})
	require.ErrorIs(t, h.Handle(context.Background(), "callback-1", 42, 7, "delete"), confirm_action.ErrUnexpectedStatus)
	require.Empty(t, client.ackText)
	require.Empty(t, client.editText)
}

type unexpectedUseCase struct{}

func (unexpectedUseCase) ConfirmAction(string) model.Action {
	return model.Action{Status: model.ActionCancelled}
}

func TestHandlePreservesEmptyAction(t *testing.T) {
	client := &client{}
	h := confirm_action.New(client, useCase{})
	require.NoError(t, h.Handle(context.Background(), "callback-1", 42, 7, ""))
	require.Equal(t, "Confirmed: ", client.ackText)
	require.Equal(t, "Confirmed: ", client.editText)
}
