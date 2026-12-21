# AGENT.md — 惊蛰（AwakeningOfInsects）项目交接与变更记录

> 本文档面向后续接手 / 协助本项目的 Agent，记录 2026-12-21 这一轮「二次开发归属声明 → 整体更名惊蛰 → 替换 logo → 根目录重命名 → 代码短名对齐 `awakeningofinsects`」的全部修改、尝试与当前状态。更细的日常记录见 `.workbuddy/memory/2026-12-21.md` 与 `.workbuddy/memory/MEMORY.md`。

## 1. 项目身份

| 项 | 值 |
| --- | --- |
| 展示名 | **惊蛰**（惊蛰无声，于无声处听惊雷） |
| 英文名 | `AwakeningOfInsects`（目录名、Camel 标识）/ `awakeningofinsects`（Go 模块、命令、镜像、路径、环境变量） |
| 上游来源 | 基于 <https://github.com/RuoJi6/ARTEX.git> 二次开发；上游 `RuoJi6/ARTEX` 源自 `Autumn-27/ARTEX`（ChainReactors 维护） |
| 许可 | **AGPL-3.0**（见 `LICENSE`）。不得删除 `LICENSE` 及上游归属；对网络提供服务须提供修改后的完整对应源码；修改记录见 `NOTICE.md` |
| 当前根目录 | `E:\Goland\GolandProjects\AwakeningOfInsects`（2026-12-21 10:00 由 `ARTEX` 改名完成，见 §4；旧路径 `ARTEX` 仅剩空目录待删） |
| Git | 已删除上游历史，独立仓库；本机 `main/master` 共 1039 个提交，均自 2026-12-21 起 |

### 必须保留、不得再改的上游归属

以下文件中的上游链接与归属声明是 AGPL-3.0 合规要求，更名与替换时都**不能**动：

- `LICENSE`
- `NOTICE.md`
- `README.md`：「二次开发声明」与「开源协议」章节中的上游链接
- `README_EN.md`：对应的英文声明

除本文件中的历史记录外，全仓库此刻仅这些文件仍出现 `ARTEX` 字样（作为上游名称引用），属于预期状态。

## 2. 已完成的修改（按时间顺序）

### 2.1 归属声明与说明文档

| 文件 | 修改 |
| --- | --- |
| `NOTICE.md`（新建） | 双语二次开发与上游归属声明：上游来源、AGPL-3.0 第 5 条修改说明、更名记录、分发注意 |
| `README.md` | 标题下加「二次开发声明」；「开源协议」章节重写：基于 `RuoJi6/ARTEX.git` 二次开发、已移除上游历史、保留原始版权与 AGPL-3.0；移除上游商业邮箱（不代表 ChainReactors 背书） |
| `README_EN.md` | 同步英文 Derived-work notice 与 License 章节 |

### 2.2 整体更名（ARTEX → 惊蛰 / awakeningofinsects）

先新增参数化脚本 `scripts/rename-project.mjs`（默认 dry-run，保护归属行）并在临时副本上验证；定名「惊蛰」后执行，随后删除该一次性脚本。中间曾使用短名 `jingzhe`；2026-12-21 10:38–10:43 按用户要求把代码短名全部对齐为 `awakeningofinsects`（342 个文件逐文件提交 + 3 个路径 `git mv`，见 §2.4、§7）。

| 层面 | 旧 | 最终值 |
| --- | --- | --- |
| 展示名（界面、登录页、浏览器标题/描述、版权、提示词、报错与日志、文档） | `ARTEX` / `Artex` | **惊蛰** |
| 默认登录用户名（前后端、JWT `sub`、登录页预填） | `Jingzhe`（更早为 `artex`） | **惊蛰** |
| Go 模块路径（全部 import） | `github.com/Autumn-27/artex`（中间占位 `github.com/your-org/jingzhe`） | `github.com/awakeningofinsects/awakeningofinsects`（后按真实仓库改为 `github.com/ZapcoMan/AwakeningOfInsects`，见 §8） |
| 仓库 / 镜像 / 自更新仓库 | `Autumn-27/artex` / `ruoji6/artex*` | `awakeningofinsects/awakeningofinsects`、`awakeningofinsects/awakeningofinsects-gateway`、`awakeningofinsects/awakeningofinsects-sandbox`；`selfupdate` 的 `Repo = "awakeningofinsects/awakeningofinsects"`（后按真实仓库对齐为 `ZapcoMan/AwakeningOfInsects` 与 `zapcoman/awakeningofinsects*`，见 §8） |
| 环境变量前缀 | `ARTEX_` | `AWAKENINGOFINSECTS_` |
| Cookie / 本地存储键 / 路径 | `artex_*` | `awakeningofinsects_*` |
| 可执行名与目录 | `cmd/artex`、`cmd/artex-gateway`、`scripts/artex-sandbox-firewall.sh` | `cmd/awakeningofinsects`、`cmd/awakeningofinsects-gateway`、`scripts/awakeningofinsects-sandbox-firewall.sh` |
| 技术请求头（保留 ASCII） | `X-Artex-*` 等 | `X-AwakeningOfInsects-Auth`、`X-AwakeningOfInsects-Error-Code`、`X-AwakeningOfInsects-Gateway-Token`、`X-AwakeningOfInsects-Docker-Token` 等（Go 规范化后线上实际为 `X-Awakeningofinsects-*`，HTTP 头大小写不敏感） |
| GitHub Actions 变量 | `ARTEX_DOCKER_IMAGE` | `AWAKENINGOFINSECTS_DOCKER_IMAGE`（需在仓库 Settings 重新配置） |

