# sheep

`sheep` is a standalone/importable WhatsApp IO service that exposes:

- an importable Go package for auth/send/receive (`io/`), and
- a runnable service (`cmd/sheepd`) that bridges WhatsApp and RabbitMQ and serves a pairing UI.

## Quickstart

```bash
go run ./cmd/sheepd
```

Then open `http://localhost:8484` for pairing/status UI.

## Environment Variables

- `SHEEP_HTTP_ADDR` (default `:8484`)
- `SHEEP_LOG_LEVEL` (default `info`)
- `WHATSAPP_AUTH_DB_PATH` (default `~/.sheep/auth.db`; `~` is expanded at runtime)
- `WHATSAPP_SEND_TIMEOUT_SECONDS` (default `10`)
- `WHATSAPP_MODE` (`send`, `receive`, `both`; default `both`)
- `RABBITMQ_URL` (default `amqp://guest:guest@rabbitmq:5672/`)
- `RABBITMQ_EXCHANGE` (default `whatsapp-io`)
- `RABBITMQ_INCOMING_QUEUE` (default `incoming-messages`)
- `RABBITMQ_OUTGOING_QUEUE` (default `outgoing-messages`)

## RabbitMQ Contracts

- Exchange: `whatsapp-io` (direct)
- Routing keys and queue names:
  - `incoming-messages`
  - `outgoing-messages`

Payload contracts are in `io/contracts.go`.

## Endpoints

- `GET /healthz`
- `GET /events`
- `GET /api/status`
- `POST /api/pair-code`
- `POST /api/reset`

## Development Checks

```bash
go test ./...
go build ./...
golangci-lint run
```

## Docker Compose

```bash
docker compose up --build
```

Services:

- sheep UI/API: `http://localhost:8484`
- RabbitMQ AMQP: `localhost:5672`
- RabbitMQ management: `http://localhost:15672`

Persistent local data location:

- host path: `~/.sheep`
  - WhatsApp auth DB: `~/.sheep/auth.db`
  - RabbitMQ data: `~/.sheep/rabbitmq`
