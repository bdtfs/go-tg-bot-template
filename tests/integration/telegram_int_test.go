//go:build integration

package integration_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	acknowledge_unknown_callback "github.com/bdtfs/go-tg-bot-template/internal/handler/acknowledge-unknown-callback"
	cancel_action "github.com/bdtfs/go-tg-bot-template/internal/handler/cancel-action"
	confirm_action "github.com/bdtfs/go-tg-bot-template/internal/handler/confirm-action"
	echo_message "github.com/bdtfs/go-tg-bot-template/internal/handler/echo-message"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/help"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/ping"
	select_option "github.com/bdtfs/go-tg-bot-template/internal/handler/select-option"
	"github.com/bdtfs/go-tg-bot-template/internal/handler/start"
	telegramclient "github.com/bdtfs/go-tg-bot-template/internal/pkg/clients/telegram"
	"github.com/bdtfs/go-tg-bot-template/internal/pkg/usecase/conversation"
	telegramruntime "github.com/bdtfs/go-tg-bot-template/internal/runtime/telegram"
)

type telegramAPI struct {
	updateSent atomic.Bool
	message    chan url.Values
	mu         sync.Mutex
	methods    []string
}

func (api *telegramAPI) ServeHTTP(w http.ResponseWriter, request *http.Request) {
	if err := request.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	method := request.URL.Path[strings.LastIndex(request.URL.Path, "/")+1:]
	api.mu.Lock()
	api.methods = append(api.methods, method)
	api.mu.Unlock()

	var result any = true
	switch method {
	case "getMe":
		result = map[string]any{"id": 1, "is_bot": true, "first_name": "Test", "username": "test_bot"}
	case "getUpdates":
		if api.updateSent.CompareAndSwap(false, true) {
			result = []any{map[string]any{
				"update_id": 1,
				"message": map[string]any{
					"message_id": 1,
					"date":       1,
					"chat":       map[string]any{"id": 42, "type": "private"},
					"from":       map[string]any{"id": 2, "is_bot": false, "first_name": "Ada"},
					"text":       "/start",
					"entities":   []any{map[string]any{"type": "bot_command", "offset": 0, "length": 6}},
				},
			}}
		} else {
			result = []any{}
		}
	case "sendMessage":
		api.message <- copyValues(request.Form)
		result = map[string]any{"message_id": 2, "date": 1, "chat": map[string]any{"id": 42, "type": "private"}}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
}

func (api *telegramAPI) called(method string) bool {
	api.mu.Lock()
	defer api.mu.Unlock()
	for _, got := range api.methods {
		if got == method {
			return true
		}
	}
	return false
}

func TestPollingUpdateReachesOperationAndTelegramAPI(t *testing.T) {
	api := &telegramAPI{message: make(chan url.Values, 1)}
	server := httptest.NewServer(api)
	defer server.Close()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client, err := telegramclient.New(
		"token",
		telegramclient.Config{Port: "8443"},
		logger,
		telegramclient.WithAPIEndpoint(server.URL+"/bot%s/%s"),
	)
	require.NoError(t, err)

	uc := conversation.New()
	startHandler := start.New(client, uc)
	helpHandler := help.New(client, uc)
	pingHandler := ping.New(client, uc)
	echoHandler := echo_message.New(client, uc)
	selectHandler := select_option.New(client, uc)
	confirmHandler := confirm_action.New(client, uc)
	cancelHandler := cancel_action.New(client, uc)
	unknownHandler := acknowledge_unknown_callback.New(client)
	runtime, err := telegramruntime.New(telegramruntime.Routes{
		Start:                      startHandler.Handle,
		Help:                       helpHandler.Handle,
		Ping:                       pingHandler.Handle,
		EchoMessage:                echoHandler.Handle,
		SelectOption:               selectHandler.Handle,
		ConfirmAction:              confirmHandler.Handle,
		CancelAction:               cancelHandler.Handle,
		AcknowledgeUnknownCallback: unknownHandler.Handle,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.Run(ctx, runtime.Handle) }()

	select {
	case message := <-api.message:
		require.Equal(t, "42", message.Get("chat_id"))
		require.Equal(t, "Hello, Ada!\n\nI'm your bot. Use /help or pick an option.", message.Get("text"))
		require.JSONEq(t, `{"inline_keyboard":[[{"text":"Option A","callback_data":"cmd_option_a"},{"text":"Option B","callback_data":"cmd_option_b"}]]}`, message.Get("reply_markup"))
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for outbound Telegram message")
	}
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for polling shutdown")
	}
	require.True(t, api.called("deleteWebhook"))
}

func copyValues(values url.Values) url.Values {
	result := make(url.Values, len(values))
	for key, value := range values {
		result[key] = append([]string(nil), value...)
	}
	return result
}
