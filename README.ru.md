<p align="center">
	<a href="README.md"><img src="https://img.shields.io/badge/English-555?logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA2MCAzMCI+PGNsaXBQYXRoIGlkPSJ0Ij48cGF0aCBkPSJNMzAsMTVoMzB2MTV6djE1aC0zMHpoLTMwdi0xNXp2LTE1aDMweiIvPjwvY2xpcFBhdGg+PHBhdGggZD0iTTAsMHYzMGg2MHYtMzB6IiBmaWxsPSIjMDEyMTY5Ii8+PHBhdGggZD0iTTAsMCA2MCwzME02MCwwIDAsMzAiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSI2Ii8+PHBhdGggZD0iTTAsMCA2MCwzME02MCwwIDAsMzAiIGNsaXAtcGF0aD0idXJsKCN0KSIgc3Ryb2tlPSIjQzgxMDJFIiBzdHJva2Utd2lkdGg9IjQiLz48cGF0aCBkPSJNMzAsMHYzME0wLDE1aDYwIiBzdHJva2U9IiNmZmYiIHN0cm9rZS13aWR0aD0iMTAiLz48cGF0aCBkPSJNMzAsMHYzME0wLDE1aDYwIiBzdHJva2U9IiNDODEwMkUiIHN0cm9rZS13aWR0aD0iNiIvPjwvc3ZnPg==" alt="English"></a>
	<img src="https://img.shields.io/badge/%D0%A0%D1%83%D1%81%D1%81%D0%BA%D0%B8%D0%B9-f97316?logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA5IDYiPjxwYXRoIGZpbGw9IiNmZmYiIGQ9Ik0wIDBoOXYzSDB6Ii8+PHBhdGggZmlsbD0iIzAwMzlhNiIgZD0iTTAgMmg5djJIMHoiLz48cGF0aCBmaWxsPSIjZDUyYjFlIiBkPSJNMCA0aDl2MkgweiIvPjwvc3ZnPg==" alt="Русский">
</p>

<p align="center">
	<img src=".github/assets/banner.jpg" alt="infra-server: общий Caddy и VPN-выход" width="100%">
</p>

<p align="center">
	<a href="https://github.com/aimuzov/infra-server/actions/workflows/deploy.yml"><img src="https://img.shields.io/github/actions/workflow/status/aimuzov/infra-server/deploy.yml?branch=main&label=deploy" alt="Deploy"></a>
	<a href="https://caddyserver.com"><img src="https://img.shields.io/badge/Caddy-2.11-1f88c0?logo=caddy&logoColor=white" alt="Caddy"></a>
	<a href="https://github.com/XTLS/Xray-core"><img src="https://img.shields.io/badge/Xray-26.9-555" alt="Xray"></a>
	<a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-2496ed?logo=docker&logoColor=white" alt="Docker Compose"></a>
	<a href="LICENSE"><img src="https://img.shields.io/github/license/aimuzov/infra-server" alt="License"></a>
</p>

<h3 align="center">Общий Caddy и VPN-выход для небольшого сервера с проектами</h3>
<p align="center">Один Caddy на 80/443, у каждого проекта своя папка и свой compose-проект, деплой из GitHub Actions по SSH</p>

Один Caddy держит 80/443, выпускает сертификаты и раскидывает домены по контейнерам проектов.
Проекты не публикуют порты и не знают друг о друге: какой домен куда идёт, знает только
[`platform/caddy/sites/`](platform/caddy/sites).

```mermaid
flowchart LR
    user([Интернет]) -->|80 / 443| caddy[Caddy]
    subgraph server[сервер с проектами]
        caddy -->|сеть edge| apps[контейнеры проектов]
        apps -.->|сеть vpn, по желанию| vpn[Xray-прокси]
    end
    vpn -.-> api([OpenRouter, Telegram, ...])
```

## Сайты

