#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${BRIDGE_ENV_FILE:-$ROOT_DIR/.env.local}"

if [[ -f "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

export BRIDGE_SQLITE_PATH="${BRIDGE_SQLITE_PATH:-$ROOT_DIR/.data/bridge.db}"

mkdir -p "$(dirname "$BRIDGE_SQLITE_PATH")"

cd "$ROOT_DIR"
exec go run ./cmd/bridge sync once
