#!/usr/bin/env bash
# Verify the projects host baseline without changing the server.
set -euo pipefail

if [[ $EUID != 0 || $(uname -s) != Linux || $(dpkg --print-architecture) != amd64 ]]; then
	echo 'The projects-host verification requires root on Debian amd64.' >&2
	exit 1
fi

require_command() {
	command -v "$1" >/dev/null || { echo "Missing command: $1" >&2; exit 1; }
}

require_package() {
	local package=$1
	[[ $(dpkg-query -W -f='${Status}' "$package" 2>/dev/null || true) == 'install ok installed' ]] || {
		echo "Missing package: $package" >&2
		exit 1
	}
}

require_file() {
	[[ -f $1 ]] || { echo "Missing file: $1" >&2; exit 1; }
}

require_active_timer() {
	systemctl is-active --quiet "$1" || { echo "Inactive timer: $1" >&2; exit 1; }
}

export PATH="/root/.local/share/mise/shims:$PATH"

for command_name in docker fish fzf go mise oh-my-posh sshd systemctl ufw swapon infocmp; do
	require_command "$command_name"
done

for package in ca-certificates curl git gnupg jq ncurses-bin openssh-server rsync ufw zram-tools; do
	require_package "$package"
done

for directory in /srv/infra-server /srv/backups /srv/projects; do
	[[ -d $directory ]] || { echo "Missing directory: $directory" >&2; exit 1; }
done

for network in edge vpn; do
	docker network inspect "$network" >/dev/null || { echo "Missing Docker network: $network" >&2; exit 1; }
done

docker info >/dev/null
ufw status | grep -q '^Status: active$' || { echo 'UFW is inactive' >&2; exit 1; }
grep -qx 'PERCENT=50' /etc/default/zramswap || { echo 'zram PERCENT is not 50' >&2; exit 1; }
swapon --show=NAME --noheadings | grep -qx '/dev/zram0' || { echo 'zram swap is inactive' >&2; exit 1; }

for timer in docker-prune.timer infra-server-memory-monitor.timer vpn-update.timer; do
	require_active_timer "$timer"
done

for file in \
	/etc/ssh/sshd_config.d/10-no-passwords.conf \
	/etc/systemd/system/docker-prune.service \
	/etc/systemd/system/docker-prune.timer \
	/etc/systemd/system/infra-server-memory-monitor.service \
	/etc/systemd/system/infra-server-memory-monitor.timer \
	/etc/systemd/system/site-deploy@.service \
	/etc/systemd/system/vpn-update.service \
	/etc/systemd/system/vpn-update.timer \
	/root/.config/fish/config.fish \
	/root/.config/oh-my-posh/config.json \
	/usr/local/libexec/infra-server-memory-monitor; do
	require_file "$file"
done

for file in \
	/usr/local/libexec/infra-server-check-memory-limits \
	/usr/local/libexec/infra-server-site-retention \
	/usr/local/libexec/infra-server-store-subscription; do
	require_file "$file"
done

for binary in \
	infra-server-check-memory-limits \
	infra-server-site-retention \
	infra-server-store-subscription; do
	"/usr/local/libexec/$binary" --version | grep -q "^$binary " || {
		echo "Missing build version: $binary" >&2
		exit 1
	}
done

if expected_version=$(git -C /srv/infra-server rev-parse --short HEAD 2>/dev/null); then
	for binary in \
		infra-server-check-memory-limits \
		infra-server-site-retention \
		infra-server-store-subscription; do
		"/usr/local/libexec/$binary" --version | grep -q " $expected_version$" || {
			echo "Stale build version: $binary" >&2
			exit 1
		}
	done
fi

sshd -t
while IFS= read -r fish_file; do
	fish --no-config --no-execute "$fish_file"
done < <(find /root/.config/fish -type f -name '*.fish' -print)
TERM=xterm-ghostty infocmp >/dev/null
oh-my-posh --version >/dev/null

printf 'Projects host verification passed.\n'
