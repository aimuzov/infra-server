#!/usr/bin/env bash
set -euo pipefail
platform=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

cd "$platform"
test -z "$(gofmt -l .)"
go test ./...
go vet ./...

export TAPLIST_EDITOR_HASH=${TAPLIST_EDITOR_HASH:-ci}
export REABICA_AUTH_USER=${REABICA_AUTH_USER:-ci}
export REABICA_AUTH_HASH=${REABICA_AUTH_HASH:-ci}
docker compose --file "$platform/compose.yml" config --format json | go run ./cmd/check-memory-limits

docker run --rm \
	-v "$platform/caddy/Caddyfile:/etc/caddy/Caddyfile:ro" \
	-v "$platform/caddy/sites:/etc/caddy/sites:ro" \
	caddy:2.11-alpine sh -c \
	'TAPLIST_EDITOR_HASH="$(caddy hash-password --plaintext ci)" REABICA_AUTH_USER=ci REABICA_AUTH_HASH="$(caddy hash-password --plaintext ci)" caddy validate --config /etc/caddy/Caddyfile'

printf 'Platform checks passed.\n'
