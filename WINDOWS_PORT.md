# Agent Kanban — Windows 移植记录

上游：`lzhgus/agent-kanban` v0.1.4（MIT）。上游声明 "Windows is not supported yet"，但代码无 cgo、无平台专属文件，只有少量 Unix 硬编码。本目录已完成移植并成功构建。

## 产物

| 产物 | 大小 | 说明 |
|---|---|---|
| `agent-kanban-win.exe` | ~21 MB | `go build` 直出，开发用 |
| `agent-kanban-main/build/windows-amd64/Agent Kanban.exe` | ~14 MB | MyGo 正式打包：无控制台窗口、带图标/manifest |

两个 exe 都通过了启动冒烟测试（进程持续存活，GUI 正常）。

## 改动清单

| 文件 | 改动 |
|---|---|
| `agents.go` | 移除内置的 `command()`（依赖 `Setpgid` / `syscall.Kill`），拆到平台文件 |
| `command_unix.go`（新增） | `//go:build !windows`，保留上游进程组逻辑 |
| `command_windows.go`（新增） | `//go:build windows`，用 `taskkill /T /F /PID` 结束整棵进程树 |
| `portable.go`（新增） | `copyTree()` 替代 `cp -R`；`posixShell()` 查找 Git Bash；`posixEnv()` 把 Git 的 `usr/bin` 前置到 PATH；`openURL()` 跨平台开链接 |
| `main.go` | `useShellPath()` 在 Windows 直接返回（GUI 程序从注册表继承 PATH）；`open <url>` → `openURL()` |
| `workspace.go` | 文件复制/setup 脚本/`open -a` 全部走跨平台helper |
| `build-windows.ps1`（新增） | 构建脚本（Go 工具链在 `tools/go`） |

macOS / Linux 行为保持不变（Unix 平台文件保留原逻辑）。

## 重建

```powershell
$env:PATH = "G:\Project\vibe-job\tools\go\bin;$env:PATH"
.\build-windows.ps1

# 正式打包（需要跳过 macOS 公证配置）：
Set-Location agent-kanban-main
go run github.com/egoist/mygo/cmd/mygo@v0.7.4 build -platform windows/amd64 -skip-installer -skip-notarize -skip-dmg
```

## OpenCode 2.x 兼容修复

上游写死 `opencode acp --pure`，而 OpenCode 2 已移除该 flag，表现为：
`✗ initialize: opencode exited: Unrecognized flag: --pure in command opencode acp`

`opencode.go` 改为自动降级：首次带 `--pure` 启动，若 CLI 报该 flag 不识别，则记住"这是 2.x"，用纯 `acp` 重试同一回合；同时在 2.x 下不再重定向 `XDG_DATA_HOME`（2.x 登录态在数据库里，重定向会导致掉登录）。已用本机 OpenCode v2.4.2 端到端验证（回复 `OK`，token 统计正常）。日志里会出现一次 `OpenCode 2: retrying without --pure`，属正常。

新 exe：`build/windows-amd64-v2/windows-amd64/Agent Kanban.exe`（旧的 `build/windows-amd64/` 被正在运行的实例占用，未覆盖）。

## Qoder CLI / WorkBuddy (2026-12-02)

新增两个走 ACP 的 Agent（`acp.go` 的通用驱动），本机真实 CLI 已验证 ACP 握手：
`qodercli --acp`、`codebuddy --acp` 均返回 `protocolVersion: 1` 并能 `session/new`。

| 内部名 | 可执行文件 | 启动参数 | 说明 |
|---|---|---|---|
| `qodercli` | `qodercli` | `--acp` | 沿用用户登录或 `QODER_PERSONAL_ACCESS_TOKEN`；若构建只认子命令，报错后自动改用 `acp` 重试 |
| `workbuddy` | `codebuddy` | `--acp` | 沿用 `~/.codebuddy` 登录态；权限请求自动放行 |

- 注册点：`agents.go`（drivers / agentNames）、`autopick.go`（agentBins）、`view.go`（配色）。
- `fakecli_test.go` 的假 CLI 现在会在 Windows 上生成 `.cmd` 包装器，ACP 类测试可用
  `-fake=<name>` 传参（`set` 环境变量在 `cmd /c` 下不可靠）；`TestQodercli*`、
  `TestWorkbuddy` 已通过。真实握手用 `AGENT_KANBAN_LIVE=1 go test -run TestLiveACP -v` 复现。

## PTY 化驱动（2026-12-03，进行中）

参考 mini-term 的设计，驱动层已切到「每个任务一条常驻 PTY」：