| Домен                                                          | Проект                                                                            | Контейнеры                                   |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------- | -------------------------------------------- |
| [skator.ru](https://skator.ru), [скатор.рф](https://xn--80atnibi.xn--p1ai) | Приватный проект заказчика | `skator-site`, `skator-bot`, `skator-mail` |
| [tatiana-shkatova.ru](https://tatiana-shkatova.ru)             | [aimuzov/shkatova-psychologist](https://github.com/aimuzov/shkatova-psychologist) | `shkatova-psychologist`, `shkatova-chat`     |
| [taplist.aimuzov.online](https://taplist.aimuzov.online)       | [aimuzov/community-taplist](https://github.com/aimuzov/community-taplist)         | `community-taplist`, `community-taplist-api` |
| [codenames.aimuzov.online](https://codenames.aimuzov.online)   | [aimuzov/codenames](https://github.com/aimuzov/codenames)                         | `codenames`, `codenames-relay`               |
| [logist.aimuzov.online](https://logist.aimuzov.online)         | [aimuzov/prestige-logist](https://github.com/aimuzov/prestige-logist)             | `prestige-logist`, `prestige-logist-api`     |
| [sublya.aimuzov.online](https://sublya.aimuzov.online)         | [aimuzov/sublya](https://github.com/aimuzov/sublya)                               | `sublya-site`, `sublya-tunnel`               |
| [lazyvimx.aimuzov.online](https://lazyvimx.aimuzov.online)     | [lazyvimx/site](https://github.com/lazyvimx/site)                                 | `lazyvimx-site`                              |
| [wodlog.aimuzov.online](https://wodlog.aimuzov.online)         | [aimuzov/wodlog](https://github.com/aimuzov/wodlog)                               | `wodlog`, `wodlog-api`                       |
| [sorebody.aimuzov.online](https://sorebody.aimuzov.online)     | [aimuzov/sorebody](https://github.com/aimuzov/sorebody)                           | `sorebody`, `sorebody-api`                   |
| [kaiten-mcp.aimuzov.online](https://kaiten-mcp.aimuzov.online) | [aimuzov/kaiten-mcp](https://github.com/aimuzov/kaiten-mcp)                       | `kaiten-mcp`                                 |
| [thinks-mcp.aimuzov.online](https://thinks-mcp.aimuzov.online) | [aimuzov/thinks-mcp](https://github.com/aimuzov/thinks-mcp)                       | `thinks-mcp`                                 |

## Структура репозитория

В репозитории есть два слоя. `host/` устанавливает и настраивает сервер. `platform/` содержит production runtime.

```text
host/bootstrap.sh                 минимальная установка хоста
host/verify.sh                   проверка хоста без изменений
host/chezmoi/                    исходники Chezmoi для системы, shell и systemd

platform/go.mod                  Go-модуль инструментов платформы
platform/cmd/                    инструменты Go и тесты
platform/build.sh                сборка и атомарная установка инструментов
platform/check.sh                проверки Go, Compose и Caddy
platform/compose.yml             сервисы Caddy и VPN
platform/caddy/                  Caddyfile и файлы маршрутов сайтов
platform/deploy/                 скрипты выкладки сервера и сайтов
platform/vpn/                    обновление Xray из подписки
```

## Структура хоста после bootstrap

```text
/srv/infra-server/               checkout репозитория
/usr/local/libexec/              установленные Go-инструменты и мониторинг хоста
/etc/systemd/system/             юниты под управлением Chezmoi
/etc/ssh/sshd_config.d/          SSH-политика под управлением Chezmoi
/root/.config/fish/              shell-конфигурация под управлением Chezmoi
```

## Как устроен сервер

Зарегистрированные GHCR-проекты чистят старые образы после успешной выкладки и ежедневно.
На сервере остаются текущая версия и одна пригодная предыдущая. Образы всех контейнеров,
включая остановленные, защищены. Незарегистрированные проекты и тома сохраняются.
Добавить существующий проект: `/usr/local/libexec/infra-server-site-retention adopt <project>`;
посмотреть план очистки: `/usr/local/libexec/infra-server-site-retention cleanup --dry-run`.

```
/srv/
  infra-server/     ← этот репо
  <project>/        ← клон репо проекта, там же собирается и запускается
```

- Репо называются `<пространство>-<проект>`: `infra-server`, `infra-site-template`,
  `infra-site-kit`, `shkatova-psychologist`. Папка на сервере повторяет имя репо.
- Один проект -- одна папка `/srv/<project>` и один compose-проект с явным `name:`. Контейнеры,
  тома и сети получают префикс проекта, поэтому проекты не пересекаются.
- Проекты не публикуют порты на хост. Они подключаются к внешней сети `edge`, Caddy ходит к ним
  по имени контейнера. Исключение одно: TURN голосового чата codenames (`codenames-turn`,
  `network_mode: host`) слушает 3478 TCP/UDP и UDP 49160-49999, через Caddy такое не проксируется.
- Проект не пишет за пределы своей папки.
- Сайты выкладываются одним скриптом, [`platform/deploy/site.sh`](platform/deploy/site.sh), ключ сайта запускает его
  с именем проекта и тегом релиза, который Actions передаёт командой ssh: `v1.2.0` или в монорепо
  `docs-v1.2.0` (без тега -- свежий `main`).
  Сборка идёт в systemd-юните `site-deploy@<project>`, поэтому обрыв SSH её не
  останавливает, а `site.sh` транслирует её лог в Actions. Lock `/tmp/sites-deploy.lock` даёт серверу
  собирать по одному сайту, поэтому мерж сразу в несколько репо не собирает их параллельно на
  маленьком сервере. Лог последних выкладок: `journalctl -u site-deploy@<project>`.
- Каждый репо, публичный тоже, тянется на сервер по SSH своим read-only deploy key. В
  организации должны быть разрешены deploy keys (`deploy_keys_enabled_for_repositories`).

## Выкладка

Пуш в `main` запускает GitHub Actions: сначала `shellcheck` и `caddy validate`, затем вход по SSH
на сервер. Там ключ привязан к [`platform/deploy/remote.sh`](platform/deploy/remote.sh): он подтягивает `main`,
обновляет VPN-выход и применяет конфиг Caddy. Битый конфиг работающий не заменит. Повторить
выкладку без пуша:

```bash
gh workflow run deploy.yml
```

Ключ в `authorized_keys` сервера ограничен одной командой:

```
command="git -C /srv/infra-server pull --ff-only --quiet && /srv/infra-server/platform/deploy/remote.sh",restrict ssh-ed25519 ... github-actions@infra-server
```

Приватная половина лежит в секрете `DEPLOY_SSH_KEY` репозитория.

## Секреты

VPN_SUBSCRIPTION_URL хранится в GitHub Secrets. Деплой передаёт его JSON через stdin SSH и сохраняет в platform/vpn/subscription.env с правами 0600. Остальные секреты остаются в .env. Таймер читает сохранённую подписку.

[`.env.example`](.env.example) содержит список серверных переменных:

| Переменная                               | Кто читает                                                                           |
| ---------------------------------------- | ------------------------------------------------------------------------------------ |
| `VPN_SUBSCRIPTION_URL`                   | `platform/vpn/update.sh` -- подписка, из которой собирается конфиг Xray                       |
| `TAPLIST_EDITOR_HASH`                    | `platform/caddy/sites/community-taplist.caddy` -- bcrypt-хеш для `basic_auth` редактора             |
| `REABICA_AUTH_USER`, `REABICA_AUTH_HASH` | `platform/caddy/sites/reabica.caddy` -- логин и bcrypt-хеш для `basic_auth`, закрывающего весь сайт |

Свой секрет сайту: сослаться на него как `{$NAME}` в `platform/caddy/sites/<project>.caddy` и передать сервису
`caddy` в `platform/compose.yml` поштучно, чтобы остальной `.env` в Caddy не попадал:

```yaml
environment:
  NAME: ${NAME:?NAME is not set, see .env.example}
```

Значения с `$` (bcrypt-хеши) -- в одинарных кавычках. Хеш пароля:

```bash
docker run --rm -it caddy:2.11-alpine caddy hash-password
```

## Новый проект

1. В compose проекта: `name: <project>`, у каждого сервиса уникальный `container_name`, сеть
   `edge` как `external: true`, без `ports:`.
2. Deploy key на сервере:

   ```bash
   ssh projects 'ssh-keygen -q -t ed25519 -N "" -C "projects-server:<project>" -f ~/.ssh/<project> &&
     printf "Host github-<project>\n\tHostName github.com\n\tUser git\n\tIdentityFile ~/.ssh/<project>\n\tIdentitiesOnly yes\n\n" >> ~/.ssh/config &&
     cat ~/.ssh/<project>.pub'
   ```

   Публичный ключ -- в репо:

   ```bash
   gh repo deploy-key add key.pub -R <org>/<repo> --title projects-server
   ```

3. Клонировать проект:

   ```bash
   ssh projects git clone github-<project>:<org>/<repo>.git /srv/<project>
   ```

   Если в репо есть `.env.example`, заполнить по нему `/srv/<project>/.env`: без этого файла
   сборка остановится до compose.

4. Для сайта -- пустить выкладку из его GitHub Actions: публичную половину нового ключа дописать в
   `/root/.ssh/authorized_keys`, приватную положить в секрет репо `DEPLOY_SSH_KEY`, затем
   выставить переменной репо `DEPLOY_ENABLED` значение `true`: без неё сайты из
   infra-site-template пропускают джобу деплоя:

   ```
   command="/srv/infra-server/platform/deploy/site.sh <project>",restrict ssh-ed25519 ... github-actions@<project>
   ```

5. Добавить `platform/caddy/sites/<project>.caddy` с `import common` и `reverse_proxy <container_name>:<port>`,
   направить DNS домена на сервер и запушить `main`. `common` ставит заголовки безопасности,
   собственный `Permissions-Policy` сайта важнее, см. [`codenames.caddy`](platform/caddy/sites/codenames.caddy).
6. Первая сборка: запустить Release сайта вручную или `ssh projects /srv/infra-server/platform/deploy/site.sh <project>`.

## VPN-выход

Сервер стоит в РФ, и часть внешних API (OpenRouter, Telegram) отсюда недоступна. Для этого есть
контейнер `vpn`: Xray с HTTP-прокси `vpn:3128` и SOCKS `vpn:1080` на профиле "Всё и сразу" из
подписки. Маршруты профиля остаются как есть: российские адреса идут напрямую, остальное через
европейские ноды, а если они лежат -- через запасные цепочки.

Проект подключается по желанию, в своём compose:

```yaml
services:
  app:
    environment:
      HTTPS_PROXY: http://vpn:3128
      NODE_USE_ENV_PROXY: "1" # только для Node 24+: без этого fetch прокси не видит
    networks:
      - vpn

networks:
  vpn:
    name: vpn
    external: true
```

Обновление требует ровно один профиль "Всё и сразу" и проверяет его через Xray до замены. После смены конфига контейнер VPN пересоздаётся. При ошибке пересоздания возвращается предыдущий файл.

Конфиг пересобирает `platform/vpn/update.sh` на каждой выкладке и раз в сутки по `vpn-update.timer`.
Проверка с сервера:

```bash
docker run --rm --network vpn curlimages/curl -sx http://vpn:3128 https://www.cloudflare.com/cdn-cgi/trace
```

## Сервер с нуля

1. Docker Engine из apt-репозитория docker.com и `apt install jq`.
2. Файрвол: `ufw allow 22/tcp`, `ufw allow 80/tcp`, `ufw allow 443` (TCP и UDP для HTTP/3),
   для TURN codenames `ufw allow 3478` и `ufw allow 49160:49999/udp`.
3. Сети: `docker network create edge` и `docker network create vpn`.
4. Deploy key для этого репо (см. [Новый проект](#новый-проект)), затем
   `git clone github-infra-server:aimuzov/infra-server.git /srv/infra-server`.
5. `/srv/infra-server/.env` по образцу [`.env.example`](.env.example), затем один раз
   `platform/deploy/remote.sh`.
6. Запустите [`host/verify.sh`](host/verify.sh), чтобы проверить хост без изменений.
7. Профиль оболочки устанавливает host-профиль Chezmoi.
   См. [Оболочка сервера](#оболочка-сервера).

## Оболочка сервера

Профиль root управляется через [`host/chezmoi`](host/chezmoi). Он устанавливает fish, fzf,
zoxide, fd, bat и Oh My Posh через mise, затем устанавливает terminfo Ghostty. Bash остаётся
login shell, интерактивный SSH переключается в fish. Существующее содержимое `.bashrc`
сохраняется, первая резервная копия находится в `/root/.local/state/infra-server/shell-backup`.

Конфиг, темы и плагины проверяются вместе с этим репозиторием.

После применения Chezmoi переподключиться через `ssh projects` и проверить prompt.

## Лицензия

[MIT](LICENSE)

Для production-контейнеров обязательны лимиты RAM и swap.

При деплое platform/vpn/update.sh --allow-stale может использовать прежний конфиг после проверки Xray. Workflow показывает предупреждение и продолжает работу. Ежедневный таймер сохраняет строгий режим. Без исправного сохранённого конфига деплой останавливается.

Новый конфиг проходит проверку до атомарной подмены. Если перезапуск не удался, скрипт восстанавливает прежний конфиг и запускает VPN с ним.
