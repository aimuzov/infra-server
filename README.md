<p align="center">
	<img src="https://img.shields.io/badge/English-f97316?logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA2MCAzMCI+PGNsaXBQYXRoIGlkPSJ0Ij48cGF0aCBkPSJNMzAsMTVoMzB2MTV6djE1aC0zMHpoLTMwdi0xNXp2LTE1aDMweiIvPjwvY2xpcFBhdGg+PHBhdGggZD0iTTAsMHYzMGg2MHYtMzB6IiBmaWxsPSIjMDEyMTY5Ii8+PHBhdGggZD0iTTAsMCA2MCwzME02MCwwIDAsMzAiIHN0cm9rZT0iI2ZmZiIgc3Ryb2tlLXdpZHRoPSI2Ii8+PHBhdGggZD0iTTAsMCA2MCwzME02MCwwIDAsMzAiIGNsaXAtcGF0aD0idXJsKCN0KSIgc3Ryb2tlPSIjQzgxMDJFIiBzdHJva2Utd2lkdGg9IjQiLz48cGF0aCBkPSJNMzAsMHYzME0wLDE1aDYwIiBzdHJva2U9IiNmZmYiIHN0cm9rZS13aWR0aD0iMTAiLz48cGF0aCBkPSJNMzAsMHYzME0wLDE1aDYwIiBzdHJva2U9IiNDODEwMkUiIHN0cm9rZS13aWR0aD0iNiIvPjwvc3ZnPg==" alt="English">
	<a href="README.ru.md"><img src="https://img.shields.io/badge/%D0%A0%D1%83%D1%81%D1%81%D0%BA%D0%B8%D0%B9-555?logo=data:image/svg%2bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA5IDYiPjxwYXRoIGZpbGw9IiNmZmYiIGQ9Ik0wIDBoOXYzSDB6Ii8+PHBhdGggZmlsbD0iIzAwMzlhNiIgZD0iTTAgMmg5djJIMHoiLz48cGF0aCBmaWxsPSIjZDUyYjFlIiBkPSJNMCA0aDl2MkgweiIvPjwvc3ZnPg==" alt="Русский"></a>
</p>

<p align="center">
	<img src=".github/assets/banner.en.jpg" alt="infra-server: Caddy front door and VPN egress" width="100%">
</p>

<p align="center">
	<a href="https://github.com/aimuzov/infra-server/actions/workflows/deploy.yml"><img src="https://img.shields.io/github/actions/workflow/status/aimuzov/infra-server/deploy.yml?branch=main&label=deploy" alt="Deploy"></a>
	<a href="https://caddyserver.com"><img src="https://img.shields.io/badge/Caddy-2.11-1f88c0?logo=caddy&logoColor=white" alt="Caddy"></a>
	<a href="https://github.com/XTLS/Xray-core"><img src="https://img.shields.io/badge/Xray-26.9-555" alt="Xray"></a>
	<a href="https://docs.docker.com/compose/"><img src="https://img.shields.io/badge/Docker-Compose-2496ed?logo=docker&logoColor=white" alt="Docker Compose"></a>
	<a href="LICENSE"><img src="https://img.shields.io/github/license/aimuzov/infra-server" alt="License"></a>
</p>

<h3 align="center">Shared Caddy front door and VPN egress for a small projects server</h3>
<p align="center">One Caddy on 80/443, every project in its own folder and compose project, deploys from GitHub Actions over SSH</p>

One Caddy owns ports 80/443 on the server, issues TLS certificates and routes each domain to its
project's container. Projects never publish ports and never touch each other: the only place
that knows which domain goes where is [`platform/caddy/sites/`](platform/caddy/sites).

```mermaid
flowchart LR
    user([Internet]) -->|80 / 443| caddy[Caddy]
    subgraph server[projects server]
        caddy -->|network edge| apps[project containers]
        apps -.->|network vpn, optional| vpn[Xray proxy]
    end
    vpn -.-> api([OpenRouter, Telegram, ...])
```

## Sites

