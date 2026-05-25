#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ROOT_DIR}/.env"

if [[ -f "${ENV_FILE}" ]]; then
  # Export local development variables for the child process.
  set -a
  # shellcheck disable=SC1090
  source "${ENV_FILE}"
  set +a
fi

if [[ "${DATABASE_URL:-}" == *"@postgres:"* ]]; then
  DATABASE_URL="${DATABASE_URL//@postgres:/@localhost:}"
  export DATABASE_URL
fi

if [[ "${KAFKA_BROKERS:-}" == "redpanda:9092" ]]; then
  KAFKA_BROKERS="localhost:9092"
  export KAFKA_BROKERS
fi

cd "${ROOT_DIR}/go-api"
exec go run ./cmd/api
