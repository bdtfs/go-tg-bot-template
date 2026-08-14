package telegram_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
	telegramruntime "github.com/bdtfs/go-tg-bot-template/internal/runtime/telegram"
)

type routeCalls struct {
	operation  string
	chatID     int64
	firstName  string
	text       string
	callbackID string
	messageID  int
	data       string
	action     string
}

func routes(calls *routeCalls) telegramruntime.Routes {
	return telegramruntime.Routes{
		Start: func(_ context.Context, chatID int64, firstName string) error {
			calls.operation, calls.chatID, calls.firstName = "start", chatID, firstName
			return nil
		},
		Help: func(_ context.Context, chatID int64) error {
			calls.operation, calls.chatID = "help", chatID
			return nil
		},
		Ping: func(_ context.Context, chatID int64) error {
			calls.operation, calls.chatID = "ping", chatID
			return nil
		},
		EchoMessage: func(_ context.Context, chatID int64, text string) error {
			calls.operation, calls.chatID, calls.text = "echo-message", chatID, text
			return nil
		},
		SelectOption: func(_ context.Context, callbackID string, chatID int64, data string) error {
			calls.operation, calls.callbackID, calls.chatID, calls.data = "select-option", callbackID, chatID, data
			return nil
		},
		ConfirmAction: func(_ context.Context, callbackID string, chatID int64, messageID int, action string) error {
			calls.operation, calls.callbackID, calls.chatID, calls.messageID, calls.action = "confirm-action", callbackID, chatID, messageID, action
			return nil
		},
		CancelAction: func(_ context.Context, callbackID string, chatID int64, messageID int) error {
			calls.operation, calls.callbackID, calls.chatID, calls.messageID = "cancel-action", callbackID, chatID, messageID
			return nil
		},
		AcknowledgeUnknownCallback: func(_ context.Context, callbackID string) error {
			calls.operation, calls.callbackID = "acknowledge-unknown-callback", callbackID
			return nil
		},
	}
}

func TestNewRejectsIncompleteRoutes(t *testing.T) {
	got, err := telegramruntime.New(telegramruntime.Routes{})
	require.Nil(t, got)
	require.ErrorIs(t, err, telegramruntime.ErrIncompleteRoutes)
}

func TestHandleRoutesMessages(t *testing.T) {
	tests := []struct {
		name      string
		message   *deps.Message
		operation string
	}{
		{name: "start", message: command("start"), operation: "start"},
		{name: "ping", message: command("ping"), operation: "ping"},
		{name: "help", message: command("help"), operation: "help"},
		{name: "unknown command", message: command("wat"), operation: "help"},
		{name: "plain message", message: &deps.Message{ChatID: 42, Text: "hello", FirstName: "Ada"}, operation: "echo-message"},
		{name: "unsupported update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := &routeCalls{}
			runtime, err := telegramruntime.New(routes(calls))
			require.NoError(t, err)
			require.NoError(t, runtime.Handle(context.Background(), deps.Update{Message: tt.message}))
			require.Equal(t, tt.operation, calls.operation)
		})
	}
}

func TestHandleRoutesCallbacks(t *testing.T) {
	tests := []struct {
		name      string
		callback  *deps.Callback
		operation string
		action    string
	}{
		{name: "option a", callback: callback("cmd_option_a", true), operation: "select-option"},
		{name: "option b", callback: callback("cmd_option_b", true), operation: "select-option"},
		{name: "confirm", callback: callback("confirm_delete", true), operation: "confirm-action", action: "delete"},
		{name: "empty confirm", callback: callback("confirm_", true), operation: "confirm-action"},
		{name: "cancel", callback: callback("cancel_delete", true), operation: "cancel-action"},
		{name: "unknown", callback: callback("unknown", true), operation: "acknowledge-unknown-callback"},
		{name: "without message", callback: callback("confirm_delete", false)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := &routeCalls{}
			runtime, err := telegramruntime.New(routes(calls))
			require.NoError(t, err)
			require.NoError(t, runtime.Handle(context.Background(), deps.Update{Callback: tt.callback}))
			require.Equal(t, tt.operation, calls.operation)
			require.Equal(t, tt.action, calls.action)
			if tt.operation != "" {
				require.Equal(t, "callback-1", calls.callbackID)
			}
		})
	}
}

func TestHandleMapsValuesExactly(t *testing.T) {
	calls := &routeCalls{}
	runtime, err := telegramruntime.New(routes(calls))
	require.NoError(t, err)

	require.NoError(t, runtime.Handle(context.Background(), deps.Update{Message: command("start")}))
	require.Equal(t, int64(42), calls.chatID)
	require.Equal(t, "Ada", calls.firstName)

	require.NoError(t, runtime.Handle(context.Background(), deps.Update{Callback: callback("confirm_delete", true)}))
	require.Equal(t, int64(42), calls.chatID)
	require.Equal(t, 7, calls.messageID)
	require.Equal(t, "delete", calls.action)
}

func command(name string) *deps.Message {
	return &deps.Message{ChatID: 42, Text: "/" + name, FirstName: "Ada", IsCommand: true, Command: name}
}

func callback(data string, withMessage bool) *deps.Callback {
	result := &deps.Callback{ID: "callback-1", Data: data}
	if withMessage {
		result.Message = &deps.CallbackMessage{ChatID: 42, MessageID: 7}
	}
	return result
}
