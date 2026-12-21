<div align="center">

<img src="web/public/logo.png" alt="惊蛰 Logo" width="180" />

# 惊蛰

![Go](https://img.shields.io/badge/Go-1.26.10-00ADD8?logo=go&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-16.2-000000?logo=nextdotjs&logoColor=white)
![React](https://img.shields.io/badge/React-19.2-61DAFB?logo=react&logoColor=black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![License](https://img.shields.io/badge/License-AGPL--3.0-blue)

**惊蛰无声，于无声处听惊雷。**

**LLM 多 Agent 驱动的自主渗透测试系统（Go 单体后端 + Next.js 内嵌前端）**

[快速开始](#-快速开始) • [核心功能](#-核心功能) • [架构与功能](docs/架构与功能.md) • [文档导航](#-文档导航) • [安全机制](#-安全机制)

**简体中文** | [English](README_EN.md)

</div>

> **二次开发声明**：本项目是基于 [https://github.com/RuoJi6/ARTEX.git](https://github.com/RuoJi6/ARTEX.git) 进行的二次开发（独立维护的衍生作品，已移除上游 Git 提交历史，非上游官方版本）。原项目版权归原作者及上游维护者所有，本项目继续遵循 AGPL-3.0 协议；完整的上游来源与修改说明见 [NOTICE.md](NOTICE.md)。

---

## 📋 项目简介

**惊蛰（AwakeningOfInsects）** 是一套 **LLM 多 Agent 驱动的自主渗透测试系统**：后端为 Go 单体服务，内嵌 Next.js 静态前端，数据落 PostgreSQL，Agent 能力由 [`norma`](https://github.com/Autumn-27/norma) SDK 提供（`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`）。核心是 **探索图 + 资产图** 的双图架构，并围绕它设计了 **事件驱动的 planner/worker 闭环**、**worker 间过程级信息交换** 与 **planner 跨轮次共享 todolist**。

系统围绕「目标 → 意图 → 工具执行 → 事实/资产/漏洞写回 → 报告与复测」的完整闭环工作，同时提供流量录制、审批门、证据链、备份迁移、在线更新、MCP 服务端、通知与 ScopeSentry 资产同步等工程能力。

### ✨ 核心特性

- 🧠 **LLM 多 Agent 协作**：`goals` / `planner` / `worker` / `mainagent` 四种角色，planner 唯一生成意图，worker 领意图执行，mainagent 负责人在环路对话
- 🗺️ **双图架构**：全局共享的**资产图**（域名 / 子域 / IP / 服务 / 应用 / 端点）与每任务独立的**探索图**（目标 / 意图 / 事实 / 漏洞 / 提示），通过锚点关联，支撑资产测试覆盖度与覆盖图可视化
- 🔁 **过程级信息交换**：worker 可在其他 work 的执行过程中按关键字检索、按步骤读取完整内容，让后续 worker 复用前序过程中的观察
- 📋 **共享 todolist 稳定推进攻击链**：planner 按任务保留跨唤醒共享的规划待办，按依赖逐轮派发意图，避免多步利用链重复或错序
- 🛡️ **工具审批门（guard / intercept）**：PreToolUse / PostToolUse hook，按优先级匹配 `allow` / `deny` / `ask` 规则；`ask` 挂起等待人工审批，无规则命中时由 LLM judge 兜底
- 🕸️ **流量录制与透明网关**：MITM 记录代理（`go-mitmproxy`）+ SQLite FTS5 全文索引，`awakeningofinsects-gateway` 通过 TUN + gVisor netstack 接管沙箱 TCP/UDP/DNS 流量，内置 SSRF guard 与流量归因
- 📦 **Docker 沙箱隔离**：非 root 沙箱容器、`docker-socket-proxy` 过滤危险 Docker API、cgroup v2 / 进程树资源保护，支持 Linux / macOS / Windows 多平台实现
- 🧾 **漏洞归并、报告与复测**：Reporter 依据根因与证据自动归并同一漏洞并生成统一报告，支持历史整理、手动复测、复测结论回写状态、证据与归档包
- 🔐 **安全与访问控制**：JWT 登录与 bcrypt 密码、**TOTP 两步验证（含一次性恢复码）**、登录失败限速锁定与登录审计、独立 HTTP Basic Auth 访问验证、MCP 服务端令牌 / 来源白名单 / 调用审计、SSRF 防护、HTTP User-Agent 随机化
- 🔄 **在线更新与回滚**：从 GitHub Release 校验 `SHA256SUMS`、冒烟测试后暂存换装；启动失败自动回滚；`update.sh` 提供镜像级快照与回滚
- 💾 **一键备份与迁移**：数据库 + 数据目录 + skills 打包为 `.tar.zst`，恢复时事务替换并校验版本向前兼容
- 🔌 **开放集成**：对外提供 `/mcp` MCP 服务端，内置 MCP 客户端、skills（`api-recon` / `playwright-cli` / `scopesentry`），支持钉钉 / 飞书 / 企微 / Telegram / 邮件 / Webhook 通知，支持 ScopeSentry 资产同步
- 🐳 **多种部署方式**：`install.sh` 一键安装、Docker Compose、预编译二进制、源码内嵌单二进制、跨平台 Release 构建
- 🧪 **完整工程化测试**：278 个 Go 测试文件 + 17 个前端测试文件 + 部署脚本测试（详见 [开发与测试](docs/开发与测试.md)）

### 🛠️ 技术栈

| 分类 | 技术 |
| --- | --- |
| **后端** | Go 1.26.10、`net/http`、`pgx/v5`、PostgreSQL 16、JWT、bcrypt、`norma` SDK、`go-mitmproxy`、SQLite FTS5、gVisor netstack |
| **前端** | Next.js 16.2（静态导出）、React 19.2、TypeScript 5.9、Tailwind CSS 4、Radix / shadcn、AntV G6 / Graphin、XYFlow、Zustand、i18next、Recharts |
| **数据** | PostgreSQL（`db/schema.sql` 启动幂等迁移）、SQLite 流量索引、本地 `./data` 数据目录 |
| **测试** | Go `testing`（278 个 `*_test.go`）、Node `--test`（17 个前端测试文件）、Bash 部署脚本测试 |
| **部署** | Docker / Docker Compose、Nginx 反向代理、GitHub Actions（多平台 Release + 多架构镜像 + Demo 部署） |
| **工具链** | Go Modules、npm / Next.js CLI、Biome、`start.sh` / `start.bat` 守护进程、`update.sh` 升级回滚 |

---

## 🚀 快速开始

> 依赖 **PostgreSQL**；探索需配置 **LLM**（`ANTHROPIC_API_KEY` 或 `OPENAI_API_KEY`，也可在 UI 的「LLM 配置」页填写）。

### ⚡ 方式一：一键安装脚本（推荐）

```bash
git clone https://github.com/ZapcoMan/AwakeningOfInsects.git
cd AwakeningOfInsects
./install.sh
```

- **① Docker 部署（推荐）**：对应 `docker-compose.yml`，包含 `postgres` + `docker-socket-proxy` + `awakeningofinsects` + `awakeningofinsects-gateway`（TUN/netstack 透明网关）+ 动态拉起的 `awakeningofinsects-sandbox` 非 root 沙箱容器。脚本自动填写数据目录、网关 Token 与随机数据库密码。
- **② 本地运行**：选择数据库（连接已有或 Docker 启动）→ 生成 `config.json` → 编译内嵌前端单二进制 → 启动。

非交互安装：

```bash
./install.sh --docker --yes
```

装好后打开 **http://localhost:8787**（首次进入 `/setup` 设置管理员密码）。

### 🐳 方式二：Docker Compose（手动）

```bash
cp .env.example .env          # 填 POSTGRES_PASSWORD、AWAKENINGOFINSECTS_HOST_DATA_DIR、AWAKENINGOFINSECTS_GATEWAY_TOKEN
docker compose up -d          # 启动 postgres + docker-socket-proxy + awakeningofinsects + awakeningofinsects-gateway
# → http://localhost:8787
```

镜像均支持 `linux/amd64` 与 `linux/arm64`：`zapcoman/awakeningofinsects:<tag>`、`zapcoman/awakeningofinsects-gateway:<tag>`、`zapcoman/awakeningofinsects-sandbox:<tag>`（默认 `latest`）。

### 📦 方式三：预编译二进制 / 源码编译

```bash
# 下载 Releases 压缩包，解压后得到 awakeningofinsects + start.sh + skills/ + config.example.json
cp config.example.json config.json   # 填好 database 连接
./start.sh                           # → http://localhost:8787
```

> 请用 `start.sh` / `start.bat` 启动（守护进程，负责退出重拉与页面一键更新换装），不要直接运行 `./awakeningofinsects`。

从源码构建内嵌前端的单二进制：

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist && cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o awakeningofinsects ./cmd/awakeningofinsects
./start.sh
```

更多安装方式（跨平台 Release 压缩包、内存与进程保护、反代部署）见 **[部署与配置](docs/部署与配置.md)**。

---

## 📁 项目结构

```text
AwakeningOfInsects/
├── 📄 README.md / README_EN.md        # 说明文档
├── 📄 NOTICE.md / LICENSE            # 上游归属声明 / AGPL-3.0 协议
├── 📄 agent.md                       # 项目交接与变更记录
├── 📂 docs/                          # 详细文档（安装、配置、功能、架构、测试、许可等）
├── 📂 cmd/
│   ├── awakeningofinsects/           # 控制面主入口（日志、自更新、备份恢复、Manager/Server）
│   └── awakeningofinsects-gateway/   # 独立透明网关（TUN + gVisor netstack）
├── 📂 agent/                         # goals / planner / worker / mainagent、工具集、上下文压缩、发现写回
├── 📂 server/                        # REST API、JWT / Basic Auth、SSE、任务与引擎管理、MCP 服务端
├── 📂 db/                            # PostgreSQL schema（go:embed 幂等迁移）与数据访问层
├── 📂 traffic/                       # MITM 记录代理、SQLite FTS5 索引、透明网关、SSRF guard
├── 📂 guard/ · intercept/            # 工具审批 hook、规则匹配、LLM judge
├── 📂 internal/
│   ├── sandbox/                      # Docker 沙箱生命周期管理
│   ├── dockerproxy/                  # docker-socket-proxy 与容器规格校验
│   ├── toolguard/                    # 单命令 cgroup / 进程树内存与超时保护
│   ├── netguard/ · httpidentity/ · webfetch/  # 网络防护、出口身份、WebFetch 适配
├── 📂 llmpool/ · llmrec/ · llmhttp/  # LLM 熔断轮询、请求录制与用量统计、HTTP 客户端
├── 📂 enrich/ · evidence/ · report/  # 异步资产补全、证据存储、报告生成
├── 📂 notify/ · sidequestion/ · selfupdate/ · mcphttp/  # 通知渠道、侧问、自更新、MCP 客户端
├── 📂 skills/                        # 内置技能（api-recon / playwright-cli / scopesentry）
├── 📂 scripts/                       # deploy-lib.sh、deploy_test.sh、沙箱防火墙脚本
├── 📂 web/                           # Next.js 16 前端（src/app 32 个页面、components、lib）
├── 📂 screenshots/                   # 界面截图
├── 🐳 Dockerfile · Dockerfile.gateway · Dockerfile.sandbox · docker-compose.yml
├── ⚙️ install.sh · update.sh · reset-password.sh · start.sh · start.bat · build.sh · dev.sh
├── 📄 config.example.json · .env.example
└── 📂 .github/workflows/             # release.yml（Release/镜像）、demo.yml（在线 Demo）
```

---

## 🧪 测试说明

仓库包含 Go 后端、前端 Node 与部署脚本三层测试：

| 层级 | 规模 | 运行方式 |
| --- | --- | --- |
| Go 后端 | 278 个 `*_test.go`，覆盖 `server` / `agent` / `db` / `traffic` / `guard` / `intercept` / `internal` / `selfupdate` 等 | `go test ./...` |
| 前端 | 17 个 `.test.*` / `.spec.*` 文件（i18n、API 封装、路由与工具函数等） | `cd web && npm run test:i18n` |
| 部署脚本 | `scripts/deploy_test.sh`（依赖 Bash 与 Docker 命令桩） | `bash scripts/deploy_test.sh` |

**快速运行：**

```bash
go build ./...                        # 后端编译检查
go test ./...                         # Go 全量测试
go test ./selfupdate -count=1         # 指定包测试
cd web && npm ci && npm run check     # 前端检查
cd web && npm run test:i18n           # 前端 Node 测试
```

> 部分 Go 用例依赖 Unix 环境（如 `syscall.Kill`、执行 `.sh`、`/` 路径断言），Windows 原生环境建议使用 WSL 或在 Linux / macOS 运行；沙箱相关测试需要可用的 Docker。详见 **[开发与测试](docs/开发与测试.md)**。

---

## 📖 文档导航

| 文档 | 内容 |
| --- | --- |
| [部署与配置](docs/部署与配置.md) | 安装方式、Compose 拓扑、内存与进程保护、反向代理、数据库 / LLM / User-Agent 配置、HTTP Basic Auth、MCP 服务端、备份迁移、页面一键更新与 `update.sh` 升级回滚、在线 Demo 部署 |
| [架构与功能](docs/架构与功能.md) | 总体分层、双图架构、引擎与意图生命周期、worker 过程级交换、planner 共享 todolist、审批记录详情、ScopeSentry 资产同步、漏洞归并与统一报告、手动漏洞复测、自定义 IP 探测、任务情报、界面截图 |
| [开发与测试](docs/开发与测试.md) | 本地开发 `./dev.sh`、Mock 模式、Go / 前端 / 部署脚本测试命令与平台注意事项 |
| [声明与参考](docs/声明与参考.md) | AGPL-3.0 说明、使用限制、合规责任与免责声明、交流群、参考资料、链式反应「开源守护计划」 |
| [HTTP 请求标识排查](HTTP_USER_AGENT.md) | 各组件 User-Agent 策略与覆盖范围 |

### 🧩 功能模块

| 模块 | 代码位置 | 说明 |
| --- | --- | --- |
| 🎯 任务与引擎 | `server/`、`agent/` | 任务创建、引擎调度、goals/planner/worker 闭环、人在环路对话 |
| 🗺️ 探索图 / 资产图 | `db/`、`agent/` | 双图数据模型、锚点关联、资产覆盖度与覆盖图 |
| 🛡️ 审批门 | `guard/`、`intercept/`、`server/intercept.go` | 工具调用规则匹配、挂起审批、LLM judge 与审批记录 |
| 🕸️ 流量与网关 | `traffic/`、`cmd/awakeningofinsects-gateway/` | MITM 录制、SQLite 全文检索、透明网关、SSRF 防护 |
| 🧪 沙箱执行 | `internal/sandbox/`、`internal/dockerproxy/`、`internal/toolguard/` | 容器隔离、Docker API 过滤、资源限制与超时保护 |
| 🧾 漏洞与报告 | `report/`、`evidence/`、`server/finding_*.go` | 漏洞归并、统一报告、证据管理、复测与导出 |
| 🤖 模型接入 | `llmpool/`、`llmrec/`、`llmhttp/`、`mcphttp/` | 多 LLM profile 熔断轮询、请求录制、MCP 客户端 |
| 🔔 通知与集成 | `notify/`、`server/notify*.go`、`skills/` | 多渠道通知、SSRF 连接层拦截、技能脚本、ScopeSentry 同步 |
| 🔄 自更新与备份 | `selfupdate/`、`server/system_backup.go`、`update.sh` | Release 校验更新、失败回滚、`.tar.zst` 备份与恢复 |
| 🔐 认证与访问控制 | `server/auth.go`、`server/auth_2fa.go`、`server/basic_auth.go`、`server/mcp_server*.go` | JWT + bcrypt、TOTP 两步验证与恢复码、登录失败限速锁定、登录审计、HTTP Basic Auth、MCP 令牌 / 白名单 / 审计 |
| 🖥️ 前端控制台 | `web/src/app/`、`web/src/components/`、`web/src/lib/` | 32 个页面：仪表盘、任务、资产、发现、流量、重放器、日程、对话、系统配置等 |

---

## ⚙️ 配置说明

**数据库**（`config.json`，或环境变量 `AWAKENINGOFINSECTS_PG_DSN` 覆盖）：

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "awakeningofinsects", "password": "yourpass",
    "dbname": "awakeningofinsects", "sslmode": "disable"
  }
}
```

**LLM**：`export ANTHROPIC_API_KEY=sk-...`（或 `OPENAI_API_KEY`），也可在 UI 的「LLM 配置」页填写；可选 `AWAKENINGOFINSECTS_LLM_PROVIDER` / `AWAKENINGOFINSECTS_LLM_MODEL` / `AWAKENINGOFINSECTS_LLM_BASE_URL` / `AWAKENINGOFINSECTS_LLM_PROXY`。

**HTTP User-Agent**：内置 WebFetch、资产自动补全、出口探测、自定义工具、重放器、自更新与采集脚本默认从 20 个浏览器 UA 样本中随机选择；可通过 `AWAKENINGOFINSECTS_HTTP_USER_AGENT` 指定固定值。

**并发与启动参数**：每个任务的 work agent 数在「系统设置」中配置（默认 3）；`./start.sh -addr :8787 -proxy :8788` 可调整前端/API 与流量录制代理端口。

**部署环境变量**：`docker-compose.yml` / `.env` 支持镜像、Tag、内存上限 `AWAKENINGOFINSECTS_MEMORY_LIMIT`、PID 上限 `AWAKENINGOFINSECTS_PIDS_LIMIT`、单命令内存 `AWAKENINGOFINSECTS_TOOL_MEMORY_LIMIT_MB`、超时 `AWAKENINGOFINSECTS_TOOL_TIMEOUT_S`、主机数据目录、网关 Token 等。

完整说明见 **[部署与配置](docs/部署与配置.md)**。

---

## 🔐 安全机制

- **JWT 身份认证**：登录签发 JWT，密钥文件保存在工作区外并限制权限；密码使用 **bcrypt** 哈希，校验 8~72 字节。
- **两步验证（TOTP）**：可在「系统设置 → 安全 → 两步验证」绑定身份验证器（扫码或手动密钥）；启用后登录需要密码 + 6 位动态码，并提供 10 个一次性恢复码（仅显示一次，库中只存 SHA-256 摘要），支持重新生成与关闭。
- **登录失败限速与审计**：同一来源 15 分钟内连续失败 5 次锁定 15 分钟（HTTP 429 并返回剩余时间），成功登录后清零；登录、两步验证与密码操作写入 `auth_audit_log`（保留最新 5000 条），可在「系统设置 → 安全 → 登录审计」查看。
- **HTTP Basic Auth 访问验证（可选）**：在入口增加一层独立账号密码验证；密码仅保存 bcrypt 哈希，验证 Cookie HttpOnly 且有效期 12 小时。
- **MCP 服务端安全**：`/mcp` 仅接受访问令牌，不经过 Basic Auth；支持来源白名单与可信代理、权限范围、企业与任务限额、每小时配额、吊销与调用审计。
- **SSRF 防护**：默认拦截 loopback、云元数据、链路本地地址等敏感目标；通知投递在连接层拦截内网地址；WebFetch / 代理出口经过统一校验。
- **沙箱与资源隔离**：非 root 沙箱容器、docker-socket-proxy 白名单过滤、单命令内存 / PID / 超时保护、Compose 容器内存与 PID 上限。
- **更新与备份安全**：自更新强制校验 `SHA256SUMS` 并冒烟测试，连续启动失败自动回滚；备份在单事务快照内导出并在恢复前完整校验。
- **其他**：CORS 仅在 localhost 场景放行 credentials；通知与日志做敏感信息脱敏；支持 `reset-password.sh` 重置管理员密码；上游归属与修改记录见 `NOTICE.md`。

---

## ❓ 常见问题

### 1. 页面「一键更新」不可用？

页面一键更新依赖 `start.sh` / `start.bat` 守护进程，且开发构建（版本号为 `dev` 或带 `git describe` 后缀）不提供更新。Docker 下页面更新只替换主二进制，整套升级与回滚请使用 `./update.sh`。详见 [部署与配置](docs/部署与配置.md)。

### 2. 忘记 HTTP Basic Auth 验证密码？

可连接应用数据库执行 `UPDATE settings` 关闭访问验证后重启（SQL 见 [部署与配置](docs/部署与配置.md)），再用惊蛰管理员账号登录重新配置。管理员登录密码可通过 `./reset-password.sh` 重置。

### 3. 恢复备份后任务为什么暂停了？

为避免在新机器上自动继续向目标发起请求，备份中未结束的任务恢复后保持暂停，需要手动恢复；备份中已完成的数据与配置随数据库一起迁移。详见 [部署与配置](docs/部署与配置.md)。

### 4. 反向代理后活动流一直转圈 / 备份上传失败？

SSE 是长连接，请关闭代理缓冲（`proxy_buffering off`、`proxy_read_timeout` 延长）；备份恢复需要放宽 `client_max_body_size` 并关闭 `proxy_request_buffering`。示例配置见 [部署与配置](docs/部署与配置.md)。

### 5. Windows 下 `go test` 编译或执行失败？

部分用例依赖 Unix 环境（`syscall.Kill`、`.sh` 脚本执行、`/` 路径断言），建议在 WSL、Linux 或 macOS 运行后端测试；普通编译 `go build ./...` 不受影响。详见 [开发与测试](docs/开发与测试.md)。

### 6. 如何改为本仓库构建的镜像与在线更新源？

镜像与发布地址已统一为 `zapcoman/awakeningofinsects*` 与 `ZapcoMan/AwakeningOfInsects`；已有 Docker 部署迁移步骤、Compose 覆盖示例及 `update.sh` 用法见 [部署与配置](docs/部署与配置.md)。

---

## 🤝 贡献指南

1. Fork 本仓库
2. 创建特性分支：`git checkout -b feature/AmazingFeature`
3. 提交更改：`git commit -m 'feat: add some feature'`
4. 推送分支：`git push origin feature/AmazingFeature`
5. 提交 Pull Request

提交前请确保 `go build ./...` 与相关测试通过；如修改了文档、安装脚本或交互流程，请同步更新 `docs/` 下对应文档。

---

## 📄 许可证与使用声明

本项目基于 [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX.git) 二次开发；上游 `RuoJi6/ARTEX` 源自 [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)，原由 [ChainReactors](https://www.chainreactors.ai) 维护。本仓库移除了上游 Git 提交历史、按二次开发需要独立维护，但完整保留上游版权归属、[LICENSE](LICENSE) 与署名声明，详见 [NOTICE.md](NOTICE.md)。

- **开源协议**：**GNU Affero General Public License v3.0（AGPL-3.0）**，完整条款见 [LICENSE](LICENSE)。
- **使用限制**：本项目仅供个人学习、代码研究与**本地隔离环境**技术验证使用；**严禁**对任何线上系统或未授权目标发起实际测试或攻击性行为。使用者须自行遵守所在国家/地区法律法规并承担全部责任；完整条款见 [声明与参考](docs/声明与参考.md)。
- **商业授权说明**：本二次开发仓库仅按 AGPL-3.0 提供，不提供闭源商业授权，也不代表上游对本项目的认可或背书。

---

## 📞 交流与联系

- 文档导航与详细功能说明：[docs/](docs/)
- 项目问题与建议：欢迎提交 Issue / Pull Request
- 交流群：关注微信公众号 **SecSentry**，后台私信入群；参考资料与开源守护计划见 [声明与参考](docs/声明与参考.md)

*最后更新时间：2026-12-21*