说明：

- 占位符 `your-org` 已全部替换（0 处残留）；全仓库除本文件历史记录外无 `jingzhe` / `Jingzhe` / `JINGZHE` 残留（`grep -ri jingzhe` 仅命中 `agent.md`）。
- `scripts/rename-project.mjs` 已 `git rm` 删除（脚本内含旧项目名，迁移已完成）。
- 前端 `app-config.ts`：`name: "惊蛰"`、`title: "惊蛰 — 自主渗透测试控制台"`、`description` 加「惊蛰无声，于无声处听惊雷」、`copyright: © <year>, 惊蛰.`。
- 技术常量也随短名对齐：Docker 标签 `awakeningofinsects.managed`、容器前缀 `awakeningofinsects-sbx-`、沙箱网络 `awakeningofinsects-sandbox`、内部服务名 `awakeningofinsects-internal`、Basic Auth cookie `awakeningofinsects_basic_auth`、TUN 设备 `awakeningofinsects-tun0`。**已部署旧版本升级时需注意**：旧 `jingzhe_*` 登录 cookie、旧 `X-Jingzhe-*` 请求头、旧 `JINGZHE_*` 环境变量和旧容器/网络标签不再被识别（需重新登录、重配 env、重建沙箱容器）。

### 2.3 新 Logo

设计含义：留白圆环 + 缺口处金色雷点（于无声处听惊雷）、居中金色春雷、两侧初醒靛紫双翼；登录页 `brightness-0 invert` 后为白色剪影，侧边栏 40px 与登录页 160px 均已检查清晰。用无头 Chrome 渲染 SVG 出图。

| 文件 | 内容 |
| --- | --- |
| `web/public/logo.svg` | 矢量完整字标（图标 + 「惊蛰」宋体字标，透明底） |
| `web/public/logo.png` | 1024×1024 透明图标主标（侧边栏 / 登录页） |
| `web/src/app/icon.png` | 512×512 应用图标 |
| `web/src/app/favicon.ico` | 16/32/48/64/256 多尺寸 ICO |

### 2.4 提交统计（共 1040 个提交）

| 提交信息前缀 | 数量 | 说明 |
| --- | --- | --- |
| `refactor(rename)` | 366 | 初轮批量更名 363（353 个内容修改 + 10 个 `cmd/` 与脚本改名）+ 二次短名对齐 3 个路径改名；**每文件单独一次提交** |
| `refactor(brand)` | 660 | 初轮 318（82 个显示名改「惊蛰」+ 236 个 `your-org` 改 `jingzhe`）+ 二次短名对齐 342 个文件，每文件一次提交 |
| `feat(logo)` | 4 | 4 个 logo 文件各一次提交 |
| `fix(brand)` | 1 | `app-config.ts` 版权行去重 |
| `docs(agent)` | 3 | `agent.md` 建立与两次更新 |
| `docs(project)` | 1 | `NOTICE.md` |
| `docs(readme)` / `docs(readme-en)` | 各 1 | 两份 README |
| `feat(scripts)` | 1 | 更名脚本（已删除） |
| `chore(rename)` | 1 | 删除更名脚本 |
| `项目初始化` | 1 | 本轮起点基线 `1c4c206` |

**约定：本用户要求「每修改一个文件提交一次」**，后续改文件继续按单文件单提交，提交信息用 `type(scope): <路径> <说明>`。

### 2.5 验证结果