- `pty/` 复制自 MyGo 的 MIT `internal/pty`（Windows ConPTY、Unix ptmx），`sessionconn.go` 的 `tapConn` 实现 `Options.Conn` 并把双向字节旁路给感知层；`session.go` 的 `TaskSession` 持有 PTY 与 `terminal.Terminal`，终端页显示的就是这条 PTY，board 的回复经 `Write()` 写进去。
- `agentspec.go` 是集中式 CLI 能力表（启动/恢复命令、hook 风格、transcript 路径）；`hookserver.go` 是本地 `POST /hook` 接收端（本 exe 的 `--hook` 模式转发），**注册 hook 需显式调用 `installHooks`，默认不改用户配置**；`transcript.go` 解析会话正文；`perception.go` 按 hook > transcript > 屏幕的优先级推断状态。
- `main.go` 的 `turn()` 默认走 PTY（`drivePTY`），旧 driver 保留；`AGENT_KANBAN_LEGACY_DRIVERS=1` 可回退到管道驱动，测试用此开关保持原有 fake CLI 套件。
- `--hook` 转发：CLI hook 调 `本程序 --hook`，从 stdin 读 JSON 发到 loopback 服务器，永远 exit 0。
- `opencode_session.go`：OpenCode 的会话放在 SQLite 里，这里不引入 SQLite 依赖，改调它自己的 `session list --format json` / `session export <id>` 取会话 ID 与正文；Turn 结束后把 ID 存进 `Task.SessionRef`，Terminal 用 `opencode --session {id}` 恢复同一会话，活动数据也来自该会话。老任务没有 ID 时按目录取最新会话恢复。
- `command_windows.go`：所有无头子进程（额度探测、旧驱动、`taskkill`）设置 `CREATE_NO_WINDOW` + `HideWindow`，不会闪出黑色控制台窗口。
- `watchSessions` + `perception.setEventSink`：每秒同步一次已打开的会话，手动在 Terminal 里输入产生的新消息也会镜像到活动的 `task.Log`（不依赖回合运行）。
- `importsessions.go`：新建任务表单可搜索/导入各 CLI 历史会话。来源包括观察器的外部会话、各 AgentSpec 的 JSONL transcript、OpenCode 的 `session list`、Qoder 的会话目录；导入后生成 `InPlace` 的 Review 任务，`SessionRef` 指向原会话，回复即续接。
- transcript 解析兼容数字时间戳（CodeBuddy / Qoder 用毫秒 epoch）和 `input_text` 内容块；`qoder_session.go` 从 `~/.qoder/logs/sessions/<slug>/<uuid>/` 发现会话 ID 并用 `qodercli -r` 恢复，活动从 hook 日志镜像。
- 启动 PTY 前用 `LookPath` 检查 CLI，缺失时明确报"<cli> not found on PATH"；导入列表过滤掉本机没装 CLI 的会话。
- `mergeWindowsPath()` 启动时合并注册表 HKCU/HKLM 的 PATH 与常见安装目录（`~/.qoder/bin/qodercli`、`~/.qoder/entry`、`~/.qoder-cn/bin/qoderclicn`、`~/.local/bin`）：GUI 从启动器继承的 PATH 可能是旧的，cmd 里能开但程序里找不到 CLI 就是这个问题。
- 会话记录里的工作目录若已被删除（测试临时目录），Qoder 导入不再采用；`takeOver` 和 `newBoard` 会把失效目录回退到当前项目/上次目录/home，并写日志说明。
- `waitForPrompt` 除了 `>` / `❯` 等裸提示符，还识别 Qoder 的 `Type your message or @path/to/file` 和 OpenCode 的 `Ask anything...`；TUI 把空格画成 `─` 时会先归一化。

**尚未完成（下一轮）**：hook 注册的 UI 开关与 Pi 的 TS 扩展（OpenCode 已改用 CLI session 导出，无需 TS 扩展）；MCP 服务器只通过 `AGENT_KANBAN_MCP_URL` 环境变量传给 CLI，尚未自动写进各家配置；撤销回合的会话侧回退、启动/重启时的会话恢复、review 循环的独立 PTY 尚未逐一验证。真实 CLI 冒烟中 codebuddy 的 PTY 回合已跑通到模型调用（本机账号遇 429 频率限制），claude 的本机 `settings.json` 有既存的非法 hook 键导致启动失败，与本次改动无关。

## 已知限制

1. `TestPrepare` 依赖本机 Git Bash 才能跑 setup.sh；脚本会依次尝试 PATH 里的 `sh`、`C:\Program Files\Git\usr\bin\sh.exe`、`Git\bin\bash.exe`。
2. 上游多数测试在 Windows 上失败是**测试脚手架问题**：假 CLI 是无扩展名的 `#!/bin/sh` 脚本，Windows 的 `exec.LookPath` 找不到；断言里硬编码了 `/` 路径分隔符；部分测试会调用真实 CLI 且版本不匹配；`TestPublish` 需要 `gh`。这些不是应用逻辑 bug。
3. 托盘图标用了 `IconIsTemplate: true`（macOS 模板图标语义），Windows 上外观可能异常但不影响功能。
4. `mygo.json` 仍带 `macos.notarize` 配置，Windows 打包必须加 `-skip-notarize -skip-dmg`。
5. 真实 Agent CLI（Claude Code / Codex / OpenCode 等）在 Windows 上的表现未做端到端验证——需要装有对应 CLI 并登录。
