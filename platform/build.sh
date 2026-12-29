#!/usr/bin/env bash
set -euo pipefail
platform=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
temporary=$(mktemp -d /tmp/infra-server-build.XXXXXX)
trap 'rm -rf "$temporary"' EXIT

cd "$platform"
go build -o "$temporary/infra-server-check-memory-limits" ./cmd/check-memory-limits
go build -o "$temporary/infra-server-store-subscription" ./cmd/store-subscription
go build -o "$temporary/infra-server-site-retention" ./cmd/site-retention

install -d -m 0755 /usr/local/libexec
for binary in infra-server-check-memory-limits infra-server-store-subscription infra-server-site-retention; do
	mv -f "$temporary/$binary" "/usr/local/libexec/$binary"
done
