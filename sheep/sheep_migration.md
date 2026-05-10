# Sheep Migration Plan

## Purpose

Create a new standalone Go package/project at `sheep/` that owns WhatsApp IO responsibilities currently embedded in `points-are-bad/points-are-bad/whatsapp`.

The new project must provide:

1. An importable WhatsApp IO library (for embedding into other services).
2. A runnable service mode with RabbitMQ bridge + lightweight auth UI on port `8484`.

Use `../beans` as the reference design for message contracts, goroutine separation, static UI serving, and lightweight package boundaries.

---

## Scope and Non-Goals

### In scope

- New `sheep/` Go module with clean package layout.
- WhatsMeow client lifecycle and phone-link authentication.
- Send-only, receive-only, and send+receive runtime modes.
- RabbitMQ integration using exchange `whatsapp-io` and queues `incoming-messages` + `outgoing-messages`.
- Static frontend for pairing and diagnostics on port `8484`.
- Unit tests for logic-heavy paths.
- Dockerfile and docker-compose for local run with RabbitMQ management UI.
- Pre-commit hooks wired for the new `sheep/` module.

### Out of scope (for this migration step)

- Full replacement of all `points-are-bad` WhatsApp call sites in the same PR unless explicitly planned as a follow-up phase.
- Production infra rollout and secrets management.
- End-to-end WhatsApp live integration tests in CI.

---

## Reference Contracts from `../beans`

Preserve these message contracts (field names, JSON tags, and semantics) to keep compatibility with beans-style message flow:

- `IncomingMessage`
  - `JID string` `json:"jid"`
  - `Chat string` `json:"chat"`
  - `PushName string` `json:"pushName"`
  - `Text string` `json:"text"`
  - `ReceivedAt int64` `json:"receivedAt"`
- `OutgoingMessage`
  - `Chat string` `json:"chat"`
  - `Text string` `json:"text"`
  - `CreatedAt int64` `json:"createdAt"`

Optional in library layer (helpful for embedding):

- `MessageBus` with buffered `Incoming` and `Outgoing` channels, beans-compatible defaults.

---

## Target Repository Layout (`sheep/`)

Suggested structure:

```text
sheep/
  go.mod
  go.sum
  README.md
  .golangci.yml
  .pre-commit-config.yaml                # optional local, or rely on root hooks
  cmd/
    sheepd/
      main.go                            # runnable service mode
  internal/
    app/
      run.go                             # wiring for standalone mode
    config/
      config.go                          # env/config parsing + defaults
    rabbitmq/
      client.go                          # connect/channel/exchange/queue setup
      publisher.go                       # publish incoming WA events
      consumer.go                        # consume outgoing WA messages
  io/
    contracts.go                         # IncomingMessage/OutgoingMessage/MessageBus
    client.go                            # importable WhatsApp client
    options.go                           # mode flags and runtime options
    auth.go                              # phone pairing code generation/status/reset
    handlers.go                          # whatsmeow event handling, text extraction
    lifecycle.go                         # start/stop/reconnect state machine
  web/
    handler.go                           # HTTP routes + static serving
    sse.go                               # pairing/status events to browser
    static/
      index.html
      app.js
      styles.css
  Dockerfile
  docker-compose.yml
```

Notes:

- Keep the importable API in `io/` free of RabbitMQ/HTTP dependencies.
- Keep standalone concerns (`rabbitmq`, `web`, process lifecycle) outside `io/`.

---

## Architecture Plan

## 1) Importable IO API (`io/`)

Implement a lightweight client wrapping WhatsMeow with clear boundaries.

### Public API shape (planned)

- `type Mode uint8`
  - `ModeSend`
  - `ModeReceive`
  - `ModeBidirectional`
- `type Options struct`
  - auth DB path
  - logger interface
  - mode
  - reconnect policy
  - optional bus buffer size
  - optional hooks/callbacks for status changes
- `func NewClient(opts Options) (*Client, error)`
- `func (c *Client) Start(ctx context.Context) error`
- `func (c *Client) Stop()`
- `func (c *Client) IsAuthenticated() bool`
- `func (c *Client) PairCode(ctx context.Context, phone string) (code string, expiresInSec int, err error)`
- `func (c *Client) ResetAuth(ctx context.Context) error`
- `func (c *Client) Incoming() <-chan IncomingMessage`
- `func (c *Client) Outgoing() chan<- OutgoingMessage`

### Behavior rules

- Run sender and receiver loops in separate goroutines.
- Start only goroutines allowed by selected `Mode`.
- If receive mode disabled, inbound events are ignored after minimal parsing.
- If send mode disabled, outgoing channel writes should fail fast or be dropped with explicit error path.
- Persist auth state in SQLite DB path (external mount-friendly).
- Pairing uses phone-link code (`PairPhone`) not terminal QR output.
- Keep transport reconnect logic isolated and deterministic.

### Event/status model

