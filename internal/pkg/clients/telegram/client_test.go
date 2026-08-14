package telegram //nolint:testpackage // Private SDK mapping and loop behavior require white-box coverage.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/stretchr/testify/require"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
)

type requestRecord struct {
	method string
	form   url.Values
}

type apiRecorder struct {
	mu       sync.Mutex
	requests []requestRecord
}

func (r *apiRecorder) ServeHTTP(w http.ResponseWriter, request *http.Request) {
	if err := request.ParseForm(); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	method := request.URL.Path[strings.LastIndex(request.URL.Path, "/")+1:]
	r.mu.Lock()
	r.requests = append(r.requests, requestRecord{method: method, form: cloneValues(request.Form)})
	r.mu.Unlock()

	var result any = true
	switch method {
	case "getMe":
		result = map[string]any{"id": 1, "is_bot": true, "first_name": "Test", "username": "test_bot"}
	case "sendMessage", "editMessageText":
		result = map[string]any{"message_id": 1, "date": 1, "chat": map[string]any{"id": 42, "type": "private"}}
	case "getUpdates":
		result = []any{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
}

func cloneValues(values url.Values) url.Values {
	result := make(url.Values, len(values))
	for key, value := range values {
		result[key] = append([]string(nil), value...)
	}
	return result
}

func (r *apiRecorder) find(method string) (url.Values, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, request := range r.requests {
		if request.method == method {
			return request.form, true
		}
	}
	return nil, false
}

func newTestClient(t *testing.T, recorder *apiRecorder) (client *Client, closeServer func()) {
	t.Helper()
	server := httptest.NewServer(recorder)
	client, err := New(
		"token",
		Config{Port: "8443"},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		WithAPIEndpoint(server.URL+"/bot%s/%s"),
	)
	require.NoError(t, err)
	return client, server.Close
}

func TestClientMapsOutboundRequests(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()

	require.NoError(t, client.Send(context.Background(), deps.OutboundMessage{
		ChatID:    42,
		Text:      "hello",
		ParseMode: "HTML",
		Buttons:   [][]deps.Button{{{Text: "Option A", Data: "cmd_option_a"}}},
	}))
	require.NoError(t, client.AnswerCallback(context.Background(), "callback-1", "Loading..."))
	require.NoError(t, client.Edit(context.Background(), 42, 7, "updated"))

	send, ok := recorder.find("sendMessage")
	require.True(t, ok)
	require.Equal(t, "42", send.Get("chat_id"))
	require.Equal(t, "hello", send.Get("text"))
	require.Equal(t, "HTML", send.Get("parse_mode"))
	require.JSONEq(t, `{"inline_keyboard":[[{"text":"Option A","callback_data":"cmd_option_a"}]]}`, send.Get("reply_markup"))
	answer, ok := recorder.find("answerCallbackQuery")
	require.True(t, ok)
	require.Equal(t, "callback-1", answer.Get("callback_query_id"))
	require.Equal(t, "Loading...", answer.Get("text"))
	edit, ok := recorder.find("editMessageText")
	require.True(t, ok)
	require.Equal(t, "42", edit.Get("chat_id"))
	require.Equal(t, "7", edit.Get("message_id"))
	require.Equal(t, "updated", edit.Get("text"))
}

func TestClientHonorsAlreadyCancelledContext(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	require.ErrorIs(t, client.Send(ctx, deps.OutboundMessage{}), context.Canceled)
	require.ErrorIs(t, client.AnswerCallback(ctx, "id", "text"), context.Canceled)
	require.ErrorIs(t, client.Edit(ctx, 1, 1, "text"), context.Canceled)
}

func TestNormalizeUpdate(t *testing.T) {
	update := normalizeUpdate(tgbotapi.Update{
		UpdateID: 10,
		Message: &tgbotapi.Message{
			Text:     "/start",
			Chat:     &tgbotapi.Chat{ID: 42},
			From:     &tgbotapi.User{FirstName: "Ada"},
			Entities: []tgbotapi.MessageEntity{{Type: "bot_command", Offset: 0, Length: 6}},
		},
		CallbackQuery: &tgbotapi.CallbackQuery{
			ID:   "callback-1",
			Data: "confirm_delete",
			Message: &tgbotapi.Message{
				MessageID: 7,
				Chat:      &tgbotapi.Chat{ID: 42},
			},
		},
	})
	require.Equal(t, deps.Update{
		ID: 10,
		Message: &deps.Message{
			ChatID: 42, Text: "/start", FirstName: "Ada", IsCommand: true, Command: "start",
		},
		Callback: &deps.Callback{
			ID: "callback-1", Data: "confirm_delete", Message: &deps.CallbackMessage{ChatID: 42, MessageID: 7},
		},
	}, update)
}

func TestWebhookHandlerNormalizesIncomingUpdate(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()
	updates := make(chan tgbotapi.Update, 1)
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, webhookPath, strings.NewReader(`{
		"update_id":10,
		"message":{
			"message_id":1,
			"date":1,
			"chat":{"id":42,"type":"private"},
			"from":{"id":2,"is_bot":false,"first_name":"Ada"},
			"text":"hello"
		}
	}`))
	response := httptest.NewRecorder()

	client.webhookHandler(context.Background(), updates).ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, deps.Update{
		ID:      10,
		Message: &deps.Message{ChatID: 42, Text: "hello", FirstName: "Ada"},
	}, normalizeUpdate(<-updates))
}

func TestWebhookHandlerRejectsNonPostRequest(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()
	updates := make(chan tgbotapi.Update, 1)
	response := httptest.NewRecorder()

	client.webhookHandler(context.Background(), updates).ServeHTTP(
		response,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, webhookPath, http.NoBody),
	)
	require.Equal(t, http.StatusBadRequest, response.Code)
}

func TestProcessContinuesAfterHandlerError(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()
	updates := make(chan tgbotapi.Update, 2)
	updates <- tgbotapi.Update{UpdateID: 1}
	updates <- tgbotapi.Update{UpdateID: 2}
	close(updates)
	var ids []int
	errFirst := errors.New("first")

	err := client.process(context.Background(), updates, func(_ context.Context, update deps.Update) error {
		ids = append(ids, update.ID)
		if update.ID == 1 {
			return errFirst
		}
		return nil
	}, nil)
	require.NoError(t, err)
	require.Equal(t, []int{1, 2}, ids)
}

func TestRunRejectsNilHandler(t *testing.T) {
	recorder := &apiRecorder{}
	client, closeServer := newTestClient(t, recorder)
	defer closeServer()
	require.ErrorIs(t, client.Run(context.Background(), nil), ErrNilUpdateHandler)
}
