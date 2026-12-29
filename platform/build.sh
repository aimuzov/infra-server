#!/usr/bin/env bash
set -euo pipefail
repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
install -d -m 0755 /usr/local/libexec
go build -o /usr/local/libexec/infra-server-check-memory-limits "$repo/platform/cmd/check-memory-limits"
go build -o /usr/local/libexec/infra-server-store-subscription "$repo/platform/cmd/store-subscription"
go build -o /usr/local/libexec/infra-server-site-retention "$repo/platform/cmd/site-retention"