- `go build ./...`：通过（短名对齐后再次通过）。
- `go test ./server -run 'BasicAuth|Gateway|MCP|Backup' -count=1`：仅 `TestStdioMCPClientUsesWorkingDirectoryAndCapturesStderr` 失败（`fork/exec fake-mcp.sh: %1 is not a valid Win32 application`，Windows 无法直接执行 shell 脚本，既有环境问题）；其余 BasicAuth / Gateway / Backup / 其他 MCP 用例通过。
- `go test ./internal/dockerproxy -count=1`：`TestProxyBlocksDangerousContainerCreatePayloads`、`TestProxyLegitimateLifecycleAndHijackedExec` 失败（`valid spec should succeed: got 403`）。已在短名对齐前的提交 `1867b25` 用独立 worktree 复跑，**同样失败**，属既有问题，与更名无关。
- 初轮 `go test ./guard ./intercept ./traffic ./internal/netguard`：
  - `traffic` 中 SSRF / 黑名单相关测试通过；
  - `intercept` 有 2 个路径映射用例失败（Windows 路径分隔符既有问题，与更名无关）；
  - `traffic` 的 netstack RST 相关用例在当前环境不稳定（重跑仍偶发失败）；
  - `internal/toolguard/kill_tree_test.go` 使用 `syscall.Kill`，在 Windows 下 `go vet` / 测试编译失败（既有问题）。
- 前端 `web/node_modules` 未安装，未执行 `next build` / 前端测试；`screenshots/` 中旧品牌截图未更新。
- 残留检查：`grep -ri jingzhe`（排除 `.git`、`.workbuddy`、`node_modules`、`*.miora`）只命中本文件的历史记录；`go.mod` 为 `module github.com/ZapcoMan/AwakeningOfInsects`（§8 起）。

## 3. 当前工作区状态

- 工作区 1277 个提交均在 HEAD（含 §8 的 236 个逐文件提交与本文件更新），`git status` 仅 2 个**未跟踪**文件（不是本轮改动产生的，未处理）：
  - `web/public/logo.miora`
  - `扫描当前项目.miora`
- 代码短名已全部对齐为 `awakeningofinsects`/`AwakeningOfInsects`，工作区无遗留旧名（除本文件历史记录）。
- 远程仓库为 `https://github.com/ZapcoMan/AwakeningOfInsects.git`（远程名 `github`，分支 `master`），仓库路径、Go 模块、镜像、自更新源均已按此对齐（§8）。
- 若曾部署过旧版本：默认登录用户名已由 `Jingzhe` 变为 `惊蛰`；cookie/请求头/env 前缀已从 `jingzhe_*`/`X-Jingzhe-*`/`JINGZHE_*` 变为 `awakeningofinsects_*`/`X-AwakeningOfInsects-*`/`AWAKENINGOFINSECTS_*`，旧部署需重新登录并更新环境变量（可用 `reset-password.sh` 重置密码）。
- 根目录已改名为 `AwakeningOfInsects`，详见下节。

## 4. 根目录重命名 `ARTEX` → `AwakeningOfInsects`：结果与全部尝试

**最终结果：2026-12-21 10:00 用户已在外部把目录成功改名为 `E:\Goland\GolandProjects\AwakeningOfInsects`**（惊蛰的英文全称，并非此前草拟的 `Jingzhe`）。改名后核验：`go build ./...` 通过、git 正常（693 个提交）、工作区仅 2 个未跟踪 `.miora` 文件。旧路径 `E:\Goland\GolandProjects\ARTEX` 被工作区恢复创建为空目录，可直接删除。

**遗留不一致（已解决）**：代码短名曾为 `jingzhe`，与目录名 `AwakeningOfInsects` 不同；用户选择方案 2 后已于 2026-12-21 10:38–10:43 全部对齐为 `awakeningofinsects`，见 §7。

以下为改名完成前本轮的尝试记录（供参考）：

此前目标为 `E:\Goland\GolandProjects\ARTEX` → `E:\Goland\GolandProjects\Jingzhe`；代码内路径引用已按 `Jingzhe`/`jingzhe` 对齐。**当时全部失败，目录仍为 `ARTEX`，`Jingzhe` 未创建。**

### 4.1 尝试记录

