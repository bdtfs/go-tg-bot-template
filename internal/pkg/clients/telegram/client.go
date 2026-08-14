package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/bdtfs/go-tg-bot-template/internal/deps"
)

const webhookPath = "/webhook"

var ErrNilUpdateHandler = errors.New("telegram update handler is required")

type Config struct {
	WebhookURL string
	Port       string
}

type options struct {
	apiEndpoint string
	httpClient  tgbotapi.HTTPClient
}

type Option func(*options)

func WithAPIEndpoint(endpoint string) Option {
	return func(options *options) { options.apiEndpoint = endpoint }
}

type Client struct {
	api    *tgbotapi.BotAPI
	cfg    Config
	logger *slog.Logger
}

func New(token string, cfg Config, logger *slog.Logger, opts ...Option) (*Client, error) {
	settings := options{apiEndpoint: tgbotapi.APIEndpoint, httpClient: &http.Client{}}
	for _, option := range opts {
		option(&settings)
	}
	api, err := tgbotapi.NewBotAPIWithClient(token, settings.apiEndpoint, settings.httpClient)
	if err != nil {
		return nil, fmt.Errorf("create Telegram client: %w", err)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Client{api: api, cfg: cfg, logger: logger}, nil
}

func (c *Client) Run(ctx context.Context, handler deps.UpdateHandler) error {
	if handler == nil {
		return ErrNilUpdateHandler
	}
	if c.cfg.WebhookURL != "" {
		return c.runWebhook(ctx, handler)
	}
	return c.runPolling(ctx, handler)
}

func (c *Client) Send(ctx context.Context, message deps.OutboundMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	request := tgbotapi.NewMessage(message.ChatID, message.Text)
	request.ParseMode = message.ParseMode
	if len(message.Buttons) > 0 {
		rows := make([][]tgbotapi.InlineKeyboardButton, 0, len(message.Buttons))
		for _, row := range message.Buttons {
			buttons := make([]tgbotapi.InlineKeyboardButton, 0, len(row))
			for _, button := range row {
				buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(button.Text, button.Data))
			}
			rows = append(rows, buttons)
		}
		request.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	}
	if _, err := c.api.Send(request); err != nil {
		return fmt.Errorf("send Telegram message: %w", err)
	}
	return nil
}

func (c *Client) AnswerCallback(ctx context.Context, id, text string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := c.api.Request(tgbotapi.NewCallback(id, text)); err != nil {
		return fmt.Errorf("answer Telegram callback: %w", err)
	}
	return nil
}

func (c *Client) Edit(ctx context.Context, chatID int64, messageID int, text string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := c.api.Send(tgbotapi.NewEditMessageText(chatID, messageID, text)); err != nil {
		return fmt.Errorf("edit Telegram message: %w", err)
	}
	return nil
}

func (c *Client) runPolling(ctx context.Context, handler deps.UpdateHandler) error {
	if _, err := c.api.Request(tgbotapi.DeleteWebhookConfig{DropPendingUpdates: false}); err != nil {
		c.logger.WarnContext(ctx, "remove webhook", "error", err)
	}
	config := tgbotapi.NewUpdate(0)
	config.Timeout = 60
	return c.process(ctx, c.api.GetUpdatesChan(config), handler, c.api.StopReceivingUpdates)
}

func (c *Client) runWebhook(ctx context.Context, handler deps.UpdateHandler) error {
	webhook, err := tgbotapi.NewWebhook(c.cfg.WebhookURL + webhookPath)
	if err != nil {
		return fmt.Errorf("build webhook: %w", err)
	}
	if _, requestErr := c.api.Request(webhook); requestErr != nil {
		return fmt.Errorf("register webhook: %w", requestErr)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	updates := make(chan tgbotapi.Update, c.api.Buffer)
	mux := http.NewServeMux()
	mux.HandleFunc(webhookPath, c.webhookHandler(runCtx, updates))
	server := &http.Server{
		Addr:              ":" + c.cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := new(net.ListenConfig).Listen(runCtx, "tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen for webhook: %w", err)
	}

	serverErrors := make(chan error, 1)
	go func() {
		err := server.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serverErrors <- err
	}()
	processDone := make(chan error, 1)
	go func() { processDone <- c.process(runCtx, updates, handler, nil) }()

	select {
	case err := <-serverErrors:
		cancel()
		return err
	case err := <-processDone:
		return errors.Join(err, shutdownServer(ctx, server))
	case <-ctx.Done():
		cancel()
		return shutdownServer(ctx, server)
	}
}

func (c *Client) webhookHandler(ctx context.Context, updates chan<- tgbotapi.Update) http.HandlerFunc {
	return func(w http.ResponseWriter, request *http.Request) {
		update, err := c.api.HandleUpdate(request)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			if encodeErr := json.NewEncoder(w).Encode(map[string]string{"error": err.Error()}); encodeErr != nil {
				c.logger.ErrorContext(ctx, "encode webhook error", "error", encodeErr)
			}
			return
		}
		select {
		case updates <- *update:
		case <-ctx.Done():
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
		}
	}
}

func (c *Client) process(
	ctx context.Context,
	updates tgbotapi.UpdatesChannel,
	handler deps.UpdateHandler,
	stop func(),
) error {
	for {
		select {
		case <-ctx.Done():
			if stop != nil {
				stop()
			}
			return nil
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			if err := handler(ctx, normalizeUpdate(update)); err != nil {
				c.logger.ErrorContext(ctx, "handle update", "error", err, "update_id", update.UpdateID)
			}
		}
	}
}

func normalizeUpdate(update tgbotapi.Update) deps.Update {
	result := deps.Update{ID: update.UpdateID}
	if update.CallbackQuery != nil {
		result.Callback = &deps.Callback{ID: update.CallbackQuery.ID, Data: update.CallbackQuery.Data}
		if update.CallbackQuery.Message != nil && update.CallbackQuery.Message.Chat != nil {
			result.Callback.Message = &deps.CallbackMessage{
				ChatID:    update.CallbackQuery.Message.Chat.ID,
				MessageID: update.CallbackQuery.Message.MessageID,
			}
		}
	}
	if update.Message != nil && update.Message.Chat != nil {
		firstName := ""
		if update.Message.From != nil {
			firstName = update.Message.From.FirstName
		}
		result.Message = &deps.Message{
			ChatID:    update.Message.Chat.ID,
			Text:      update.Message.Text,
			FirstName: firstName,
			IsCommand: update.Message.IsCommand(),
			Command:   update.Message.Command(),
		}
	}
	return result
}

func shutdownServer(parent context.Context, server *http.Server) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}
