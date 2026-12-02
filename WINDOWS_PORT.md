# Agent Kanban — Windows 移植记录

上游：`lzhgus/agent-kanban` v0.1.4（MIT）。上游声明 "Windows is not supported yet"，但代码无 cgo、无平台专属文件，只有少量 Unix 硬编码。本仓库已完成移植并成功构建 Windows 版本。

## 产物

| 产物 | 说明 |
|---|---|
| `agent-kanban.exe`（`go build` 直出） | 开发用，约 21 MB |
| `build/windows-amd64/Agent Kanban.exe` | MyGo 正式打包：无控制台窗口、带图标/manifest，约 14 MB |

## 改动清单

| 文件 | 改动 |
|---|---|
| `agents.go` | 移除内置的 `command()`（依赖 `Setpgid` / `syscall.Kill`），拆到平台文件 |
| `command_unix.go`（新增） | `//go:build !windows`，保留上游进程组逻辑 |
| `command_windows.go`（新增） | `//go:build windows`，用 `taskkill /T /F /PID` 结束整棵进程树 |
| `portable.go`（新增） | `copyTree()` 替代 `cp -R`；`posixShell()` 查找 Git Bash；`posixEnv()` 把 Git 的 `usr/bin` 前置到 PATH；`openURL()` 跨平台开链接 |
| `main.go` | `useShellPath()` 在 Windows 直接返回（GUI 程序从注册表继承 PATH）；`open <url>` → `openURL()` |
| `workspace.go` | 文件复制/setup 脚本/`open -a` 全部走跨平台 helper |
| `opencode.go` | OpenCode 2 兼容：`--pure` 不被识别时自动改用 `acp` 重试，并且不为 2.x 重定向 `XDG_DATA_HOME`（登录态在数据库中） |
| `opencode_live_test.go`（新增） | 可选的真实 CLI 验证，设 `AGENT_KANBAN_LIVE_OPENCODE=1` 才运行 |

macOS / Linux 行为保持不变（Unix 平台文件保留原逻辑）。

## 构建

需要 Go 1.27.3+。

```powershell
.\build-windows.ps1

# 正式打包（macOS 公证配置在 Windows 上要跳过）：
go run github.com/egoist/mygo/cmd/mygo@v0.7.4 build -platform windows/amd64 -skip-installer -skip-notarize -skip-dmg
```

## OpenCode 2.x 兼容

上游写死 `opencode acp --pure`，而 OpenCode 2 已移除该 flag，表现为：
`✗ initialize: opencode exited: Unrecognized flag: --pure in command opencode acp`

首次按 1.x 启动，若报错提到 `--pure`，则记住这是 2.x，用纯 `acp` 重试同一回合。日志里会出现一次 `OpenCode 2: retrying without --pure`，属正常。已用 OpenCode v2.4.2 端到端验证。

## 已知限制

1. `setup.sh` 依赖 Git for Windows 自带的 `sh.exe`/`bash.exe`；脚本会依次查找 PATH、`C:\Program Files\Git\usr\bin\sh.exe` 等位置。
2. 上游多数测试在 Windows 上失败是**测试脚手架问题**：假 CLI 是无扩展名的 `#!/bin/sh` 脚本，Windows 的 `exec.LookPath` 找不到；断言里硬编码了 `/` 路径分隔符；部分测试会调用真实 CLI 且版本不匹配；`TestPublish` 需要 `gh`。
3. 托盘图标用了 `IconIsTemplate: true`（macOS 模板图标语义），Windows 上外观可能异常但不影响功能。
4. `mygo.json` 仍带 `macos.notarize` 配置，Windows 打包必须加 `-skip-notarize -skip-dmg`。
5. 真实 Agent CLI 在 Windows 上的表现需要用户自行登录验证。
