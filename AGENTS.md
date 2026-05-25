# Project: AI DocFlow

Learning-focused event-driven document processing scaffold.

## Goal

Build and evolve a small AI document processing platform with clear service boundaries, explicit messaging flow, and minimal business logic until the design is approved.

## Core Rules

- Work in learning-focused mode.
- Explain the plan before editing files.
- Prefer small, reviewable changes.
- Generate structure, boilerplate, and wiring first.
- Do not implement business logic unless explicitly asked.
- Leave `TODO` comments where business logic belongs.
- Keep code simple, readable, and production-friendly.
- Prefer explicit code over clever abstractions.
- Ask before adding new major dependencies.
- After changes, summarize what changed and how to verify.

## Implementation Bias

- Scaffold interfaces, structure, and runtime wiring before deeper behavior.
- Keep responsibilities obvious across API, storage, messaging, and worker code.
- Separate transport, service orchestration, persistence, and background processing concerns.
- Follow SOLID and clean-code principles without overengineering.
- Do not invent product rules or AI behavior when the codebase only needs placeholders.

## Current Stack

- Go API
  - standard library HTTP server
  - `pgx` for PostgreSQL access
  - `sarama` for Kafka-compatible producer wiring
- Python worker
  - `kafka-python`
  - `psycopg`
- PostgreSQL
- Kafka / Redpanda
- Docker Compose

## Current Architecture

- `go-api` handles HTTP endpoints, config loading, DB wiring, and optional Kafka producer setup.
- `python-worker` handles Kafka consumption, placeholder document processing, and processed-event publishing.
- `postgres` stores application data.
- `redpanda` provides a Kafka-compatible event bus when messaging mode is enabled.

Current code intentionally leaves business workflows as `TODO`.

## Repository Structure

```text
.
├── .env.example
├── AGENTS.md
├── README.md
├── docker-compose.yml
├── go-api/
│   ├── cmd/api/
│   ├── internal/
│   │   ├── app/
│   │   ├── config/
│   │   ├── httpapi/
│   │   ├── messaging/
│   │   └── storage/
│   ├── go.mod
│   └── Dockerfile
├── python-worker/
│   ├── worker/
│   ├── requirements.txt
│   └── Dockerfile
└── scripts/
    ├── run-api.sh
    ├── run-worker.sh
    └── setup-worker.sh
```

## Project Flows

### Default local-only flow

1. Client calls `POST /documents`
2. Go API accepts the request
3. API returns a local-only accepted response when Kafka is disabled

### Messaging-enabled flow

1. Client calls `POST /documents`
2. Go API accepts the request
3. API publishes to `documents.ingest`
4. Python worker consumes the ingestion event
5. Worker runs placeholder processing
6. Worker publishes to `documents.processed`

## Working Rules For This Repo

- Treat `README.md` as the source of truth for current runtime behavior.
- Keep `go-api/internal/httpapi`, `go-api/internal/storage`, and `go-api/internal/messaging` separated.
- Keep Python worker code small and easy to trace from `main.py`.
- When behavior is not implemented, preserve or add explicit `TODO` markers instead of guessing requirements.
- Do not document or scaffold services that are not present in the repo unless explicitly asked.
- If NestJS is introduced later, keep controller/service/module boundaries explicit and avoid mixing its conventions into the current Go code unless the user requests that migration.

## Preferred Workflow Order

Use these skills in order when the task benefits from a structured workflow:

1. `analyst`
2. `devil-advocate`
3. `backend-engineer`
4. `frontend-engineer`
5. `backend-implement`
6. `frontend-implement`
7. `code-reviewer`
8. `security-reviewer`
9. `qa-engineer`

## Verification Expectations

After making changes, prefer lightweight verification that matches the scope:

- inspect touched files for consistency
- run the smallest relevant command or startup path when practical
- document anything not verified

Typical verification paths in this repo:

- `docker compose up --build`
- `docker compose --profile messaging up --build`
- `./scripts/run-api.sh`
- `./scripts/setup-worker.sh`
- `./scripts/run-worker.sh`