Expose machine-readable status for UI and embedding services:

- `awaiting_phone_pairing`
- `pairing_ready`
- `pair_code_available`
- `authenticated`
- `reconnecting`
- `transport_dropped`
- `session_start_failed`
- `auth_reset_requested`
- `auth_reset_failed`

---

## 2) Standalone Service Mode (`cmd/sheepd`)

This mode wraps the IO client with RabbitMQ bridge + browser UI.

### RabbitMQ plan

- Exchange: `whatsapp-io` (topic or direct; pick one and document).
- Queues:
  - `incoming-messages`
  - `outgoing-messages`
- Bind both queues to exchange with explicit routing keys:
  - `incoming-messages` queue bound with `incoming-messages`
  - `outgoing-messages` queue bound with `outgoing-messages`

### Message direction mapping

- WhatsApp inbound -> publish JSON `IncomingMessage` to `incoming-messages` routing key.
- RabbitMQ `outgoing-messages` consumer -> unmarshal `OutgoingMessage` -> forward to WhatsApp sender.

### Delivery and reliability baseline

- Use manual ack on outgoing consumer.
- Ack only after successful send (or explicit dead-letter strategy).
- Nack/requeue transient failures; reject malformed payloads.
- Add prefetch (`Qos`) to avoid unbounded in-flight sends.
- Reconnect RabbitMQ channel/connection with bounded backoff.

---

## 3) Pairing Web UI on `:8484`

Follow beans-style lightweight static UI + SSE model, but adapted for phone-link auth.

### Endpoints (planned)

- `GET /healthz` -> service/auth readiness JSON.
- `GET /events` -> SSE stream for auth status transitions.
- `GET /api/status` -> auth state + reason + expiry info.
- `POST /api/pair-code` -> body `{ "phone": "..." }`, returns `{ "pair_code": "...", "expires_in_seconds": 150 }`.
- `POST /api/reset` -> reset local auth and restart pairing lifecycle.
- `GET /` -> static UI.

### UI minimum feature set

- Status badge (connecting, pairing ready, authenticated, reconnecting).
- Phone number input + “Generate Code” action.
- Pair code display + expiry countdown.
- “Reset Auth” action.
- Simple diagnostics panel (last state, last error).

---

## Detailed Implementation Phases

## Phase 0 - Bootstrap module

1. Create `sheep/go.mod` with module path agreed by team.
2. Add dependencies:
   - `go.mau.fi/whatsmeow`
   - SQLite driver used by whatsmeow store (`modernc.org/sqlite` or chosen alternative)
   - RabbitMQ client (`github.com/rabbitmq/amqp091-go`)
3. Add `README.md` with quickstart and env vars.
4. Add baseline lint config (`.golangci.yml`) aligned with repo conventions.

Deliverable: `go test ./...` in `sheep/` succeeds with scaffold.

## Phase 1 - Implement contracts and IO client

1. Add beans-compatible `IncomingMessage` and `OutgoingMessage`.
2. Implement `Mode` + `Options`.
3. Implement WhatsMeow lifecycle:
   - store init
   - connect/reconnect
   - event handler registration
4. Implement inbound event parsing and text extraction.
5. Implement outbound send worker.
6. Implement phone pairing API (`PairPhone`) + cached code expiry behavior.
7. Implement auth reset behavior (disconnect, delete auth DB, recreate client).

Deliverable: importable package usable without RabbitMQ or HTTP.

## Phase 2 - RabbitMQ bridge

1. Implement resilient RabbitMQ connection manager.
2. Declare exchange/queues/bindings on startup.
3. Implement outbound consumer (`outgoing-messages`).
4. Implement inbound publisher (`incoming-messages`).
5. Add structured logs and metrics hooks (if minimal counters only, document).

Deliverable: standalone process passes local message loop smoke test.

## Phase 3 - Web UI and control API

1. Add SSE hub and status broadcast integration.
2. Implement HTTP handlers (`/api/status`, `/api/pair-code`, `/api/reset`).
3. Build static UI assets and serve from embedded filesystem.
4. Ensure default listen address `:8484`.

Deliverable: user can pair account from browser with phone-link code.

## Phase 4 - Packaging

1. Add lightweight multi-stage Dockerfile.
2. Add `sheep/docker-compose.yml`:
   - `rabbitmq` using `rabbitmq:management`
   - `sheep` service
   - mount persistent auth volume/path
   - expose ports:
     - `8484` for UI/API
     - `15672` for RabbitMQ management
     - `5672` for AMQP
3. Add `.env.example` for runtime config.

Deliverable: `docker compose up --build` starts both services cleanly.

## Phase 5 - Integration with points-are-bad (migration follow-up)

1. Define interface boundary in `points-are-bad` for verification dispatch transport.
2. Replace direct WhatsMeow calls with RabbitMQ publish to `outgoing-messages` where appropriate.
3. Consume inbound messages only if needed by `points-are-bad` flows.
4. Keep existing admin endpoints but repoint implementation to sheep control API if required.

