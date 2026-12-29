#!/usr/bin/env bash
set -euo pipefail
platform=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
version=$(git -C "$platform/.." rev-parse --short HEAD 2>/dev/null || printf unknown)
temporary=$(mktemp -d /tmp/infra-server-build.XXXXXX)
trap 'rm -rf "$temporary"' EXIT

cd "$platform"
go build -buildvcs=false -ldflags "-X main.version=$version" -o "$temporary/infra-server-check-memory-limits" ./cmd/check-memory-limits
go build -buildvcs=false -ldflags "-X main.version=$version" -o "$temporary/infra-server-store-subscription" ./cmd/store-subscription
go build -buildvcs=false -ldflags "-X main.version=$version" -o "$temporary/infra-server-site-retention" ./cmd/site-retention

install -d -m 0755 /usr/local/libexec
for binary in infra-server-check-memory-limits infra-server-store-subscription infra-server-site-retention; do
	mv -f "$temporary/$binary" "/usr/local/libexec/$binary"
done