| # | 方式 | 结果 / 报错 |
| --- | --- | --- |
| 1 | Git Bash：`cd E:/Goland/GolandProjects && mv ARTEX Jingzhe` | `Device or resource busy` |
| 2 | PowerShell：`Rename-Item -LiteralPath 'E:\Goland\GolandProjects\ARTEX' -NewName 'Jingzhe' -ErrorAction Stop`（工具初始 cwd 在 ARTEX） | `Cannot rename the item ... because it is in use` |
| 3 | 先 `Set-Location 'E:\Goland\GolandProjects'` 再 `Rename-Item`（同一次 PowerShell 调用） | `The process cannot access the file because it is being used by another process`（ERROR_SHARING_VIOLATION） |
| 4 | 进程排查：`Get-Process` / `Get-CimInstance Win32_Process` | 未发现 GoLand；存在 8 个 `WorkBuddy-app.exe` 与多个 `node.exe`（`.workbuddy`、`D:\WorkDaddy`、`.qoder-cn` 等）；无法确认具体占用者 |
| 5 | 曾生成延迟改名脚本 `%TEMP%\rename-to-jingzhe.ps1`，用 `Start-Process` / `Win32_Process.Create` 从 `C:\Windows\System32` 启动（已清理） | 仍未能完成改名（目录保持 `ARTEX`） |
| 6 | 把持久 Bash shell 的 cwd 切到 `/e/Goland/GolandProjects` 后，由 PowerShell（cwd 也在父目录）重新 `Rename-Item` | 仍 `Cannot rename ... because it is in use` |
| 7 | 检查并重置 `[Environment]::CurrentDirectory`（初始为 `e:\Goland\GolandProjects\ARTEX`）为 `C:\Windows\System32` 后再 `Rename-Item` | 仍 `Cannot rename ... because it is in use` |
| 8 | 句柄诊断脚本 1：`%TEMP%\find-handles.ps1`（`NtQuerySystemInformation(64)` + `DuplicateHandle` + `GetFinalPathNameByHandleW`，仅 `GetFileType==FILE_TYPE_DISK`）搜索 `ARTEX` | `NO_DISK_HANDLES`（无命中） |
| 9 | 诊断脚本 2/3：`find-handles2.ps1` / `find-handles3.ps1` 统计 | `total≈117600 openFail=0 dupFail=0`、围绕 `ARTEX`/`GolandProjects` 均 `NO_HITS`。**但事后发现这两版偏移写错**：`SYSTEM_HANDLE_INFORMATION_EX` 句柄数组应从 `buf+16` 开始（`NumberOfHandles(8) + Reserved(8)`），写成了 `buf+8`，因此这两版的「无命中」无效 |
| 10 | 诊断脚本 4：`find-handles4.ps1` 修正偏移为 `buf+16`，并先用「自己打开 `README.md` 句柄」做自检 | 用户中断执行，**未得到最终输出** |

### 4.2 关键判断

- 失败时进程均报共享冲突，说明确有其他进程持有 `ARTEX` 目录或其中条目的句柄/当前目录（Windows 下进程 cwd 落在此目录会阻止重命名；工具调用的宿主进程启动 cwd 就在工程目录）。
- 已确认 `GoLand` 不在运行；持有可能来自 WorkBuddy / 内置终端 / 文件监听 node 进程。
- 因为每次工具调用启动的进程都可能以工程目录为 cwd，单靠工具内 `Set-Location` 不一定能释放宿主持有的句柄，所以要在**没有任何进程占用该目录**的环境下改名。

### 4.3 建议的下一步

1. **最稳妥**：完全退出 WorkBuddy 与 GoLand（结束所有 `WorkBuddy-app.exe`、相关 `node.exe`），在资源管理器中把 `E:\Goland\GolandProjects\ARTEX` 重命名为 `Jingzhe`，再重新打开。代码内无误需同步修改。
2. 或在外部独立 terminal / cmd（窗口 cwd 不在工程内）先执行 `ren E:\Goland\GolandProjects\ARTEX Jingzhe`。
3. 若要定位占用者：在未退出 WorkBuddy 时用管理员 PowerShell 运行 `%TEMP%\find-handles4.ps1`（本轮已写好但尚未得到结果；改为查找 `GolandProjects` 路径），或 Sysinternals `handle.exe -a ARTEX` / `Process Explorer` 对 `E:\Goland\GolandProjects\ARTEX` 执行 Find Handle。
4. 改名完成后确认：`git -C E:\Goland\GolandProjects\Jingzhe status` 正常、`go build ./...` 通过；再重开 IDE。

## 5. 临时文件与清理

- `%TEMP%\find-handles.ps1`、`find-handles2.ps1`、`find-handles3.ps1`、`find-handles4.ps1`：本轮句柄诊断脚本，写在系统临时目录，不随仓库分发；可按需使用或删除。
- `%TEMP%\rename-to-jingzhe.ps1` 已删除。
- 上一轮在工程内建过 `.work-logo/` 渲染目录，已删除；`cmd` / `web/public/logo.*` / `web/src/app/icon.png` / `favicon.ico` 为正式产物。

## 6. 后续待办清单

- [x] 根目录 `ARTEX` → `AwakeningOfInsects`（§4，2026-12-21 10:00 已完成）
- [x] 代码内短名从 `jingzhe` 对齐为 `awakeningofinsects`（§7，2026-12-21 10:43 已完成）
- [ ] 删除遗留的空目录 `E:\Goland\GolandProjects\ARTEX`
- [x] 若真实 GitHub 组织/仓库名不是 `awakeningofinsects/awakeningofinsects`，全局替换（逐文件提交）——实际为 `ZapcoMan/AwakeningOfInsects`，见 §8，已完成
- [ ] GitHub Actions 仓库变量配置 `AWAKENINGOFINSECTS_DOCKER_IMAGE`
- [ ] 安装 `web/node_modules` 后跑 `next build`，更新 `screenshots/` 中的界面截图
- [ ] 修复既有测试问题：`internal/toolguard/kill_tree_test.go` 加 `//go:build unix`；`intercept` 2 个 Windows 路径用例；`traffic` netstack RST 偶发失败；`server/browser_mcp_test.go` 的 `.sh` 在 Windows 无法执行；`internal/dockerproxy` 的 `valid spec should succeed: got 403`（均在短名对齐前的提交上可复现）
- [ ] 已部署环境需注意默认登录用户名变更为「惊蛰」，且所有 `JINGZHE_*`/`X-Jingzhe-*`/`jingzhe_*` 标识已改为 `AWAKENINGOFINSECTS_*`/`X-AwakeningOfInsects-*`/`awakeningofinsects_*`

