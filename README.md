# Go Telegram bot template

A production-oriented Telegram bot skeleton with thin startup, explicit DI, isolated
Telegram transport, operation-scoped handlers, transport-independent use cases, graceful
polling/webhook shutdown, and enforced architecture tests.

```bash
cp .env.example .env
make test
make run
```

The folder contract is documented in `CLAUDE.md`. Replace the sample reply use case and
handlers without moving behavior into `cmd/bot`, the Telegram runtime, or the client.
