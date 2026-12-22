<div align="center">

# workbuddy-free

**WorkBuddy / CodeBuddy account pool console · OpenAI-compatible gateway**

A self-hosted, all-in-one account pool manager and API gateway: QR onboarding, scheduled check-in and keep-alive, multi-key distribution, IP / model allowlists, usage statistics and request logs — with a built-in account-pool gateway and web console.

![Next.js](https://img.shields.io/badge/Next.js-15-000000?logo=nextdotjs&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-0.115+-009688?logo=fastapi&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.11+-3776AB?logo=python&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-22c55e)

**English** · [简体中文](README.md)

Repository: [github.com/Patrick-mufeng/workbuddy-free](https://github.com/Patrick-mufeng/workbuddy-free)

</div>

---

## What is this

`workbuddy-free` wraps a Tencent WorkBuddy / CodeBuddy account pool into a manageable, observable OpenAI-compatible gateway:

- **Console** (FastAPI + Next.js): accounts, task scheduling, key distribution, usage stats, logs and audit, system settings
- **Account-pool gateway** (Go): multi-account rotation, concurrency control, token refresh, rate limiting, circuit breaking and upstream protocol alignment
- **Public API**: `/v1` and `/v2` OpenAI-compatible endpoints plus Responses / Anthropic Messages compatibility layers

Default ports:

- Console and public gateway: `7864`
- Built-in upstream account-pool gateway: `7863` (localhost only)

Data is stored in the project directory by default:

- `data/manager.db` — users, keys, request logs, usage stats and settings
- `upstream/auths/` — account credential files
- `upstream/config.json` — upstream gateway config
- `.env` — console listen address, port, paths and runtime settings

## Highlights

### Account management

- **QR onboarding** — complete WeChat / QQ authorization in the browser; credentials are saved and hot-loaded into the pool
- **Expiry and credits** — token expiry, credit balance, expiring credits and per-package details
- **Account groups** — multiple account pools, each with its own list, tasks and keys
- **Automated tasks** — daily check-in, cat travel, activity report, token keep-alive, compensation and reward claims
- **Task history** — paginated check-in, travel, activity and keep-alive results per account

### Gateway (`/v1` and compatible APIs)

- **OpenAI compatible** — Chat Completions (streaming / non-streaming) and model listing
- **Multi-protocol** — Responses API and Anthropic Messages API (including `count_tokens`)
- **Multi-key distribution** — per-key version, expiry, quota, IP allowlist and model allowlist
- **Model mapping** — model alias mapping, upstream model catalog and capability display
- **Multiple upstreams** — configure several account-pool endpoints and route keys by group

### Observability and security

- **Request logs** — key, IP, model, status code, first-token latency, tokens and cost
- **Usage statistics** — aggregated by day / hour and by account / model / key
- **Request traces** — optional capture to replay call context and gateway rewrites (off by default)
- **Account protection** — protective pause on refresh 429, risk warnings, cooldowns and circuit breaker status
- **Security controls** — inbound IP allow / deny lists, separate console sessions and API tokens, audit logs

### Interface and experience

- **workbuddy-free design language** — gray canvas, white cards, deep teal accents, system fonts and desktop layout
- **Localization and themes** — Simplified Chinese / Traditional Chinese / English / Japanese / Korean; light / dark / system
- **Quick actions** — global command palette (`Ctrl/⌘ + K`), quick add account, responsive narrow-screen navigation

## Quick start

### No-install run (Windows native)

When the build artifacts are already present in the project directory (`upstream\wb2api.exe`, `web\out\`, `.runtime\python` or `.venv`), you can run it as a background service without installing:

```powershell
cd C:\path\to\workbuddy-free
powershell -ExecutionPolicy Bypass -File windows\prepare.ps1
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 start
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 status
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 stop
```

For foreground mode (stops when the window closes): run `windows\start.cmd`.

Then open `http://127.0.0.1:7864/` (or `http://<LAN IP>:7864/`). On first start an `admin` account and a random initial password are generated, saved to `data\initial-admin-password.txt` and printed once in the log.

### Windows installer

If build artifacts are not present yet, or you prefer a desktop launcher with a tray icon, build the single-file installer:

```powershell
powershell -ExecutionPolicy Bypass -File windows\launcher\build.ps1
```

The output is `windows\launcher\dist\WorkBuddyManagerSetup.exe` (with a `.sha256` file). The installer embeds the Python runtime, upstream gateway and frontend pages, so the target machine needs no extra dependencies; it supports GUI installation, auto-start (current-user startup entry) and uninstall. The installer is not Authenticode-signed, so Windows SmartScreen may ask for confirmation.

### Build from source

Requires Python 3.11+, Node.js 22+ and Go 1.26+. With the upstream source in `upstream/`, build the frontend and upstream gateway as follows:

```bash
python -m venv .venv
.venv/Scripts/python -m pip install -r server/requirements.txt
cd web && npm ci && npm run build:export && cd ..
cd upstream && go build -ldflags "-s -w" -trimpath -o wb2api.exe ./cmd/server && cd ..
powershell -ExecutionPolicy Bypass -File windows/prepare.ps1
```

Linux / Docker deployment, reverse proxy, HTTPS and local development details are in the [deployment guide](deploy/README.md) and [development notes](docs/development.md).

## API overview

| Method | Path | Auth | Description |
|---|---|---|---|
| `POST` | `/v1/chat/completions` | Gateway key | OpenAI-compatible chat (streaming / non-streaming) |
| `POST` | `/v2/chat/completions` | Gateway key | Same as above (v2 path) |
| `POST` | `/v1/responses` `/responses` | Gateway key | OpenAI Responses API compatible (streaming / non-streaming) |
| `POST` | `/v1/messages` | Gateway key | Anthropic Messages API compatible (Claude Code, etc.) |
| `POST` | `/v1/messages/count_tokens` | Gateway key | Rough input token estimate by characters |
| `GET` | `/v1/models` | Gateway key | Model list |
| `GET` | `/v1/usage` | Gateway key | Key self-check: used / remaining quota, expiry and models |
| `GET` | `/api/usage/token/` | Gateway key | Balance protocol: remaining quota for this key |
| `GET` | `/api/status` | None | Balance protocol public metadata (unit declaration) |
| `GET` | `/api/upstream/status` | Session | Upstream runtime status |
| `GET` | `/healthz` | None | Liveness probe (including upstream connectivity) |
| `GET` | `/api/me` | Session | Current user |
| `POST` | `/api/login` `/api/logout` | None | Login / logout |
| `GET` | `/api/accounts` | Session | Account list |
| `GET` | `/api/accounts/credits-snapshot` | Session / read-only token | Read-only snapshot of recorded credits |
| `POST` | `/api/auth/start` `/api/auth/poll` | Admin | QR authorization flow |
| `POST` | `/api/accounts/{file}/checkin` `/test` `/refresh` | Admin | Check-in / probe / refresh |
| `DELETE` | `/api/accounts/{file}` | Admin | Delete account |
| `GET/POST/PATCH/DELETE` | `/api/keys[/{id}]` | Session / admin | Key management (for downstream model calls) |
| `GET/POST/PATCH/DELETE` | `/api/upstreams[/{id}]` | Session (admin) | Multiple upstream endpoints (account pool groups) |
| `GET/POST/PATCH/DELETE` | `/api/tokens[/{id}]` | Session (admin) | Console API tokens |
| `GET` | `/api/logs` `/api/stats/*` | Session | Logs and usage |
| `GET/POST/DELETE` | `/api/security/*` | Session / admin | IP rules and audit |
| `GET/POST` | `/api/settings/*` | Session / admin | Upstream config and model mapping |
| `GET/POST` | `/api/settings/pg-sync*` | Session (admin) | PostgreSQL off-site backup |

Detailed console API documentation is available at `/docs` (Swagger UI) after the service starts.

## Account risk controls and protocol alignment

- **Per-account stable device headers** — `X-Machine-ID` / `X-Session-ID` derived deterministically per account across chat, billing and refresh paths
- **Client shape alignment** — consistent desktop User-Agent, language, identity headers and request header family to reduce multi-account correlation risk
- **Single-flight refresh** — concurrent refreshes for the same account are merged, avoiding refresh-token replay that revokes the whole session family
- **On-demand keep-alive** — refresh only near expiry or after a long rotation interval, reducing unnecessary rotations and 429s
- **429 protective pause** — pause the account on refresh rate limiting, skip tasks automatically, and escalate to manual review after repeated hits
- **Account pacing** — randomized task offsets and per-account gaps for check-in / travel / activity / keep-alive
- **Per-account egress routes** — bind an account to a proxy route (requires `proxies` in upstream config; see [account proxy routes](docs/account-proxy-routes.md))

## Security

- Keys are stored as hashes; plaintext is shown only at creation, and admin re-reveals are audited
- Login uses PBKDF2 verification and signed cookie sessions, with per-IP / per-username failure lockout
- Inbound IP allow / deny lists (CIDR) and per-key IP / model allowlists
- Destructive actions (delete account, clear logs, revoke sessions) require confirmation and are audited
- Request / response bodies are not stored by default; traces must be explicitly enabled and are pruned by retention policy

See [security notes](docs/security-notes.md) and the [security audit report](docs/SECURITY-AUDIT.md) for the threat model and hardening guidance.

## Project layout

- `server/` — FastAPI backend (accounts, keys, gateway proxy, logs, stats, settings, security)
- `web/` — Next.js 15 frontend source (static export goes to `web/out/`)
- `upstream/` — account-pool gateway source and native start/stop scripts (`wb2api.exe` is built by the build script or manually)
- `windows/` — Windows native launcher, service management and installer build scripts
- `deploy/` — systemd / Docker / Windows native deployment scripts and docs
- `docs/` — usage, features, architecture, security and other documentation
- `data/`, `upstream/auths/`, `upstream/config.json`, `.env` — runtime data and config (not tracked in git)

## Known limitations

- No image generation: only chat, Responses and Messages APIs are bridged; `/v1/images/generations` is not provided
- Request / response bodies are not stored by default; enable request traces manually when debugging
- In Windows native mode, the built-in "update upstream" action is unavailable; update the code and rebuild manually
- Per-account egress routes require `proxies` in `upstream/config.json` and a top-level `proxy` field in the account file
- The console requires Python 3.11+; the installer embeds a runtime, while no-install mode needs a local runtime or `.runtime/python`

## More documentation

- [Usage guide](docs/usage.md) — accounts, keys and downstream integration
- [Full feature list](docs/features.md) — details for every feature
- [Screenshot note](docs/screenshots.md) — screenshot assets status
- [Development & architecture](docs/development.md) — local development, architecture and layout
- [Security notes](docs/security-notes.md) — threat model and hardening
- [Security audit report](docs/SECURITY-AUDIT.md) — security audit record
- [Deployment guide](deploy/README.md) — reverse proxy, HTTPS, Windows native and updates
- [Release signing and verification](docs/release-signing.md) — release verification chain
- [Account proxy routes](docs/account-proxy-routes.md) — per-account egress proxies
- [API tokens](docs/api-tokens.md) — read-only tokens and scopes
- [Request traces](docs/api-traffic-tap.md) — replay the full context of every call
- [Web search passthrough](docs/web-search-passthrough.md) — usage of `/v1/tools/search`
- [Page watchdog](docs/watchdog.md) — upstream page change detection and alerts
- [QQ notifications](docs/qq-bot.md) — AstrBot integration and control boundaries

## Changelog and feedback

- Changelog: [CHANGELOG.md](CHANGELOG.md)
- Issues: [GitHub Issues](https://github.com/Patrick-mufeng/workbuddy-free/issues)
- Repository: [github.com/Patrick-mufeng/workbuddy-free](https://github.com/Patrick-mufeng/workbuddy-free)

> When reporting an issue, include the version and error logs, and remove any keys, tokens, account UIDs and other sensitive data first.

## Intended use and disclaimer

**This project is only for managing accounts that you or your family members have voluntarily authorized, and is not designed for bulk operation or commercial profit.**

Allowed uses:

- Manage WorkBuddy / CodeBuddy accounts that you or your family members have explicitly authorized;
- Study and personal use on your own devices or private network.

Prohibited uses:

- Bulk registration, registration-on-behalf, SMS-code farming, or buying, renting or trading accounts;
- Account theft, credential stuffing, bypassing real-name verification, risk controls, regional limits or other platform security mechanisms;
- Charging, resale, traffic funneling or any other for-profit use of this project or derivatives;
- Any use that violates Tencent's terms of service, local laws and regulations, or the rights of others.

Users are responsible for confirming that account authorization and usage are lawful. Any account ban, data loss, service interruption or legal liability caused by abuse, misuse or violation of the boundaries above is the user's own responsibility; the authors and contributors are not liable and provide no warranty.

This project is not affiliated with or endorsed by Tencent or CodeBuddy; related trademarks belong to their respective owners. Provided "as is" under the [MIT](LICENSE) license.

## License

[MIT](LICENSE)
