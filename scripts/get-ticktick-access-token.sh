#!/usr/bin/env bash
set -euo pipefail

# Optional helper for local development only.
# You must provide your own TickTick OAuth application credentials.

CLIENT_ID="${TICKTICK_CLIENT_ID:-}"
CLIENT_SECRET="${TICKTICK_CLIENT_SECRET:-}"
REDIRECT_URI="${TICKTICK_REDIRECT_URI:-http://127.0.0.1:8080}"
SCOPE="${TICKTICK_SCOPE:-tasks:read}"

if [[ -z "${CLIENT_ID}" ]]; then
  echo "TICKTICK_CLIENT_ID is required" >&2
  exit 1
fi

if [[ -z "${CLIENT_SECRET}" ]]; then
  echo "TICKTICK_CLIENT_SECRET is required" >&2
  exit 1
fi

if [[ "${1:-}" == "authorize-url" ]]; then
  printf 'https://ticktick.com/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&state=local-test\n' \
    "${CLIENT_ID}" "${REDIRECT_URI}" "${SCOPE}"
  exit 0
fi

if [[ "${1:-}" == "exchange" ]]; then
  CODE="${2:-}"
  if [[ -z "${CODE}" ]]; then
    echo "Usage: $0 exchange <authorization-code>" >&2
    exit 1
  fi

  exec curl --silent --show-error --fail \
    -X POST https://ticktick.com/oauth/token \
    -H 'Content-Type: application/x-www-form-urlencoded' \
    --data-urlencode 'grant_type=authorization_code' \
    --data-urlencode "client_id=${CLIENT_ID}" \
    --data-urlencode "client_secret=${CLIENT_SECRET}" \
    --data-urlencode "code=${CODE}" \
    --data-urlencode "redirect_uri=${REDIRECT_URI}"
fi

cat <<EOF
Usage:
  $0 authorize-url
  $0 exchange <authorization-code>

This helper is optional and intended for local setup only.
You must supply your own TickTick OAuth app credentials.

Environment:
  TICKTICK_CLIENT_ID
  TICKTICK_CLIENT_SECRET
  TICKTICK_REDIRECT_URI   (optional, default: http://127.0.0.1:8080)
  TICKTICK_SCOPE          (optional, default: tasks:read)
EOF
