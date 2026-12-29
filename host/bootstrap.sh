#!/usr/bin/env bash
# Install Chezmoi and apply the projects-host profile on a fresh Debian server.
set -euo pipefail

if [[ $EUID != 0 || $(uname -s) != Linux || $(dpkg --print-architecture) != amd64 ]]; then
	echo 'The projects-server bootstrap requires root on Debian amd64.' >&2
	exit 1
fi

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
export DEBIAN_FRONTEND=noninteractive

apt-get update
apt-get install -y --no-install-recommends ca-certificates curl git

if [[ ! -x /usr/local/bin/mise ]]; then
	MISE_INSTALL_PATH=/usr/local/bin/mise sh -c 'curl -fsSL https://mise.run | sh'
fi
MISE_CONFIG_FILE="$repo/.mise.toml" /usr/local/bin/mise install --yes
MISE_CONFIG_FILE="$repo/.mise.toml" /usr/local/bin/mise exec -- chezmoi --source "$repo/host/chezmoi" apply
MISE_CONFIG_FILE="$repo/.mise.toml" /usr/local/bin/mise exec -- bash "$repo/platform/build.sh"

printf 'Projects server bootstrap completed.\n'
