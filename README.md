# Go Telegram bot template

A production Go 1.26 Telegram bot skeleton with strict composition, operation-scoped
handlers, transport-independent use cases, an isolated Telegram SDK adapter, normalized
runtime routing, polling and webhook shutdown, and enforced unit/integration architecture
gates.

```bash
cp .env.example .env
make verify
make run
```

See `CLAUDE.md` for the non-negotiable package boundaries and extension workflow.
