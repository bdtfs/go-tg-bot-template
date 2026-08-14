# Go Telegram bot template

This template follows `../../../agent-docs/SERVICE-STRUCTURE.md`.

## Structure

```text
cmd/bot/main.go                       signal context and di.Run only
internal/config/                      validated environment configuration
internal/di/                          composition root and route delegation
internal/model/                       transport-independent reply values
internal/handler/<operation>/         one Telegram operation per folder
internal/pkg/usecase/reply/           reply behavior
internal/pkg/clients/telegram/        Telegram API adapter
internal/runtime/telegram/            polling/webhook lifecycle and update mapping
internal/architecture/                dependency and folder-shape gates
```

Handlers accept plain values, call a use case, and send through narrow interfaces. The
runtime is the only package that maps Telegram updates. The use case never imports the
Telegram library. DI is the only package that knows concrete handlers, clients, and the
runtime.

## Commands

```bash
make build
make run
make test
make lint
make docker-build
```

`TELEGRAM_BOT_TOKEN` is required. `WEBHOOK_URL` selects webhook mode; otherwise the bot
uses long polling. `PORT` defaults to `8443`.

Add a new command or callback by creating `internal/handler/<operation>/handler.go` and
`handler_test.go`, adding behavior to an appropriate use-case package, then delegating it
through DI and the Telegram runtime. Do not put product behavior in `cmd`, runtime, or the
Telegram client.