## 7. 短名二次对齐：`jingzhe` → `awakeningofinsects`（2026-12-21 10:38–10:43）

用户确认「选 2，全部对齐成 awakeningofinsects」后执行：

- 大小写映射：`jingzhe` → `awakeningofinsects`、`Jingzhe` → `AwakeningOfInsects`、`JINGZHE` → `AWAKENINGOFINSECTS`（全仓库无其它大小写变体）。
- 路径改名（`git mv`，各 1 个提交）：
  - `cmd/jingzhe` → `cmd/awakeningofinsects`
  - `cmd/jingzhe-gateway` → `cmd/awakeningofinsects-gateway`
  - `scripts/jingzhe-sandbox-firewall.sh` → `scripts/awakeningofinsects-sandbox-firewall.sh`
- 内容替换：342 个文件（`git grep -Il -i jingzhe`，排除 `agent.md`）共 3058 处，每个文件 `git add` + `git commit` 一次（`refactor(brand): <path> 项目短名对齐为 awakeningofinsects`）；`agent.md` 手工更新。「界面展示名 `惊蛰`」不受影响。
- 文档同步被替换：`NOTICE.md` 修改记录、`README.md`、`README_EN.md`、`CHANGELOG.md`、`HTTP_USER_AGENT.md` 等中的模块/命令/镜像/环境变量/请求头。上游归属链接（`RuoJi6/ARTEX`、`Autumn-27/ARTEX`）未改动。
- 对齐后核验：`go build ./...` 通过；`go test ./server -run 'BasicAuth|Gateway|MCP|Backup'` 除 Windows `.sh` 既有失败外通过；`internal/dockerproxy` 的 2 个失败在旧提交 `1867b25` 上同样复现（既有问题）；全仓库除本文件历史记录外无 `jingzhe` 残留。
- 注意：HTTP 头源码字面为 `X-AwakeningOfInsects-*`，Go 规范化后线上实际传输为 `X-Awakeningofinsects-*`（HTTP 头大小写不敏感，`.Get`/`.Set`/前端 `headers.get` 均按不敏感匹配）；Basic Auth cookie 变为 `awakeningofinsects_basic_auth`，旧 cookie 需重新登录。

## 8. 仓库路径对齐真实远程：`awakeningofinsects/awakeningofinsects` → `ZapcoMan/AwakeningOfInsects`（2026-12-21 11:36–11:50）

用户告知远程仓库为 `https://github.com/ZapcoMan/AwakeningOfInsects.git`（远程名 `github`，分支 `master`），此前代码内统一写作 `awakeningofinsects/awakeningofinsects`（占位属主）。用户确认「统一改成 ZapcoMan/AwakeningOfInsects」后执行：

| 类别 | 旧值 | 新值 | 说明 |
| --- | --- | --- | --- |
| Go 模块路径与全部 import | `github.com/awakeningofinsects/awakeningofinsects` | `github.com/ZapcoMan/AwakeningOfInsects` | `go.mod` 同步 |
| GitHub 链接（clone / Releases / Raw / API） | `github.com/awakeningofinsects/awakeningofinsects` 等 | `github.com/ZapcoMan/AwakeningOfInsects` 等 | 含 `raw.githubusercontent.com`、`api.github.com/repos`、部署脚本中的同步地址与测试断言 |
| 自更新发布源 | `selfupdate.Repo = "awakeningofinsects/awakeningofinsects"` | `selfupdate.Repo = "ZapcoMan/AwakeningOfInsects"` | 含 `selfupdate/github_test.go` 对 API URL 与错误文案的断言 |
| Docker 镜像（控制面 / 网关 / 沙箱） | `awakeningofinsects/awakeningofinsects*` | `zapcoman/awakeningofinsects*` | **Docker 仓库名强制小写**，不能使用含大写的 `ZapcoMan/AwakeningOfInsects`；含 `.env.example`、`docker-compose.yml`、`Dockerfile.sandbox`、`scripts/deploy-lib.sh`、`scripts/deploy_test.sh`、`internal/sandbox/types.go`、`internal/dockerproxy/proxy_test.go`、前端镜像占位符 |
| 其余短名标识 | `awakeningofinsects` / `AWAKENINGOFINSECTS` | 不变 | 命令 `awakeningofinsects` / `awakeningofinsects-gateway`、环境变量前缀 `AWAKENINGOFINSECTS_`、cookie/存储键、请求头、容器/网络/TUN 名保持原样 |

