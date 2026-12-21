# AGENT.md — 惊蛰（Jingzhe）项目交接与变更记录

> 本文档面向后续接手 / 协助本项目的 Agent，记录 2026-12-21 这一轮「二次开发归属声明 → 整体更名惊蛰 → 替换 logo → 根目录重命名」的全部修改、尝试与当前状态。更细的日常记录见 `.workbuddy/memory/2026-12-21.md` 与 `.workbuddy/memory/MEMORY.md`。

## 1. 项目身份

| 项 | 值 |
| --- | --- |
| 展示名 | **惊蛰**（惊蛰无声，于无声处听惊雷） |
| 英文短名 | `Jingzhe`（展示）/ `jingzhe`（代码、命令、路径、环境变量） |
| 上游来源 | 基于 <https://github.com/RuoJi6/ARTEX.git> 二次开发；上游 `RuoJi6/ARTEX` 源自 `Autumn-27/ARTEX`（ChainReactors 维护） |
| 许可 | **AGPL-3.0**（见 `LICENSE`）。不得删除 `LICENSE` 及上游归属；对网络提供服务须提供修改后的完整对应源码；修改记录见 `NOTICE.md` |
| 当前根目录 | `E:\Goland\GolandProjects\AwakeningOfInsects`（2026-12-21 10:00 由 `ARTEX` 改名完成，见 §4；旧路径 `ARTEX` 仅剩空目录待删） |
| Git | 已删除上游历史，独立仓库；本机 `main/master` 共 692 个提交，均自 2026-12-21 起 |

### 必须保留、不得再改的上游归属

以下文件中的上游链接与归属声明是 AGPL-3.0 合规要求，更名与替换时都**不能**动：

- `LICENSE`
- `NOTICE.md`
- `README.md`：「二次开发声明」与「开源协议」章节中的上游链接
- `README_EN.md`：对应的英文声明

全仓库此刻仅这些文件仍出现 `ARTEX` 字样（作为上游名称引用），属于预期状态。

## 2. 已完成的修改（按时间顺序）

### 2.1 归属声明与说明文档

| 文件 | 修改 |
| --- | --- |
| `NOTICE.md`（新建） | 双语二次开发与上游归属声明：上游来源、AGPL-3.0 第 5 条修改说明、更名记录、分发注意 |
| `README.md` | 标题下加「二次开发声明」；「开源协议」章节重写：基于 `RuoJi6/ARTEX.git` 二次开发、已移除上游历史、保留原始版权与 AGPL-3.0；移除上游商业邮箱（不代表 ChainReactors 背书） |
| `README_EN.md` | 同步英文 Derived-work notice 与 License 章节 |

### 2.2 整体更名（ARTEX → 惊蛰 / jingzhe）

先新增参数化脚本 `scripts/rename-project.mjs`（默认 dry-run，保护归属行）并在临时副本上验证；定名「惊蛰」后执行，随后删除该一次性脚本。

| 层面 | 旧 | 新 |
| --- | --- | --- |
| 展示名（界面、登录页、浏览器标题/描述、版权、提示词、报错与日志、文档） | `ARTEX` / `Artex` / `Jingzhe` | **惊蛰** |
| 默认登录用户名（前后端、JWT `sub`、登录页预填） | `Jingzhe` | **惊蛰** |
| Go 模块路径（全部 import） | `github.com/Autumn-27/artex`（及占位 `github.com/your-org/jingzhe`） | `github.com/jingzhe/jingzhe` |
| 仓库 / 镜像 / 自更新仓库 | `Autumn-27/artex` / `ruoji6/artex*` / `your-org/jingzhe` | `jingzhe/jingzhe`、`jingzhe/jingzhe-gateway`、`jingzhe/jingzhe-sandbox`；`selfupdate` 的 `Repo = "jingzhe/jingzhe"` |
| 环境变量前缀 | `ARTEX_` | `JINGZHE_` |
| Cookie / 本地存储键 / 路径 | `artex_*` | `jingzhe_*` |
| 可执行名与目录 | `cmd/artex`、`cmd/artex-gateway`、`scripts/artex-sandbox-firewall.sh` | `cmd/jingzhe`、`cmd/jingzhe-gateway`、`scripts/jingzhe-sandbox-firewall.sh` |
| 技术请求头（保留 ASCII） | `X-Artex-*` 等 | `X-Jingzhe-Auth`、`X-Jingzhe-Error-Code`、`X-Jingzhe-Gateway-Token`、`X-Jingzhe-Docker-Token` 等 |
| GitHub Actions 变量 | `ARTEX_DOCKER_IMAGE` | `JINGZHE_DOCKER_IMAGE`（需在仓库 Settings 重新配置） |

说明：

- 占位符 `your-org` 已全部替换为 `jingzhe`（0 处残留）。
- `scripts/rename-project.mjs` 已 `git rm` 删除（脚本内含旧项目名，迁移已完成）。
- 前端 `app-config.ts`：`name: "惊蛰"`、`title: "惊蛰 — 自主渗透测试控制台"`、`description` 加「惊蛰无声，于无声处听惊雷」、`copyright: © <year>, 惊蛰.`。

### 2.3 新 Logo

