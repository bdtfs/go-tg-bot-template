package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"github.com/bdtfs/tg-bot-template/internal/handler/callback"
)

type routes interface {
	Start(context.Context, int64, string) error
	Help(context.Context, int64) error
	Ping(context.Context, int64) error
	Message(context.Context, int64, string) error
	Callback(context.Context, callback.Input) error
}

type Runtime struct {
	api        *tgbotapi.BotAPI
	webhookURL string
	port       string
	routes     routes
}

func New(api *tgbotapi.BotAPI, webhookURL, port string, routes routes) *Runtime {
	return &Runtime{api: api, webhookURL: webhookURL, port: port, routes: routes}
}

func (r *Runtime) Run(ctx context.Context) error {
	if r.webhookURL != "" {
		return r.runWebhook(ctx)
	}
	return r.runPolling(ctx)
}

func (r *Runtime) runPolling(ctx context.Context) error {
	if _, err := r.api.Request(tgbotapi.DeleteWebhookConfig{DropPendingUpdates: false}); err != nil {
		slog.Warn("remove webhook", "error", err)
	}
	config := tgbotapi.NewUpdate(0)
	config.Timeout = 60
	return r.process(ctx, r.api.GetUpdatesChan(config))
}

func (r *Runtime) runWebhook(ctx context.Context) error {
	path := "/webhook"
	webhook, err := tgbotapi.NewWebhook(r.webhookURL + path)
	if err != nil {
		return fmt.Errorf("build webhook: %w", err)
	}
	if _, err := r.api.Request(webhook); err != nil {
		return fmt.Errorf("register webhook: %w", err)
	}

	updates := r.api.ListenForWebhook(path)
	server := &http.Server{
		Addr:              ":" + r.port,
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	processCh := make(chan error, 1)
	go func() { processCh <- r.process(ctx, updates) }()

	select {
	case err := <-errCh:
		return err
	case err := <-processCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

func (r *Runtime) process(ctx context.Context, updates tgbotapi.UpdatesChannel) error {
	for {
		select {
		case <-ctx.Done():
			r.api.StopReceivingUpdates()
			return nil
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			if err := r.handle(ctx, update); err != nil {
				slog.Error("handle update", "error", err, "update_id", update.UpdateID)
			}
		}
	}
}

func (r *Runtime) handle(ctx context.Context, update tgbotapi.Update) error {
	if update.CallbackQuery != nil && update.CallbackQuery.Message != nil {
		query := update.CallbackQuery
		return r.routes.Callback(ctx, callback.Input{
			ID: query.ID, ChatID: query.Message.Chat.ID, MessageID: query.Message.MessageID, Data: query.Data,
		})
	}
	if update.Message == nil {
		return nil
	}
	message := update.Message
	if !message.IsCommand() {
		return r.routes.Message(ctx, message.Chat.ID, message.Text)
	}
	switch message.Command() {
	case "start":
		return r.routes.Start(ctx, message.Chat.ID, message.From.FirstName)
	case "ping":
		return r.routes.Ping(ctx, message.Chat.ID)
	default:
		return r.routes.Help(ctx, message.Chat.ID)
	}
}
