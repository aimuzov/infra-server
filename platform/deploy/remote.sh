#!/usr/bin/env bash
# Деплой на самом сервере: подтянуть main, обновить VPN и применить конфиг Caddy.
# GitHub Actions запускает его на каждый пуш в main и при ручном запуске workflow.
# Это единственная команда, разрешённая ключу Actions (command= в authorized_keys).
set -euo pipefail

# Тело обёрнуто в блок: bash читает его целиком до того, как git pull заменит этот файл.
{
	cd /srv/infra-server
	compose=(docker compose --project-directory /srv/infra-server --file /srv/infra-server/platform/compose.yml --env-file /srv/infra-server/.env)

	# Два пуша подряд не должны деплоиться одновременно, второй ждёт первого.
	exec 9>/tmp/infra-deploy.lock
	flock 9

	git pull --ff-only --quiet
	git log -1 --oneline

	MISE_CONFIG_FILE=/root/.config/mise/config.toml /usr/local/bin/mise exec -- bash /srv/infra-server/platform/build.sh

	/usr/local/libexec/infra-server-store-subscription /srv/infra-server/platform/vpn/subscription.env
	platform/vpn/update.sh --allow-stale

	# Сломанный конфиг останавливает деплой здесь, и Caddy продолжает работать со старым.
	# Проверка стоит до up -d, потому что тот пересоздаёт Caddy при любой правке
	# его сервиса в platform/compose.yml. Запускаем в одноразовом контейнере, так как он видит свежие файлы.
	"${compose[@]}" run --rm --no-deps caddy caddy validate --config /etc/caddy/Caddyfile

	"${compose[@]}" up -d --quiet-pull

	# Caddyfile смонтирован отдельным файлом, а git pull кладёт на его место новый файл,
	# то есть запущенный контейнер видит старую версию, пока его не пересоздать.
	# С директорией platform/caddy/sites/ такой проблемы нет, ей хватает reload.
	if docker exec caddy cat /etc/caddy/Caddyfile | cmp -s - platform/caddy/Caddyfile; then
		docker exec caddy caddy reload --config /etc/caddy/Caddyfile
	else
		"${compose[@]}" up -d --force-recreate --no-deps caddy
	fi

	exit
}