设计含义：留白圆环 + 缺口处金色雷点（于无声处听惊雷）、居中金色春雷、两侧初醒靛紫双翼；登录页 `brightness-0 invert` 后为白色剪影，侧边栏 40px 与登录页 160px 均已检查清晰。用无头 Chrome 渲染 SVG 出图。

| 文件 | 内容 |
| --- | --- |
| `web/public/logo.svg` | 矢量完整字标（图标 + 「惊蛰」宋体字标，透明底） |
| `web/public/logo.png` | 1024×1024 透明图标主标（侧边栏 / 登录页） |
| `web/src/app/icon.png` | 512×512 应用图标 |
| `web/src/app/favicon.ico` | 16/32/48/64/256 多尺寸 ICO |

### 2.4 提交统计（共 692 个提交）

| 提交信息前缀 | 数量 | 说明 |
| --- | --- | --- |
| `refactor(rename)` | 363 | 批量更名：353 个内容修改 + 10 个 `cmd/` 与脚本改名，**每文件单独一次提交** |
| `refactor(brand)` | 318 | 82 个显示名改「惊蛰」 + 236 个 `your-org` 改 `jingzhe`，每文件一次提交 |
| `feat(logo)` | 4 | 4 个 logo 文件各一次提交 |
| `fix(brand)` | 1 | `app-config.ts` 版权行去重 |
| `docs(project)` | 1 | `NOTICE.md` |
| `docs(readme)` / `docs(readme-en)` | 各 1 | 两份 README |
| `feat(scripts)` | 1 | 更名脚本（已删除） |
| `chore(rename)` | 1 | 删除更名脚本 |
| `项目初始化` | 1 | 本轮起点基线 `1c4c206` |

**约定：本用户要求「每修改一个文件提交一次」**，后续改文件继续按单文件单提交，提交信息用 `type(scope): <路径> <说明>`。

### 2.5 验证结果

- `go build ./...`：通过。
- `go test ./guard ./intercept ./traffic ./internal/netguard`：
  - `traffic` 中 SSRF / 黑名单相关测试通过；
  - `intercept` 有 2 个路径映射用例失败（Windows 路径分隔符既有问题，与更名无关）；
  - `traffic` 的 netstack RST 相关用例在当前环境不稳定（重跑仍偶发失败）；
  - `internal/toolguard/kill_tree_test.go` 使用 `syscall.Kill`，在 Windows 下 `go vet` / 测试编译失败（既有问题）。
- 前端 `web/node_modules` 未安装，未执行 `next build` / 前端测试；`screenshots/` 中旧品牌截图未更新。

## 3. 当前工作区状态

- 工作区 692 个提交均在 HEAD，`git status` 仅 2 个**未跟踪**文件（不是本轮改动产生的，未处理）：
  - `web/public/logo.miora`
  - `扫描当前项目.miora`
- 待处理占位：仓库 / 镜像路径 `jingzhe/jingzhe` 是暂定值；若用户真实 GitHub 组织/仓库名不同，需要再全局替换并逐文件提交。
- 若曾部署过旧版本：默认登录用户名已由 `Jingzhe` 变为 `惊蛰`，旧用户名不再可用，可用 `reset-password.sh` 重置。
- 根目录仍未改名，详见下节。

## 4. 根目录重命名 `ARTEX` → `AwakeningOfInsects`：结果与全部尝试

**最终结果：2026-12-21 10:00 用户已在外部把目录成功改名为 `E:\Goland\GolandProjects\AwakeningOfInsects`**（惊蛰的英文全称，并非此前草拟的 `Jingzhe`）。改名后核验：`go build ./...` 通过、git 正常（693 个提交）、工作区仅 2 个未跟踪 `.miora` 文件。旧路径 `E:\Goland\GolandProjects\ARTEX` 被工作区恢复创建为空目录，可直接删除。

**遗留不一致**：代码内短名仍为 `jingzhe`（Go 模块 `github.com/jingzhe/jingzhe`、命令 `jingzhe` / `jingzhe-gateway`、环境变量 `JINGZHE_`、镜像与自更新仓库 `jingzhe/*`，342 个文件），与目录名 `AwakeningOfInsects` 不同。是否将代码短名同步改为 `awakeningofinsects`（或缩写）待用户决定。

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
- [ ] 决定代码内短名是否从 `jingzhe` 同步改为 `awakeningofinsects`（模块路径、命令、环境变量前缀、镜像/仓库路径），若改则逐文件提交
- [ ] 删除遗留的空目录 `E:\Goland\GolandProjects\ARTEX`
- [ ] 确认 GitHub 组织/仓库名是否为 `jingzhe/jingzhe`，不是则全局替换（逐文件提交）
- [ ] GitHub Actions 仓库变量配置 `JINGZHE_DOCKER_IMAGE`
- [ ] 安装 `web/node_modules` 后跑 `next build`，更新 `screenshots/` 中的界面截图
- [ ] 修复既有测试问题：`internal/toolguard/kill_tree_test.go` 加 `//go:build unix`；`intercept` 2 个 Windows 路径用例；`traffic` netstack RST 偶发失败
- [ ] 已部署环境需注意默认登录用户名变更为「惊蛰」