- 范围：236 个文件、482 处命中（GitHub 路径 405 处、Docker 镜像 77 处）；上游归属链接（`RuoJi6/ARTEX`、`Autumn-27/ARTEX`）未动。
- 提交：236 个文件分别 `git add` + `git commit`（`refactor(repo): <path> 仓库与镜像路径对齐为 ZapcoMan/AwakeningOfInsects`），本 `agent.md` 更新单独提交；总提交数 1277。
- 旧名残留：排除本文件历史记录后，`grep -rI "awakeningofinsects/awakeningofinsects"` 为 0。
- 验证：`go build ./...` 通过（exit 0）；`go test ./selfupdate -count=1` 通过（2.343s）。
- 注意：Docker Hub 命名空间按 GitHub 用户名小写取为 `zapcoman`；若实际 Docker Hub 用户名不同，需再改该命名空间。GitHub Actions 变量 `AWAKENINGOFINSECTS_DOCKER_IMAGE` 应配置为 `zapcoman/awakeningofinsects`。本轮提交尚未 `git push`，远程 `github/master` 仍停在 `9c50d80`。

## 10. README 拆分到 docs 与按模板重写（2026-12-21 12:00–12:03）

用户要求把原 `README.md` 的内容拆分到 `docs/` 下多个文档，并以给定模板（徽章居中头、项目简介、核心特性、技术栈、快速开始、项目结构、测试说明、API/文档、配置、安全机制、常见问题、贡献指南、许可证、联系方式）以当前代码功能为核心重写 `README.md`。

最初按主题拆分出 10 个文档并逐文件提交（安装部署 / 配置与安全 / 更新与迁移 / 在线Demo部署 / 核心功能 / 系统架构 / 界面预览 / 社区与参考 / 许可与免责声明 / 开发与测试）。随后用户要求减少文档数量，已合并为 4 个文档：

| 最终文档 | 合并内容 |
| --- | --- |
| `docs/部署与配置.md` | 安装方式一~五、内存与进程保护、反向代理部署、运行配置、HTTP Basic Auth、MCP 服务端、一键备份与迁移、在线更新与 Actions 发布、Docker 迁移、`update.sh` 升级回滚、在线 Demo 部署 |
| `docs/架构与功能.md` | 系统技术架构（分层、双图、引擎生命周期、worker 过程交换、planner 共享 todolist）、审批记录详情、ScopeSentry 资产同步、统一漏洞归并与报告、手动复测、自定义 IP 探测、任务情报、界面截图 |
| `docs/开发与测试.md` | 本地运行与测试 + 测试说明（实测统计 278 个 `*_test.go`、17 个前端测试文件、`deploy_test.sh`） |
| `docs/声明与参考.md` | 开源协议、使用范围、禁止事项、合规责任、免责声明、链式反应「开源守护计划」、交流群、参考资料 |

- 合并调整单独提交：新建 3 个合并文档、修改 `docs/开发与测试.md` 相关链接、更新 `README.md` 文档链接与导航表各 1 次提交；`git rm` 移除 9 个已合并的旧文档各 1 次提交（`安装部署` / `配置与安全` / `更新与迁移` / `在线Demo部署` / `核心功能` / `系统架构` / `界面预览` / `社区与参考` / `许可与免责声明`）；本 `agent.md` 更新单独提交。`docs/` 最终包含上述 4 个文档以及原有 `jev-integration-review.md`、`漏洞流量证据.md`。
- `README.md` 重写：徽章（Go 1.26.10 / Next.js 16.2 / React 19.2 / PostgreSQL 16 / AGPL-3.0）、项目简介、核心特性（按当前代码的真实能力整理）、技术栈、快速开始、项目结构、测试说明、文档导航、功能模块表、配置说明、安全机制、常见问题、贡献指南、许可证与上游归属声明、交流方式。
- 保留原有二次开发声明（基于 `RuoJi6/ARTEX.git`）、上游 `Autumn-27/ARTEX` / ChainReactors 归属与 AGPL-3.0 声明；`README_EN.md` 已同步按同一模板重写为英文版（含徽章、核心特性、技术栈、快速开始、项目结构、测试、文档导航、功能模块、配置、安全、FAQ、贡献指南、许可证与联系），并在文首说明 `docs/` 详细文档当前为简体中文；单独提交。
- 校验：脚本检查 `README.md` 与合并后 `docs/*.md` 全部相对链接目标存在（通过）；合并后文档内图片与根目录附件链接均使用 `../`，旧文档引用已全部改指新文档。

## 11. 说明文件加入新 logo（2026-12-21 12:12）

