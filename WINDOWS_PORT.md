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
| `i18n.go` / `i18n_test.go`（新增） | 中文/英文 UI：系统语言为中文（或 Windows 系统区域为 zh-CN）时显示中文，否则英文；`MYGO_LOCALE` 可强制覆盖 |
| `locale_windows.go` / `locale_other.go`（新增） | 平台语言兜底检测 |
| `view.go` | 约 150 处 UI 文案接入 `T()`；侧栏 AGENTS 默认隐藏 token 数为 0 的 CLI（可点「显示全部」切换）；Windows 上隐藏系统标题栏按钮，在左上角自绘红/黄/绿三个按钮调用 Minimize/ToggleMaximize/Close，避免与任务面板的关闭按钮重叠 |
| `main.go` | `App.SetLanguages("en", "zh-Hans")`；窗口设置 `HideWindowButtons`（仅 Windows）；board 持有 window 引用 |
| `project.go` / `project_view.go`（新增） | 侧栏从 CLI 列表改为项目列表：可滚动、可拖入文件夹建项目、每个项目配置上下文和主目录；新建任务时可附上项目上下文 |
| `taskterminal.go`（新增） | 任务详情新增 Terminal 标签页，用 MyGo 终端插件（Windows ConPTY）内嵌 CLI；有会话 ID 时优先带恢复参数 |
| `locale_windows.go` / `locale_other.go` | 平台语言兜底检测（见多语言与界面） |

macOS / Linux 行为保持不变（Unix 平台文件保留原逻辑）。

## 构建

需要 Go 1.27.3+。

```powershell
.\build-windows.ps1

# 正式打包（macOS 公证配置在 Windows 上要跳过）：
go run github.com/egoist/mygo/cmd/mygo@v0.7.4 build -platform windows/amd64 -skip-installer -skip-notarize -skip-dmg
```

内嵌终端需要 Ghostty VT 原生库（`ghostty-vt.dll`）。MyGo 打包时会下载；若 `github.com` 不可达，可先用 GitHub API 下载该资产，再用 `MYGO_GHOSTTY_VT=<本地 dll 路径>` 指向它，打包结果会把 DLL 复制到 exe 旁边。

## 多语言与界面

- `App.SetLanguages("en", "zh-Hans")` 让 MyGo 能把系统语言解析成 `App.Locale()`；`T()` 在中文时返回译文，其余情况返回英文。
- Windows 上除 UI 语言外，`GetUserDefaultUILanguage` / `GetSystemDefaultLCID` 任一为中文也视为中文；`MYGO_LOCALE=zh-Hans|en` 可强制指定。
- 侧栏 AGENTS 默认只显示有 token 消耗的 CLI；点标题右侧的眼睛图标可切换「显示全部 / 隐藏零消耗」。
- Windows 隐藏原生最小化/最大化/关闭按钮，改在窗口左上角绘制 macOS 风格三个按钮（`×` 关闭 / `−` 最小化 / `□` 最大化），任务面板自己的关闭按钮不再与系统按钮重叠。
- 侧栏按项目分组：可上下滚动；拖文件夹进列表即新建项目；选中项目后可改名称、主目录和上下文；新建任务的下拉框可选择附上哪个项目的上下文（同时采用该项目主目录），上下文写入任务的 `Context` 字段。
- 任务面板的 Terminal 按钮打开内嵌终端，直接用该任务的 CLI（有会话 ID 时尝试 `--resume` / `resume`），不再调用外部终端 App。
- 新建任务表单不再选择目录：工作目录和上下文都继承自所选项目（下拉框选 `None` 时用上次目录）。快速添加卡片同样只读显示继承的目录。
- 项目配置面板默认隐藏：单击项目只选中，双击项目才展开编辑；点「保存」后自动收起。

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
