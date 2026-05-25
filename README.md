# AI DocFlow

Learning-focused scaffold for an event-driven document processing platform.

This repository is intentionally light on business logic. The current codebase provides service wiring, local development paths, and `TODO` boundaries for the parts that would later handle document ingestion, processing, and AI-specific behavior.

## Goals

- Keep the project small and understandable while learning event-driven architecture.
- Separate API, messaging, storage, and worker concerns.
- Support local development with or without Kafka enabled.
- Leave business logic as explicit `TODO` markers until it is intentionally implemented.

## Current Architecture

```text
Client
  -> Go API
  -> PostgreSQL
  -> Kafka / Redpanda
  -> Python Worker
  -> Kafka / Redpanda
  -> downstream processed events
```

Current workflow shape:

1. A client sends `POST /documents` to the Go API.
2. The API accepts the request and, when Kafka is enabled, queues an ingestion event.
3. The Python worker consumes from `documents.ingest`.
4. The worker runs placeholder document processing logic.
5. The worker publishes a result event to `documents.processed`.

## Repository Layout

```text
.
├── .env.example
├── docker-compose.yml
├── go-api/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── app/
│   │   ├── config/
│   │   ├── httpapi/
│   │   ├── messaging/
│   │   └── storage/
│   └── Dockerfile
├── python-worker/
│   ├── worker/
│   │   ├── main.py
│   │   ├── consumer.py
│   │   ├── processor.py
│   │   └── publisher.py
│   └── Dockerfile
└── scripts/
    ├── run-api.sh
    ├── run-worker.sh
    └── setup-worker.sh
```

## Services

- `go-api`: HTTP API, database connection setup, Kafka producer wiring, graceful shutdown.
- `python-worker`: Kafka consumer loop, processing placeholder, result publishing, graceful shutdown.
- `postgres`: application database for local development.
- `redpanda`: Kafka-compatible broker used when messaging mode is enabled.

## What Is Implemented

- Go API bootstrap and shutdown handling
- PostgreSQL connection wiring
- Optional Kafka producer wiring in the API
- Health endpoint: `GET /healthz`
- Document ingestion endpoint shape: `POST /documents`
- Python worker consumer loop and processed-event publisher
- Local scripts for host-based development
- Docker Compose setup for API-only and messaging-enabled modes

## What Is Still TODO

- Request validation and document persistence in the API
- Real ingestion event payload design
- Database schema and migrations
- PDF extraction and document parsing
- Embeddings, RAG, and AI-specific processing
- Processed-event persistence and downstream state transitions
- Automated tests

## Requirements

- Docker and Docker Compose
- Go `1.24.x`
- Python `3.x`

Host-based worker setup uses `python3 -m venv`.

## Environment Variables

Copy `.env.example` to `.env`.

```env
POSTGRES_DB=docflow
POSTGRES_USER=docflow
POSTGRES_PASSWORD=docflow
POSTGRES_PORT=5432

KAFKA_ENABLED=false
KAFKA_BROKERS=redpanda:9092
KAFKA_INPUT_TOPIC=documents.ingest
KAFKA_OUTPUT_TOPIC=documents.processed
KAFKA_CONSUMER_GROUP=docflow-worker

API_PORT=8080
DATABASE_URL=postgres://docflow:docflow@postgres:5432/docflow?sslmode=disable
```

Notes:

- `KAFKA_ENABLED=false` starts the API in local-only mode without creating a Kafka producer.
- The host-run scripts automatically rewrite `postgres` and `redpanda` service hostnames to `localhost` when needed.

## Running With Docker

### API-only mode

This is the default path. It starts PostgreSQL and the Go API.

```bash
cp .env.example .env
docker compose up --build
```

Verify:

- API health: `http://localhost:8080/healthz`

### Messaging-enabled mode

This starts PostgreSQL, Redpanda, the Go API, and the Python worker.

1. Set `KAFKA_ENABLED=true` in `.env`
2. Start the messaging profile

```bash
docker compose --profile messaging up --build
```

## Running Locally On The Host

### Start the Go API

```bash
./scripts/run-api.sh
```

This script:

- loads `.env` when present
- rewrites `DATABASE_URL` from `postgres` to `localhost` when running outside Docker
- rewrites `KAFKA_BROKERS` from `redpanda:9092` to `localhost:9092` when needed

### Set up the Python worker

```bash
./scripts/setup-worker.sh
```

This creates `.venv` and installs:

- `kafka-python`
- `psycopg[binary]`

### Start the Python worker

```bash
./scripts/run-worker.sh
```

The worker prefers `.venv/bin/python` when available.

## API Endpoints

### `GET /healthz`

Returns:

```json
{"status":"ok"}
```

### `POST /documents`

Current behavior:

- returns `202 Accepted`
- when Kafka is disabled, returns local-only acceptance
- when Kafka is enabled, returns queued status and the input topic name

Kafka disabled response:

```json
{
  "status": "accepted",
  "mode": "local-only"
}
```

Kafka enabled response:

```json
{
  "status": "queued",
  "topic": "documents.ingest"
}
```

The actual request payload and persistence logic are still `TODO`.

## Graceful Shutdown

The Go API handles `SIGINT` and `SIGTERM` by:

- stopping new HTTP requests
- shutting down the HTTP server with a timeout
- closing Kafka and database connections

The Python worker handles `SIGINT` and `SIGTERM` by:

- stopping new poll cycles
- draining the current polled batch
- logging message `partition` and `offset`
- closing consumer and producer connections

## Verification Checklist

1. Copy `.env.example` to `.env`.
2. Run `docker compose up --build`.
3. Open `http://localhost:8080/healthz` and confirm `{"status":"ok"}`.
4. Send `POST http://localhost:8080/documents` and confirm a `202` response.
5. If testing messaging mode, set `KAFKA_ENABLED=true` and run `docker compose --profile messaging up --build`.
6. Confirm the worker starts and subscribes to `documents.ingest`.

## Learning Notes

This repository is currently optimized for structure and experimentation, not feature completeness. If you extend it, keep changes small and explicit:

- define contracts before adding behavior
- keep API, worker, and messaging concerns separate
- add business logic only when the interface and flow are already clear