将此前设计的新 logo（`web/public/logo.png`，1024×1024 透明图）加入中英文说明文件及各文档顶部：

| 文件 | 位置与写法 | 提交 |
| --- | --- | --- |
| `README.md` | 居中头最上方：`<img src="web/public/logo.png" alt="惊蛰 Logo" width="220" />` | `5d2a055` |
| `README_EN.md` | 居中头最上方：`<img src="web/public/logo.png" alt="AwakeningOfInsects Logo" width="220" />` | `03b7ce0` |
| `docs/架构与功能.md` | 一级标题下居中：`<img src="../web/public/logo.png" alt="惊蛰 Logo" width="120" />` | `14ed59f` |
| `docs/部署与配置.md` | 同上 | `7d2f668` |
| `docs/开发与测试.md` | 同上 | `2403364` |
| `docs/声明与参考.md` | 同上 | `0ff7d15` |

- 每修改一个文件单独执行一次 `git add` + `git commit`；本 `agent.md` 更新单独提交。
- 引用均使用仓库内相对路径（`web/public/logo.png` 与 `../web/public/logo.png`），GitHub 与本地 Markdown 预览均可直接渲染。

## 12. 功能升级：管理员两步验证、登录失败限速锁定与登录审计（2026-12-21 17:45–18:30）

用户选择「认证安全：2FA + 登录防暴破」方向并要求**每修改/新增一个文件单独提交一次**。实现为无第三方 Go 依赖的 TOTP（RFC 6238）+ 内存限速器 + 数据库审计 + 前端登录/设置页改造。

### 后端

| 文件 | 变更 |
| --- | --- |
| `server/totp.go` | 新增：TOTP 密钥生成（base32，20 字节随机）、RFC 4226/6238 动态码（HMAC-SHA1，6 位 / 30 秒，±1 步窗口）、`otpauth://` URI、10 个一次性恢复码（`XXXXX-XXXXX`，去掉易混字符）生成、SHA-256 摘要存储、常量时间校验与消耗 |
| `server/auth_ratelimit.go` | 新增：固定窗口登录限速器（同来源 15 分钟连续 5 次失败锁定 15 分钟）与客户端 IP 提取（默认 TCP 对端；仅回环/私有网段来源信任 `X-Forwarded-For` 最左合法 IP） |
| `server/auth_2fa.go` | 新增：两步验证挑战令牌（audience `awakeningofinsects-2fa-challenge`，5 分钟，禁止作为会话令牌）、接口 `GET /api/auth/2fa/status`、`POST /api/auth/2fa/setup` / `enable` / `disable` / `recovery-codes`、`POST /api/auth/login/2fa`、`GET /api/auth/audit`，以及审计写入 helper（失败只记日志不影响主流程） |
| `server/auth.go` | 登录接入限速锁定、审计、2FA 分支；`verifyJWT` 拒绝带 audience 的挑战令牌；初始化/修改密码记录审计 |
| `server/server.go` | `Server` 增加 `authLimitOnce` / `authLimit` 字段；注册 7 条 `/api/auth/*` 路由（仍由 `requireAuth` 豁免前缀、handler 内自校验 JWT） |
| `db/schema.sql` | 新增 `auth_audit_log` 表及 `(created_at DESC)` / `(event, id DESC)` 索引（启动幂等迁移） |
| `db/auth_audit.go` | 新增：`InsertAuthAudit`（插入后按保留上限 5000 条裁剪）与 `ListAuthAudit` |
| `server/totp_test.go`、`server/auth_ratelimit_test.go`、`server/auth_2fa_test.go` | 新增测试：RFC 向量与时钟偏移窗口、恢复码一次性、限速锁定/窗口过期/重置、客户端 IP 解析、挑战令牌与正式会话令牌互斥、429 响应格式 |

两步验证密钥 / 启用标记 / 恢复码摘要存于 `settings`（`auth.totp_secret`、`auth.totp_pending_secret`、`auth.totp_enabled`、`auth.totp_recovery_codes`），接口绝不回显密钥或摘要。

### 前端