Deliverable: points-are-bad no longer owns WhatsMeow lifecycle directly.

---

## Testing Plan (Unit-first)

Target high coverage for deterministic logic.

### `io/` tests

- `extractText` variants (conversation, extended text, empty).
- mode gating behavior:
  - receive-only does not start sender loop
  - send-only does not publish incoming
- pair code cache/expiry behavior.
- reset auth state transitions.
- reconnect backoff calculations.

### RabbitMQ tests

- routing key + queue binding config generation.
- payload marshal/unmarshal failures handled correctly.
- ack/nack behavior per failure class (transient vs malformed).

### Web/API tests

- `/api/pair-code` validation and error mapping.
- `/api/status` payload correctness.
- `/api/reset` triggers reset path.
- SSE late subscriber receives latest relevant auth state.

### Integration-like local tests (non-CI acceptable)

- compose up with rabbitmq-management.
- publish `OutgoingMessage`, verify WA send function invoked (mock in test build).
- simulate inbound WA event, verify RabbitMQ publish payload.

---

## Pre-commit and Lint Plan

Ensure Go hooks apply to `sheep/` as required.

Two acceptable approaches:

1. Extend root `.pre-commit-config.yaml` with sheep-specific hooks:
   - `gofmt`, `goimports`, `go mod tidy`, `go vet`, `go build`, `golangci-lint` running in `sheep/`.
2. Add `sheep/.pre-commit-config.yaml` and document running pre-commit from `sheep/`.

Preferred: root hooks updated so contributors get one-command checks.

Minimum commands to pass for sheep changes:

- `cd sheep && go test ./...`
- `cd sheep && go build ./...`
- `cd sheep && golangci-lint run`

---

## Configuration Plan

Define and document these env vars (initial set):

- `SHEEP_HTTP_ADDR` (default `:8484`)
- `SHEEP_LOG_LEVEL` (default `info`)
- `WHATSAPP_AUTH_DB_PATH` (persistent path)
- `WHATSAPP_SEND_TIMEOUT_SECONDS`
- `WHATSAPP_MODE` (`send`, `receive`, `both`)
- `RABBITMQ_URL` (e.g. `amqp://guest:guest@rabbitmq:5672/`)
- `RABBITMQ_EXCHANGE` (default `whatsapp-io`)
- `RABBITMQ_INCOMING_QUEUE` (default `incoming-messages`)
- `RABBITMQ_OUTGOING_QUEUE` (default `outgoing-messages`)

---

## Docker and Compose Requirements

### Dockerfile requirements

- Multi-stage build (builder + minimal runtime image).
- Non-root runtime user where practical.
- Include required CGO/system deps for whatsmeow/sqlite path chosen.
- Healthcheck calling `GET /healthz`.

### Compose requirements

- Include `rabbitmq:management` with persistent volume.
- Include `sheep` service depending on rabbitmq health.
- Mount auth DB persistence directory.
- Expose:
  - `8484:8484` (UI/API)
  - `5672:5672` (AMQP)
  - `15672:15672` (RabbitMQ management UI)

---

## Acceptance Criteria

All items below must be true before calling migration complete:

1. `sheep` is importable as a pure IO library without RabbitMQ/HTTP imports in its core package.
2. Client supports send-only, receive-only, and bidirectional modes via options.
3. Phone-link pairing code generation works via API and browser UI on port `8484`.
4. RabbitMQ bridge correctly uses exchange `whatsapp-io` and queues `incoming-messages` / `outgoing-messages`.
5. Unit tests cover key logic branches described above.
6. Pre-commit Go hooks include and validate `sheep` changes.
7. Dockerfile and compose stack run sheep + rabbitmq-management locally.
8. Documentation in `sheep/README.md` explains run, pair, reset, and queue contracts.

---

## Suggested Work Split for Multiple Agents

- Agent A: scaffold module + IO client core + tests.
- Agent B: RabbitMQ bridge + tests.
- Agent C: web API + static frontend + SSE + tests.
- Agent D: Docker/compose + docs + pre-commit wiring.
- Agent E: migration adapter in `points-are-bad` (follow-up PR).

Use short-lived PRs stacked by phase to reduce merge conflicts.

---

## Risks and Mitigations

- WhatsMeow pairing edge cases -> keep reconnect and pairing state machine small, explicit, and unit-tested.
- Queue poison messages -> reject malformed payloads and document dead-letter strategy.
- Hidden coupling to current `points-are-bad/whatsapp` logic -> capture required behavior in acceptance tests before replacement.
- Auth persistence regressions -> always mount `WHATSAPP_AUTH_DB_PATH` to stable host volume in compose and deployment docs.

---

## Execution Note

This document is a planning artifact only. No implementation steps were executed as part of creating this plan.
