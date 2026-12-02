<p align="center">
  <img src="assets/icon.png" width="128" height="128" alt="Agent Kanban Win 图标">
</p>

<h1 align="center">Agent Kanban Win</h1>

<p align="center">
  <b>看板类的项目级 todolist —— 让 coding agent 替你执行每一张卡片。</b><br>
  <a href="https://github.com/luxuia/agent-kanban-win/releases/latest">下载</a> ·
  <a href="#快速开始">快速开始</a> ·
  <a href="#理念">理念</a>
</p>

<p align="center">
  <a href="https://github.com/luxuia/agent-kanban-win/releases/latest"><img src="https://img.shields.io/github/v/release/luxuia/agent-kanban-win?label=%E4%B8%8B%E8%BD%BD&logo=windows&color=c8f169" alt="最新版本"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/luxuia/agent-kanban-win?color=blue" alt="MIT License"></a>
</p>

## 理念

**一个看板类的、项目级别的 todolist。**

- 它是一份 **todo**：每件事都是一张卡片，写清楚要做什么、交给谁、做到哪一步。
- 它是一块 **看板**：`To Do → Running → Review → Done`，进度不用问，看一眼就知道。
- 它是 **项目级** 的：待办属于仓库，不属于某个聊天窗口。每张卡片在自己的 git worktree 和 `kanban/<id>-<title>` 分支上运行，agent 碰不到你的工作区，也碰不到彼此。

卡片的执行者是你本机已经装好并登录的 coding agent CLI。看板不造轮子：不接 API key、不要账号、不起服务，只负责派活、盯着、审查、合并。所有数据都留在你自己的电脑上。

> 本项目从 `lzhgus/agent-kanban` 的 Windows 移植起步，现作为独立项目按自己的方向演进。

## 它能做什么

- **派活**：写一张卡片，选 agent 和目录，点 Add & Run。agent 在独立分支上开工，每一轮自动 commit。
- **续聊**：任务就是会话。回复它就能追加需求，agent 从上次停下的地方接着做。
- **插话**：任务运行中也能直接输入，Claude Code / Grok Build / Pi 会在下一轮读到。
- **先计划再动手**：勾选 Plan first，agent 先给只读方案，你确认后才改代码。
- **互相审查**：让另一个 agent 审计划或改动，循环直到通过或轮数用尽；最终决定权在你。
- **agent 协作**：内置 MCP 服务让 agent 派子任务、发消息、向你提问、回报状态。
- **合并与 PR**：看 diff、单处 Revert、Merge，或用 `gh` 直接开 PR。
- **定时与自动领取**：设置 Repeat 让任务按点跑；打开 Auto，空闲 agent 自动领取 To Do。
- **用量可见**：按任务、按 agent 看 token 和费用，看套餐额度与重置时间。

## 快速开始

### 下载

从 [Releases](https://github.com/luxuia/agent-kanban-win/releases/latest) 下载最新的 `agent-kanban-win-<版本>.zip`，解压后双击 `Agent Kanban.exe` 即可。主分支每次推送都会自动生成一个新的 release（滚动 `latest`）。

你仍需要 git，以及至少一个支持的 agent CLI（已安装并登录）。

### 从源码构建

需要 Windows 10+、[Go](https://go.dev/dl/) 1.27.3+、git。

```powershell
git clone https://github.com/luxuia/agent-kanban-win.git
cd agent-kanban-win
go build -o agent-kanban-win.exe .
```

带图标和 manifest 的正式打包：

```powershell
go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64 -skip-installer -skip-notarize -skip-dmg
```

产物在 `build/windows-amd64/Agent Kanban.exe`。

## 任务状态

```
To Do ─▶ Running ─▶ Review ─▶ Done
To Do ─▶ Running(plan) ─▶ Confirm ─▶ Running ─▶ Review ─▶ Done   开启 Plan first 时
```

- **To Do**：已创建，等待开始（Auto 模式下等待空闲 agent）。
- **Running**：agent 正在工作；位置满了则 **Queued**。
- **Confirm**：计划或 agent 的提问在等你处理。
- **Review**：这一轮结束，可以回复、审查、合并或转交。
- **Done**：完成。

## 支持的 agent

| Agent | 执行任务 | 看板工具 (MCP) |
|---|---|---|
| Claude Code | ✅ | ✅ |
| GitHub Copilot CLI | 🧪 | 🧪 |
| Antigravity CLI (`agy`) | 🧪 | — |
| Grok Build (`grok`) | ✅ | ✅ |
| Pi (`pi`) | ✅ | ✅ |
| Kimi Code (`kimi`) | ✅ | ✅ |
| OpenCode (`opencode`) | ✅ | ✅ |
| Qoder CLI (`qodercli --acp`) | 🧪 | 🧪 |
| WorkBuddy Code (`codebuddy --acp`) | 🧪 | 🧪 |
| Codex | 只读查看 | — |

✅ 已验证 · 🧪 已实现，测试中

## Windows 移植

进程树终止改用 `taskkill /T`，文件复制用纯 Go 实现，Git Bash 自动发现，`open` 改为跨平台调用。macOS / Linux 路径仍保留原有逻辑。

## 开发

```powershell
go test ./...
go vet ./...
```

## 许可证

[MIT](LICENSE)
