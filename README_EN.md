<div align="center">

<img src="web/public/logo.png" alt="AwakeningOfInsects Logo" width="220" />

# 惊蛰 · AwakeningOfInsects

![Go](https://img.shields.io/badge/Go-1.26.10-00ADD8?logo=go&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-16.2-000000?logo=nextdotjs&logoColor=white)
![React](https://img.shields.io/badge/React-19.2-61DAFB?logo=react&logoColor=black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![License](https://img.shields.io/badge/License-AGPL--3.0-blue)

**Silent as the Awakening of Insects — hear the thunder where all is still.**

**LLM multi-agent autonomous penetration testing system (Go monolithic backend + embedded Next.js frontend)**

[Quick Start](#-quick-start) • [Core Features](#-core-features) • [Architecture & Features](docs/架构与功能.md) • [Documentation](#-documentation) • [Security](#-security)

**简体中文** | [English](README_EN.md)

</div>

> **Derived-work notice**: This project is a secondary development based on [https://github.com/RuoJi6/ARTEX.git](https://github.com/RuoJi6/ARTEX.git). It is an independently maintained derivative work (the upstream Git history has been removed) and is not an official upstream release. Copyright in the original work remains with the original authors and upstream maintainers, and this project continues under AGPL-3.0. See [NOTICE.md](NOTICE.md) for full provenance and the statement of changes.

> **Documentation note**: Detailed documentation under [`docs/`](docs/) is currently written in Simplified Chinese.

---

## 📋 Overview

**惊蛰 (AwakeningOfInsects)** is an **LLM multi-agent autonomous penetration testing system**. The backend is a single Go service with an embedded statically exported Next.js frontend, backed by PostgreSQL. Agent capabilities are provided by the [`norma`](https://github.com/Autumn-27/norma) SDK (`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`). Its core is a **dual-graph architecture** — an exploration graph and an asset graph — surrounded by an **event-driven planner/worker loop**, **cross-worker trace-level information exchange**, and a **planner-owned todolist shared across turns**.

The system operates in a closed loop: goal → intent → tool execution → facts/assets/findings written back → reports and retests. It also ships engineering capabilities including traffic recording, approval gates, evidence chains, backup/restore, online self-update, an MCP server, notifications, and ScopeSentry asset sync.

### ✨ Core Features

- 🧠 **LLM multi-agent collaboration**: `goals` / `planner` / `worker` / `mainagent`; the planner is the sole intent producer, workers execute intents, and mainagent handles human-in-the-loop conversations
- 🗺️ **Dual-graph architecture**: a globally shared **asset graph** (domain / subdomain / IP / service / app / endpoint) and a per-task **exploration graph** (goal / intent / fact / finding / hint), linked by anchors to support asset test coverage and the coverage graph view
- 🔁 **Trace-level information exchange**: workers can keyword-search other work traces and read selected steps in full, allowing later workers to reuse observations made during earlier execution
- 📋 **Shared todolist for stable attack chains**: the planner keeps a cross-turn shared plan per task and dispatches intents by dependency, avoiding duplicated or out-of-order multi-step exploitation
- 🛡️ **Tool approval gate (guard / intercept)**: PreToolUse / PostToolUse hooks match prioritized `allow` / `deny` / `ask` rules; `ask` suspends execution for human approval, with an LLM judge fallback when no rule matches
- 🕸️ **Traffic recording and transparent gateway**: MITM recording proxy (`go-mitmproxy`) + SQLite FTS5 full-text index; `awakeningofinsects-gateway` takes over sandbox TCP/UDP/DNS traffic via TUN + gVisor netstack, with built-in SSRF guard and traffic attribution
- 📦 **Docker sandbox isolation**: non-root sandbox containers, `docker-socket-proxy` filtering of dangerous Docker APIs, cgroup v2 / process-tree resource guards, and cross-platform implementations for Linux / macOS / Windows
- 🧾 **Finding merge, reports, and retesting**: Reporter automatically merges findings that share the same root cause, generates unified reports, supports historical re-organization, manual retests, status write-back, evidence, and archive packages
- 🔐 **Security and access control**: JWT login with bcrypt passwords, **TOTP two-factor authentication (with one-time recovery codes)**, login rate limiting/lockout and sign-in audit, optional standalone HTTP Basic Auth, MCP server tokens / source allowlist / call audit, SSRF protections, and HTTP User-Agent randomization
- 🔄 **Online self-update and rollback**: downloads GitHub Releases, verifies `SHA256SUMS`, smoke-tests, stages and swaps binaries; automatic rollback on failed startup; `update.sh` provides image-level snapshots and rollback
- 💾 **One-click backup and migration**: packages database + data directory + skills into `.tar.zst`; restore runs a transactional replacement with forward-compatible version checks
- 🔌 **Open integrations**: exposes `/mcp` as an MCP server, includes an MCP client and built-in skills (`api-recon` / `playwright-cli` / `scopesentry`), supports DingTalk / Feishu / WeCom / Telegram / Email / Webhook notifications, and syncs assets from ScopeSentry
- 🐳 **Multiple deployment options**: `install.sh`, Docker Compose, prebuilt binaries, single embedded binary from source, and cross-platform release archives
- 🧪 **Comprehensive engineering tests**: 278 Go test files + 17 frontend test files + deployment script tests (see [Development & Testing](docs/开发与测试.md))

### 🛠️ Tech Stack

| Category | Technology |
| --- | --- |
| **Backend** | Go 1.26.10, `net/http`, `pgx/v5`, PostgreSQL 16, JWT, bcrypt, `norma` SDK, `go-mitmproxy`, SQLite FTS5, gVisor netstack |
| **Frontend** | Next.js 16.2 (static export), React 19.2, TypeScript 5.9, Tailwind CSS 4, Radix / shadcn, AntV G6 / Graphin, XYFlow, Zustand, i18next, Recharts |
| **Data** | PostgreSQL (`db/schema.sql`, idempotent startup migration), SQLite traffic index, local `./data` directory |
| **Testing** | Go `testing` (278 `*_test.go`), Node `--test` (17 frontend test files), Bash deployment tests |
| **Deployment** | Docker / Docker Compose, Nginx reverse proxy, GitHub Actions (multi-platform releases + multi-arch images + demo deployment) |
| **Tooling** | Go Modules, npm / Next.js CLI, Biome, `start.sh` / `start.bat` supervisor, `update.sh` upgrade & rollback |

---

## 🚀 Quick Start

> Requires **PostgreSQL**. Exploration needs an **LLM** (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, or configure it in the UI).

### ⚡ Option 1: One-click installer (recommended)

```bash
git clone https://github.com/ZapcoMan/AwakeningOfInsects.git
cd AwakeningOfInsects
./install.sh
```

- **① Docker deployment (recommended)**: uses `docker-compose.yml` with `postgres` + `docker-socket-proxy` + `awakeningofinsects` + `awakeningofinsects-gateway` (TUN/netstack transparent gateway) + dynamically launched `awakeningofinsects-sandbox` non-root sandbox containers. The script fills the data directory, gateway token, and a random database password automatically.
- **② Local run**: pick a database (existing or Docker) → generate `config.json` → build a single binary with embedded frontend → start.

Non-interactive install:

```bash
./install.sh --docker --yes
```

Open **http://localhost:8787** (first visit redirects to `/setup` to set the admin password).

### 🐳 Option 2: Docker Compose (manual)

```bash
cp .env.example .env          # set POSTGRES_PASSWORD, AWAKENINGOFINSECTS_HOST_DATA_DIR, AWAKENINGOFINSECTS_GATEWAY_TOKEN
docker compose up -d          # starts postgres + docker-socket-proxy + awakeningofinsects + awakeningofinsects-gateway
# → http://localhost:8787
```

All images support `linux/amd64` and `linux/arm64`: `zapcoman/awakeningofinsects:<tag>`, `zapcoman/awakeningofinsects-gateway:<tag>`, `zapcoman/awakeningofinsects-sandbox:<tag>` (default `latest`).

### 📦 Option 3: Prebuilt binary / build from source

```bash
# Download the archive from Releases, extract to get awakeningofinsects + start.sh + skills/ + config.example.json
cp config.example.json config.json   # fill in database connection
./start.sh                           # → http://localhost:8787
```

> Start with `start.sh` / `start.bat`, not `./awakeningofinsects` directly. The script supervises the process, relaunches it on exit, and is required for in-page one-click updates.

Build a single binary with the embedded frontend from source:

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist && cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o awakeningofinsects ./cmd/awakeningofinsects
./start.sh
```

More installation options (cross-platform release archives, memory/PID limits, reverse proxy deployment) are in **[部署与配置](docs/部署与配置.md)** (Chinese).

---

## 📁 Project Structure

```text
AwakeningOfInsects/
├── 📄 README.md / README_EN.md        # Documentation
├── 📄 NOTICE.md / LICENSE            # Upstream attribution / AGPL-3.0
├── 📄 agent.md                       # Project handover and change log
├── 📂 docs/                          # Detailed docs (deployment, features, architecture, testing, license)
├── 📂 cmd/
│   ├── awakeningofinsects/           # Control-plane entry (logging, self-update, backup restore, Manager/Server)
│   └── awakeningofinsects-gateway/   # Standalone transparent gateway (TUN + gVisor netstack)
├── 📂 agent/                         # goals / planner / worker / mainagent, toolset, compaction, finding write-back
├── 📂 server/                        # REST API, JWT / Basic Auth, SSE, task & engine management, MCP server
├── 📂 db/                            # PostgreSQL schema (go:embed idempotent migration) and data access
├── 📂 traffic/                       # MITM recording proxy, SQLite FTS5 index, transparent gateway, SSRF guard
├── 📂 guard/ · intercept/            # Tool approval hooks, rule matching, LLM judge
├── 📂 internal/
│   ├── sandbox/                      # Docker sandbox lifecycle management
│   ├── dockerproxy/                  # docker-socket-proxy and container spec validation
│   ├── toolguard/                    # Per-command cgroup / process-tree memory and timeout guard
│   ├── netguard/ · httpidentity/ · webfetch/  # Network guard, egress identity, WebFetch adapter
├── 📂 llmpool/ · llmrec/ · llmhttp/  # LLM circuit-breaker pool, request recording & usage stats, HTTP client
├── 📂 enrich/ · evidence/ · report/  # Async asset enrichment, evidence store, report generation
├── 📂 notify/ · sidequestion/ · selfupdate/ · mcphttp/  # Notification channels, side questions, self-update, MCP client
├── 📂 skills/                        # Built-in skills (api-recon / playwright-cli / scopesentry)
├── 📂 scripts/                       # deploy-lib.sh, deploy_test.sh, sandbox firewall script
├── 📂 web/                           # Next.js 16 frontend (src/app, 32 pages; components; lib)
├── 📂 screenshots/                   # UI screenshots
├── 🐳 Dockerfile · Dockerfile.gateway · Dockerfile.sandbox · docker-compose.yml
├── ⚙️ install.sh · update.sh · reset-password.sh · start.sh · start.bat · build.sh · dev.sh
├── 📄 config.example.json · .env.example
└── 📂 .github/workflows/             # release.yml (releases/images), demo.yml (online demo)
```

---

## 🧪 Testing

The repository includes Go backend, frontend Node, and deployment script tests:

| Layer | Scale | How to run |
| --- | --- | --- |
| Go backend | 278 `*_test.go` covering `server` / `agent` / `db` / `traffic` / `guard` / `intercept` / `internal` / `selfupdate` etc. | `go test ./...` |
| Frontend | 17 `.test.*` / `.spec.*` files (i18n, API wrappers, routing and utilities) | `cd web && npm run test:i18n` |
| Deployment scripts | `scripts/deploy_test.sh` (Bash + Docker command stubs) | `bash scripts/deploy_test.sh` |

**Quick run:**

```bash
go build ./...                        # backend compile check
go test ./...                         # full Go test suite
go test ./selfupdate -count=1         # single package
cd web && npm ci && npm run check     # frontend checks
cd web && npm run test:i18n           # frontend Node tests
```

> Some Go tests depend on Unix semantics (`syscall.Kill`, executing `.sh` scripts, `/` path assertions); on native Windows use WSL or run them on Linux / macOS. Sandbox-related tests require a working Docker environment. See [开发与测试](docs/开发与测试.md) (Chinese) for details.

---

## 📖 Documentation

| Document | Contents |
| --- | --- |
| [部署与配置](docs/部署与配置.md) | Installation, Compose topology, memory/PID limits, reverse proxy, DB/LLM/User-Agent configuration, HTTP Basic Auth, MCP server, backup & migration, one-click updates and `update.sh` rollback, online demo deployment |
| [架构与功能](docs/架构与功能.md) | Overall layers, dual-graph architecture, engine & intent lifecycle, cross-worker exchange, planner shared todolist, approval record details, ScopeSentry asset sync, finding merge & unified reports, manual retest, custom IP probe, task intelligence, UI screenshots |
| [开发与测试](docs/开发与测试.md) | Local dev `./dev.sh`, mock mode, Go / frontend / deployment test commands and platform caveats |
| [声明与参考](docs/声明与参考.md) | AGPL-3.0 and disclaimer, community group, references, ChainReactors Open Source Guardian Program |
| [HTTP 请求标识排查](HTTP_USER_AGENT.md) | User-Agent strategy and coverage per component |

### 🧩 Feature Modules

| Module | Code location | Description |
| --- | --- | --- |
| 🎯 Tasks & engine | `server/`, `agent/` | Task creation, engine scheduling, goals/planner/worker loop, human-in-the-loop chat |
| 🗺️ Exploration / asset graphs | `db/`, `agent/` | Dual-graph models, anchor links, asset coverage and coverage graph |
| 🛡️ Approval gate | `guard/`, `intercept/`, `server/intercept.go` | Tool-call rule matching, suspended approvals, LLM judge and approval records |
| 🕸️ Traffic & gateway | `traffic/`, `cmd/awakeningofinsects-gateway/` | MITM recording, SQLite full-text search, transparent gateway, SSRF guard |
| 🧪 Sandbox execution | `internal/sandbox/`, `internal/dockerproxy/`, `internal/toolguard/` | Container isolation, Docker API filtering, resource limits and timeouts |
| 🧾 Findings & reports | `report/`, `evidence/`, `server/finding_*.go` | Finding merge, unified reports, evidence, retests, exports |
| 🤖 Model integration | `llmpool/`, `llmrec/`, `llmhttp/`, `mcphttp/` | Multi-profile circuit-breaker pool, request recording, MCP client |
| 🔔 Notifications & integrations | `notify/`, `server/notify*.go`, `skills/` | Multi-channel notifications with SSRF connection filtering, skills, ScopeSentry sync |
| 🔄 Self-update & backup | `selfupdate/`, `server/system_backup.go`, `update.sh` | Release verification and update, failure rollback, `.tar.zst` backup/restore |
| 🔐 Auth & access control | `server/auth.go`, `server/auth_2fa.go`, `server/basic_auth.go`, `server/mcp_server*.go` | JWT + bcrypt, TOTP 2FA & recovery codes, login rate limiting/lockout, sign-in audit, HTTP Basic Auth, MCP tokens / allowlist / audit |
| 🖥️ Web console | `web/src/app/`, `web/src/components/`, `web/src/lib/` | 32 pages: dashboard, tasks, assets, findings, traffic, repeater, schedules, chat, system settings, etc. |

---

## ⚙️ Configuration

**Database** (`config.json`, or override with `AWAKENINGOFINSECTS_PG_DSN`):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "awakeningofinsects", "password": "yourpass",
    "dbname": "awakeningofinsects", "sslmode": "disable"
  }
}
```

**LLM**: `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), or configure it on the **LLM Configuration** page. Optional: `AWAKENINGOFINSECTS_LLM_PROVIDER` / `AWAKENINGOFINSECTS_LLM_MODEL` / `AWAKENINGOFINSECTS_LLM_BASE_URL` / `AWAKENINGOFINSECTS_LLM_PROXY`.

**HTTP User-Agent**: built-in WebFetch, asset auto-enrichment, egress probes, custom tools, the repeater, self-update, and collection scripts pick randomly from 20 browser UA samples; set `AWAKENINGOFINSECTS_HTTP_USER_AGENT` to pin a fixed value.

**Concurrency & startup flags**: the number of work agents per task is configured in **System Settings** (default 3); `./start.sh -addr :8787 -proxy :8788` changes the frontend/API and traffic proxy ports.

**Deployment env vars**: `docker-compose.yml` / `.env` support image, tag, `AWAKENINGOFINSECTS_MEMORY_LIMIT`, `AWAKENINGOFINSECTS_PIDS_LIMIT`, per-command `AWAKENINGOFINSECTS_TOOL_MEMORY_LIMIT_MB`, `AWAKENINGOFINSECTS_TOOL_TIMEOUT_S`, host data directory, gateway token, etc.

Full details: [部署与配置](docs/部署与配置.md) (Chinese).

---

## 🔐 Security

- **JWT authentication**: login issues a JWT; the key file lives outside the workspace with restricted permissions. Passwords use **bcrypt** (8–72 bytes).
- **Two-factor authentication (TOTP)**: bind an authenticator app (QR code or manual secret) under System Settings → Security; once enabled, sign-in requires the password plus a 6-digit code. Ships 10 one-time recovery codes (shown once, stored only as SHA-256 hashes) that can be regenerated; disabling requires the password plus a code.
- **Login lockout & audit log**: 5 consecutive failures from one source within 15 minutes lock it out for 15 minutes (HTTP 429 with retry time), reset on success; sign-ins, 2FA actions and password changes are written to `auth_audit_log` (newest 5,000 kept) and shown under System Settings → Security → Sign-in audit.
- **Optional HTTP Basic Auth**: adds an independent credential layer in front of the app; passwords stored as bcrypt hashes, HttpOnly verification cookie valid for 12 hours.
- **MCP server security**: `/mcp` only accepts access tokens (not Basic Auth); supports source allowlist and trusted proxies, scopes, per-token company/task limits, hourly quotas, revocation, and call auditing.
- **SSRF protection**: blocks loopback, cloud metadata, link-local addresses by default; notification delivery checks at connection time; WebFetch/proxy egress uses unified validation.
- **Sandbox & resource isolation**: non-root sandbox containers, docker-socket-proxy allowlist, per-command memory/PID/timeout guards, Compose container memory and PID limits.
- **Update & backup safety**: self-update enforces `SHA256SUMS` and smoke tests with automatic rollback after repeated startup failures; backups are exported within a single transactional snapshot and fully validated before restore.
- **Other**: CORS allows credentials only for localhost; notification/log output is redacted; `reset-password.sh` resets the admin password; upstream attribution and change records live in `NOTICE.md`.

---

## ❓ FAQ

### 1. In-page one-click update is unavailable?

It relies on the `start.sh` / `start.bat` supervisor and is disabled for development builds (`dev` or `git describe` suffix versions). Under Docker, in-page update only replaces the main binary; use `./update.sh` for full upgrades and rollbacks. See [部署与配置](docs/部署与配置.md).

### 2. Forgot the HTTP Basic Auth password?

You can disable the access check with an `UPDATE settings` statement against the app database and restart (SQL in [部署与配置](docs/部署与配置.md)), then log in with the 惊蛰 admin account and reconfigure. The admin login password can be reset with `./reset-password.sh`.

### 3. Why are tasks paused after restoring a backup?

To prevent an automatic resume of outbound testing toward targets on a new machine, unfinished tasks stay paused after restore and must be resumed manually. Restored data and configuration travel with the database. See [部署与配置](docs/部署与配置.md).

### 4. Activity stream spins forever / backup upload fails behind a reverse proxy?

SSE is a long-lived connection—disable proxy buffering (`proxy_buffering off`, longer `proxy_read_timeout`). Backup/restore needs a larger `client_max_body_size` and `proxy_request_buffering off`. Examples are in [部署与配置](docs/部署与配置.md).

### 5. `go test` fails to compile or run on Windows?

Some tests depend on Unix semantics (`syscall.Kill`, `.sh` execution, `/` path assertions). Run backend tests in WSL, Linux, or macOS; `go build ./...` is unaffected. See [开发与测试](docs/开发与测试.md).

### 6. How do I switch to images and online updates built from this repository?

Images and release source are already aligned to `zapcoman/awakeningofinsects*` and `ZapcoMan/AwakeningOfInsects`; migration steps for existing Docker deployments, Compose override examples, and `update.sh` usage are in [部署与配置](docs/部署与配置.md).

---

## 🤝 Contributing

1. Fork this repository
2. Create a feature branch: `git checkout -b feature/AmazingFeature`
3. Commit your changes: `git commit -m 'feat: add some feature'`
4. Push the branch: `git push origin feature/AmazingFeature`
5. Open a Pull Request

Before submitting, make sure `go build ./...` and the relevant tests pass; if you change docs, install scripts, or UI flows, update the corresponding files under `docs/`.

---

## 📄 License & Usage Notice

This project is a secondary development based on [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX.git); the upstream `RuoJi6/ARTEX` was forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), originally maintained by [ChainReactors](https://www.chainreactors.ai). This repository has removed the upstream Git history and is maintained independently, while fully retaining upstream copyright attribution, [LICENSE](LICENSE), and the notice in [NOTICE.md](NOTICE.md).

- **License**: **GNU Affero General Public License v3.0 (AGPL-3.0)**—see [LICENSE](LICENSE) for full terms.
- **Usage restrictions**: this project is for personal learning, code research, and technical verification in **isolated local environments** only; **strictly prohibited** from any actual testing or offensive action against live systems or unauthorized targets. Users must comply with applicable laws and bear full responsibility. Full terms are in [声明与参考](docs/声明与参考.md) (Chinese).
- **Commercial licensing**: this secondary-development repository is offered solely under AGPL-3.0, grants no closed-source commercial license, and does not imply endorsement or approval by upstream.

---

## 📞 Community & Contact

- Detailed documentation: [`docs/`](docs/) (Simplified Chinese)
- Issues and suggestions: open an Issue or Pull Request
- Community: follow the **SecSentry** WeChat Official Account and message it to join the group; references and the Open Source Guardian Program are in [声明与参考](docs/声明与参考.md) (Chinese)

*Last updated: 2026-12-21*