| Domain                                                         | Project                                                                           | Containers                                   |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------- | -------------------------------------------- |
| [skator.ru](https://skator.ru), [скатор.рф](https://xn--80atnibi.xn--p1ai) | Private client project | `skator-site`, `skator-bot`, `skator-mail` |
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
| [peeshet.aimuzov.online](https://peeshet.aimuzov.online)       | [aimuzov/peeshet](https://github.com/aimuzov/peeshet)                             | `peeshet`, `peeshet-tunnel`                  |

## Repository layout

The repository contains two layers. `host/` installs and configures the server. `platform/` contains the production runtime.

```text
host/bootstrap.sh                 minimal host entrypoint
host/verify.sh                   read-only host verification
host/chezmoi/                    Chezmoi source for system, shell and systemd

platform/go.mod                  Go module for platform tools
platform/cmd/                    Go tools and tests
platform/build.sh                builds and atomically installs platform tools
platform/check.sh                runs Go, Compose and Caddy checks
platform/compose.yml             Caddy and VPN services
platform/caddy/                  Caddyfile and one site file per route
platform/deploy/                 server and site deployment scripts
platform/vpn/                    Xray subscription updater
```

## Host layout after bootstrap

```text
/srv/infra-server/               repository checkout
/usr/local/libexec/              installed Go tools and host monitor
/etc/systemd/system/             Chezmoi-managed units
/etc/ssh/sshd_config.d/          Chezmoi-managed SSH policy
/root/.config/fish/              Chezmoi-managed shell configuration
```

## Server conventions

Registered GHCR projects rotate images after a healthy deployment and daily. The current
version and one usable previous version stay local. All container references, including
stopped containers, are protected. Unregistered projects and volumes are left alone.
Register an existing project with `/usr/local/libexec/infra-server-site-retention adopt <project>`;
preview cleanup with `/usr/local/libexec/infra-server-site-retention cleanup --dry-run`.

```
/srv/
  infra-server/     ← this repo
  <project>/        ← clone of the project repo, built and run in place
```

- Repos are named `<space>-<project>`: `infra-server`, `infra-site-template`,
  `infra-site-kit`, `shkatova-psychologist`. The server folder mirrors the repo name.
- One project — one folder `/srv/<project>` and one compose project with an explicit `name:`.
  Containers, volumes and networks get the project prefix, so projects never collide.
- Projects publish no host ports. They join the external `edge` network and Caddy reaches them by
  container name. The one exception is the codenames voice chat TURN (`codenames-turn`,
  `network_mode: host`) on 3478 TCP/UDP and UDP 49160-49999, which Caddy can't proxy.
- A project never writes outside its folder.
- Sites deploy with one script, [`platform/deploy/site.sh`](platform/deploy/site.sh), the key of a site runs it with
  the project name and the release tag Actions sends as the ssh command, `v1.2.0` or, in a monorepo,
  `docs-v1.2.0` (without one, the newest
  `main`). The build runs in the systemd unit `site-deploy@<project>`, so a dropped SSH
  connection doesn't stop it, and `site.sh` streams its log to Actions. The lock
  `/tmp/sites-deploy.lock` lets the server build one site at a time, so a merge into several repos
  at once doesn't build them in parallel on the small server. The log of the last deploys:
  `journalctl -u site-deploy@<project>`.
- Every repo, public ones included, is pulled over SSH with its own read-only deploy key. Deploy
  keys must be enabled for the organization (`deploy_keys_enabled_for_repositories`).

## Deploy

A push to `main` triggers GitHub Actions: `shellcheck` and `caddy validate` first, then an SSH
login to the server. There the key is pinned to [`platform/deploy/remote.sh`](platform/deploy/remote.sh), which
pulls `main`, refreshes the VPN egress and applies the Caddy config. A broken config never
replaces the running one. To redeploy without a push:

```bash
gh workflow run deploy.yml
```

The key in the server's `authorized_keys` is restricted to a single command:

```
command="git -C /srv/infra-server pull --ff-only --quiet && /srv/infra-server/platform/deploy/remote.sh",restrict ssh-ed25519 ... github-actions@infra-server
```

Its private half is the `DEPLOY_SSH_KEY` repository secret.

## Secrets

VPN_SUBSCRIPTION_URL is a GitHub Actions repository secret. Deploy sends it as JSON over SSH stdin and stores it in platform/vpn/subscription.env with mode 0600. Other server secrets stay in .env. The daily timer reads the saved VPN secret.

[`.env.example`](.env.example) lists the server variables:

| Variable                                 | Used by                                                                                       |
| ---------------------------------------- | --------------------------------------------------------------------------------------------- |
| `VPN_SUBSCRIPTION_URL`                   | `platform/vpn/update.sh` — subscription the Xray config is built from                                  |
| `TAPLIST_EDITOR_HASH`                    | `platform/caddy/sites/community-taplist.caddy` — bcrypt hash for the editor's `basic_auth`                   |
| `REABICA_AUTH_USER`, `REABICA_AUTH_HASH` | `platform/caddy/sites/reabica.caddy` — login and bcrypt hash for the `basic_auth` that closes the whole site |

To give a site its own secret, reference it as `{$NAME}` in `platform/caddy/sites/<project>.caddy` and pass it to
the `caddy` service in `platform/compose.yml` one by one, so the rest of `.env` stays out of Caddy:

```yaml
environment:
  NAME: ${NAME:?NAME is not set, see .env.example}
```

Values containing `$` (bcrypt hashes) go in single quotes. A password hash is made with:

```bash
docker run --rm -it caddy:2.11-alpine caddy hash-password
```

## Adding a project

1. In the project's compose: `name: <project>`, a unique `container_name` per service, the `edge`
   network as `external: true`, no `ports:`.
2. Create a deploy key on the server:

   ```bash
   ssh projects 'ssh-keygen -q -t ed25519 -N "" -C "projects-server:<project>" -f ~/.ssh/<project> &&
     printf "Host github-<project>\n\tHostName github.com\n\tUser git\n\tIdentityFile ~/.ssh/<project>\n\tIdentitiesOnly yes\n\n" >> ~/.ssh/config &&
     cat ~/.ssh/<project>.pub'
   ```

   and add the public key to the repo:

   ```bash
   gh repo deploy-key add key.pub -R <org>/<repo> --title projects-server
   ```

3. Clone the project:

   ```bash
   ssh projects git clone github-<project>:<org>/<repo>.git /srv/<project>
   ```

   When the repo has `.env.example`, fill `/srv/<project>/.env` from it: without that file the
   build stops before compose.

4. For a site, let its GitHub Actions deploy: add the public half of a new key to
   `/root/.ssh/authorized_keys` and the private half to the repo secret `DEPLOY_SSH_KEY`, then set
   the repo variable `DEPLOY_ENABLED` to `true`, since sites from infra-site-template skip the
   deploy job without it:

   ```
   command="/srv/infra-server/platform/deploy/site.sh <project>",restrict ssh-ed25519 ... github-actions@<project>
   ```

5. Add `platform/caddy/sites/<project>.caddy` with `import common` and `reverse_proxy <container_name>:<port>`,
   point the domain's DNS at the server and push to `main`. `common` sets the security headers,
a site's own `Permissions-Policy` wins over it, see [`codenames.caddy`](platform/caddy/sites/codenames.caddy).
6. The first build: run the site's Release by hand or `ssh projects /srv/infra-server/platform/deploy/site.sh <project>`.

## VPN egress

The server is hosted in Russia, where some external APIs (OpenRouter, Telegram) are unreachable.
The `vpn` container runs Xray with an HTTP proxy on `vpn:3128` and SOCKS on `vpn:1080`, using the
"Всё и сразу" profile from the subscription as is: Russian addresses go direct, the rest through
European nodes, with fallback chains if those are down.

Projects opt in from their compose:

```yaml
services:
  app:
    environment:
      HTTPS_PROXY: http://vpn:3128
      NODE_USE_ENV_PROXY: "1" # Node 24+ only: without it fetch ignores the proxy
    networks:
      - vpn

networks:
  vpn:
    name: vpn
    external: true
```

The updater requires exactly one aggregate profile and validates it with Xray before replacement. Changed configs recreate the VPN container; a failed recreation restores the previous file.

`platform/vpn/update.sh` runs on every deploy and once a day via `vpn-update.timer`. Check from the server:

```bash
docker run --rm --network vpn curlimages/curl -sx http://vpn:3128 https://www.cloudflare.com/cdn-cgi/trace
```

## Server from scratch

Start with a clean Debian 13 amd64 server and a root SSH session.

1. Install the bootstrap prerequisites and clone this public repository.

   ```bash
   apt-get update
   apt-get install -y --no-install-recommends ca-certificates curl git
   git clone https://github.com/aimuzov/infra-server.git /srv/infra-server
   ```

2. Run [`host/bootstrap.sh`](host/bootstrap.sh). It installs mise and Chezmoi, then applies
   [`host/chezmoi`](host/chezmoi). The Chezmoi profile installs system packages, Docker Engine
   from the Docker apt repository, UFW, zram, Docker Compose, host CLI tools and Docker networks.

   ```bash
   /srv/infra-server/host/bootstrap.sh
   ```

3. Run [`host/verify.sh`](host/verify.sh) to check the host baseline without changing it.
4. Create `/srv/infra-server/.env` from [`.env.example`](.env.example).
5. Configure the read-only deploy key for this repository and run `platform/deploy/remote.sh` once.
6. The shell profile is installed by the host Chezmoi profile. See [Server shell](#server-shell).

The host baseline, shell files, monitoring and systemd units are kept in `host/chezmoi`.
Production routing, VPN runtime and deployment scripts are kept in `platform`.

## Server shell

The root shell profile is managed by [`host/chezmoi`](host/chezmoi). It installs fish, fzf,
zoxide, fd, bat and Oh My Posh through mise, then installs Ghostty terminfo. Bash remains the
login shell; interactive SSH switches to fish. Existing `.bashrc` content is preserved and the
first backup is kept in `/root/.local/state/infra-server/shell-backup`.

The bundled themes and plugins are reviewed with this repository.

Reconnect with `ssh projects` to check the prompt. Chezmoi can be applied again without a
production deploy.

## License

[MIT](LICENSE)

Production memory budgets are mandatory.

During deployment, platform/vpn/update.sh --allow-stale can reuse the existing config only after Xray validates it. The workflow warns about the failed refresh and continues. The daily timer stays strict. A missing or invalid cache blocks deployment.

Fresh configs are validated before atomic installation. A failed restart restores and restarts the previous config.
