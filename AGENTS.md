# Go Telegram bot template

This template implements `../../../agent-docs/SERVICE-STRUCTURE.md`. These boundaries are
release gates.

## Structure

```text
cmd/bot/main.go                              signals and one di.Run call
internal/config/                             validated environment configuration
internal/deps/                               normalized Telegram input/output contracts
internal/di/                                 concrete composition root only
internal/model/                              transport-independent domain values
internal/handler/<operation>/                one Telegram operation per folder
internal/pkg/usecase/conversation/           one domain operation per file
internal/pkg/clients/telegram/               only Telegram SDK and network boundary
internal/runtime/telegram/                   normalized update-to-operation mapping only
internal/architecture/                       dependency and folder release gates
tests/integration/                           client-to-operation boundary tests
```

DI is the only production package that imports concrete handlers, use cases, the Telegram
client, and runtime. It has no operation forwarding methods. The client is the only package
that imports `telegram-bot-api`; raw SDK objects never escape it. Runtime maps normalized
updates to explicit operation functions. Handlers map domain results to Telegram output.
Use cases and models contain no Telegram wire or presentation semantics.

Add a command or callback as a new `internal/handler/<operation>/` folder with tests and a
focused operation in the appropriate use-case package. Wire the handler method directly into
`telegramruntime.Routes` in DI. Do not add `internal/app`, dispatch facades, memory storage, or
transport types to the domain.

## Commands

```bash
make build
make run
make test
make int-test
make arch-test
make lint
make verify
make docker-build
```

`TELEGRAM_BOT_TOKEN` is required. `WEBHOOK_URL` selects webhook mode; otherwise the client
uses long polling. `PORT` defaults to `8443`. Integration tests use a local fake Telegram API
and never require a real bot token or external network.
