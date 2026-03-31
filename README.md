# Go Notifier

Distributed async notification service. Accepts email and webhook notifications via HTTP API, queues them through RabbitMQ, and processes them with retry logic in a separate worker process. Delivery status is tracked in PostgreSQL.

---

## Tech Stack

| Component | Technology |
|---|---|
| Language | Go 1.23 |
| HTTP Framework | Gin 1.9 |
| Message Queue | RabbitMQ 3.13 |
| Database | PostgreSQL 16 + pgx/v5 |
| Containerization | Docker (multi-stage Alpine build) |

---

## Architecture

Two independent services share a PostgreSQL database and communicate via RabbitMQ:

```
HTTP Client → [API Service] → PostgreSQL (record created)
                            → RabbitMQ pending queue
                                        ↓
                           [Worker Service] → send email / webhook
                                           → update status in PostgreSQL
                                           → on failure: retry queue (TTL) → pending
                                           → on max retries: dead queue
```

### Queue topology

| Queue | Purpose |
|---|---|
| `pending` | New notifications ready for delivery |
| `retry` | Failed notifications, delayed by TTL, then re-routed back to `pending` |
| `dead` | Exhausted notifications (≥ `MAX_RETRY_ATTEMPTS` failures) |

---

## Running

### Option A — Local (recommended for development)

Requires Go 1.23+ and Docker (for PostgreSQL and RabbitMQ).

```bash
# 1. Start infrastructure
docker-compose up postgres rabbitmq -d

# 2. Copy and configure environment
cp .env.example .env
# edit .env — fill in SMTP_USER and SMTP_PASS

# 3. Apply database migration
psql $POSTGRES_URL -f migrations/001_create_notifications.sql

# 4. Run the API
go run ./cmd/api

# 5. Run the Worker (separate terminal)
go run ./cmd/worker
```

API: `http://localhost:8080`
RabbitMQ Management UI: `http://localhost:15672` (guest / guest)

---

### Option B — Full Docker Compose

```bash
cp .env.example .env
# edit .env — fill in SMTP_USER and SMTP_PASS

docker-compose up --build
```

All services (postgres, rabbitmq, api, worker) start automatically. Database migrations are mounted as init SQL and applied on first PostgreSQL start.

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `SERVER_PORT` | `8080` | HTTP server port |
| `POSTGRES_URL` | `postgres://hermes:hermes@localhost:5432/notifier?sslmode=disable` | PostgreSQL connection string |
| `RABBITMQ_URL` | `amqp://guest:guest@localhost:5672/` | RabbitMQ connection string |
| `SMTP_HOST` | `smtp.mailtrap.io` | SMTP server host |
| `SMTP_PORT` | `587` | SMTP server port |
| `SMTP_USER` | — | SMTP username |
| `SMTP_PASS` | — | SMTP password |
| `SMTP_FROM` | `noreply@hermes.local` | Sender address |
| `MAX_RETRY_ATTEMPTS` | `3` | Max delivery attempts before marking dead |
| `RETRY_DELAY_SECONDS` | `30` | Retry queue TTL in seconds |

Copy `.env.example` → `.env` and fill in `SMTP_USER` / `SMTP_PASS`. Use [Mailtrap](https://mailtrap.io) for local development.

---

## API Reference

### POST /notifications

Creates a notification and queues it for delivery.

**Email:**
```json
{
  "type": "email",
  "recipient": "user@example.com",
  "subject": "Hello",
  "body": "Notification body text"
}
```

**Webhook:**
```json
{
  "type": "webhook",
  "recipient": "https://example.com/hook",
  "body": "{\"event\": \"user.created\"}"
}
```

**Response `201 Created`:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "email",
  "recipient": "user@example.com",
  "subject": "Hello",
  "body": "Notification body text",
  "status": "pending",
  "attempts": 0,
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

**curl:**
```bash
curl -X POST http://localhost:8080/notifications \
  -H "Content-Type: application/json" \
  -d '{"type":"email","recipient":"user@example.com","subject":"Test","body":"Hello"}'
```

---

### GET /notifications/:id

Returns current delivery status of a notification by UUID.

```bash
curl http://localhost:8080/notifications/550e8400-e29b-41d4-a716-446655440000
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "email",
  "recipient": "user@example.com",
  "subject": "Hello",
  "body": "Notification body text",
  "status": "sent",
  "attempts": 1,
  "error": "",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:05Z"
}
```

Possible statuses: `pending` → `processing` → `sent` / `retrying` → `dead`.

---

### GET /health

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

---

## Other Commands

```bash
# Build binaries
go build -o bin/api ./cmd/api
go build -o bin/worker ./cmd/worker

# Run tests
go test ./...

# View RabbitMQ queues (requires running stack)
# Open http://localhost:15672 → Queues tab
```