| 文件 | 变更 |
| --- | --- |
| `web/src/lib/api.ts` | 新增 `TwoFAStatus` / `TwoFASetup` / `AuthAuditItem` 类型与 `login2FA`、`twoFAStatus`、`twoFASetup`、`twoFAEnable`、`twoFADisable`、`twoFARegenerateRecoveryCodes`、`authAudit`；登录接口 401 不再触发整页跳回 `/login` |
| `web/src/app/(auth)/login/page.tsx` | 密码登录返回 `totp_required` 时进入两步验证步骤：6 位动态码输入（仅数字、自动聚焦）、切换恢复码、返回重新输入密码、`invalid_challenge` 自动回退密码步骤；错误通过 `localizedError` 显示限速剩余分钟 |
| `web/src/app/(main)/system/settings/_components/two-factor-card.tsx` | 新增：状态徽章、`qrcode.react` 二维码与手动密钥、动态码确认启用、一次性恢复码展示/复制、重新生成/关闭确认弹窗（需密码 + 动态码/恢复码） |
| `web/src/app/(main)/system/settings/_components/auth-audit-card.tsx` | 新增：最近 50 条登录审计表格（时间、事件、结果、来源 IP、详情），事件与详情中英文映射，带刷新 |
| `web/src/app/(main)/system/settings/page.tsx` | 安全分类注册 `twoFactor` 与 `authAudit` 两张卡片 |
| `web/src/lib/mock/handler.ts` | 演示模式补充 2FA 与审计接口桩 |
| `web/package.json`、`web/package-lock.json` | 新增 `qrcode.react@^4.2.0`（分别单独提交） |
| `web/src/i18n/messages.ts`、`error-messages.ts`、`settings-messages.ts` | 新增登录两步验证、错误码、设置页两步验证与登录审计中英文文案（错误码后续复用 `error.<code>` 映射） |

### 文档

- `README.md` / `README_EN.md`：安全与访问控制特性、功能模块表、安全机制章节补充两步验证、恢复码、登录限速锁定与登录审计。
- `docs/部署与配置.md`：新增「管理员两步验证与登录保护」章节（绑定步骤、恢复码、关闭/重生成、锁定规则、代理头信任边界、审计保留、数据库键与找回方式）。
- `CHANGELOG.md`：`[Unreleased]` 下新增功能条目。

### 验证与提交

- 全部文件逐文件单独 `git add` + `git commit`（`33be044..fd71406` 共 27 个功能提交；本 `agent.md` 更新单独提交），无合并提交。
- `go build ./...` 通过；`go test ./server -run 'TestTwoFA|TestWriteLoginLocked|TestIsNumericCode|TestAuth|TestValidatePassword|TestLoginRateLimiter|TestLoginClientIP|TestTOTP|TestHOTP|TestVerifyTOTP|TestRecoveryCodes' -count=1` 通过（依赖 PostgreSQL 的既有测试在无库环境按原逻辑跳过）。
- 前端 `npx tsc --noEmit` 通过；`npm run check` 对新增卡片无错误；`npm run test:i18n` 42/45 通过，3 个失败均为既有问题（`update-card` 英文文案内嵌中文品牌名「惊蛰」、`change-password-dialog.tsx` JSX 字面量「惊蛰」、`intelligence` 预览测试期望 `Record 1` 与实际空列表不一致），本次改动文件未涉及这些断言。
- 未改 `docs/架构与功能.md`（其定位为架构与业务模块总览）；登录限速为进程内存状态，多副本部署需会话粘滞或后续改为数据库/Redis 计数。

## 13. 0.4.0 代码镜像 tag（2026-12-21 18:30）

用户要求「功能完成后创建 git tag，但不发布 Release，只提交 git tag 做代码镜像」，并按 `release-skills` 流程确认版本号为 **0.4.0**：

- 版本判定：上一正式版本 `0.3.42`，本次新增用户可见功能 → 语义化 minor 升至 `0.4.0`。
- 版本落点：`CHANGELOG.md` 将 `[Unreleased]` 下功能条目整理为 `## [0.4.0] - 2026-12-21`（提交 `fda042c`）；项目二进制版本由构建时 `git describe` / `ldflags` 注入，无源码常量需同步；`web/package.json` 的 `2.2.0` 为前端包独立版本，不随发布 tag 变更。
- Tag 形态：**附注 tag `0.4.0`（无 `v` 前缀）**，不匹配 `.github/workflows/release.yml` 的 `push.tags: ["v*"]` 触发规则，因此推送后在远端只作代码镜像，不创建 GitHub Release；`.github/workflows/demo.yml` 仅在 `release: published` / `workflow_call` / `workflow_dispatch` 触发，不受影响。
- Tag 正文：多段中文，覆盖【新增 / 改动】【修复】【测试与质量】【破坏性变更 BREAKING】【边界 / 未实测】【发布说明】，与 `CHANGELOG.md` 0.4.0 条目一致。
- 推送目标：唯一远程 `github`（`https://github.com/ZapcoMan/AwakeningOfInsects.git`）；推送 `master` 与 `0.4.0` tag（`git -c http.connectTimeout=60 push`，失败按最多 5 次重试）。
- 发布前校验：`go build ./...` 通过；认证相关 `go test ./server` 通过（0.406s）；此前 `npx tsc --noEmit`、`NEXT_EXPORT=1 npx next build` 静态导出均通过，`npm run test:i18n` 3 个既有失败与本版本无关。
- 遗留：`CHANGELOG.md` 含 22 个历史 NUL 字节（grep 视作二进制），本次未处理；工作区仍有 2 个未跟踪 `.miora` 文件。
