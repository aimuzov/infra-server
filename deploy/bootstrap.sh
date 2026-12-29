#!/usr/bin/env bash
# Prepare a fresh Debian projects server before the first infrastructure deploy.
set -euo pipefail

if [[ $EUID != 0 || $(uname -s) != Linux || $(dpkg --print-architecture) != amd64 ]]; then
	echo 'The projects-server bootstrap requires root on Debian amd64.' >&2
	exit 1
fi

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
export DEBIAN_FRONTEND=noninteractive

apt-get update
apt-get install -y --no-install-recommends \
	ca-certificates \
	curl \
	git \
	jq \
	python3 \
	rsync \
	ufw \
	zram-tools \
	gnupg

install -m 0755 -d /etc/apt/keyrings
if [[ ! -s /etc/apt/keyrings/docker.asc ]]; then
	curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc
	chmod a+r /etc/apt/keyrings/docker.asc
fi
# shellcheck source=/etc/os-release
codename=$(. /etc/os-release && printf '%s' "$VERSION_CODENAME")
printf 'deb [arch=%s signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/debian %s stable\n' \
	"$(dpkg --print-architecture)" "$codename" > /etc/apt/sources.list.d/docker.list
# Debian's standalone docker-compose package conflicts with Docker's Compose plugin.
if dpkg-query -W -f='${Status}' docker-compose 2>/dev/null | grep -q '^install ok installed$'; then
	apt-get remove -y docker-compose
fi
apt-get update
apt-get install -y --no-install-recommends \
	docker-ce \
	docker-ce-cli \
	containerd.io \
	docker-buildx-plugin \
	docker-compose-plugin

systemctl enable --now docker.service

if [[ ! -x /usr/local/bin/mise ]]; then
	MISE_INSTALL_PATH=/usr/local/bin/mise sh -c 'curl -fsSL https://mise.run | sh'
fi
MISE_CONFIG_FILE="$repo/.mise.toml" /usr/local/bin/mise install --yes
MISE_CONFIG_FILE="$repo/.mise.toml" /usr/local/bin/mise exec -- chezmoi --source "$repo/host/chezmoi" apply

install -D -m 0644 "$repo/host/chezmoi/home/dot_local/share/chezmoi-host/etc/default/zramswap" /etc/default/zramswap
systemctl daemon-reload
systemctl enable --now zramswap.service

if ! docker network inspect edge >/dev/null 2>&1; then
	docker network create edge
fi
if ! docker network inspect vpn >/dev/null 2>&1; then
	docker network create vpn
fi

printf 'Projects server bootstrap completed.\n'
