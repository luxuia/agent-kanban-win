package main

// UI strings. The app is written in English; when the system language is
// Chinese, T returns the Chinese text instead. Everything else stays in
// English. MyGo resolves the system languages into App.Locale() after we
// declare "en" and "zh-Hans" with App.SetLanguages in main.

import (
	"os"
	"strings"

	"github.com/egoist/mygo"
)

func chineseLocale() bool {
	if override := os.Getenv("MYGO_LOCALE"); override != "" {
		// An explicit override wins, in both directions.
		return strings.HasPrefix(strings.ToLower(strings.ReplaceAll(override, "-", "_")), "zh")
	}
	loc := strings.ToLower(strings.ReplaceAll(mygo.App.Locale(), "-", "_"))
	if strings.HasPrefix(loc, "zh") {
		return true
	}
	return systemLocaleChinese()
}

// T translates a UI string when the system language is Chinese.
func T(s string) string {
	if !chineseLocale() {
		return s
	}
	if zh, ok := zhText[s]; ok {
		return zh
	}
	return s
}

var zhText = map[string]string{
	"Agent Kanban": "Agent Kanban",
	"New task":     "新建任务",
	"AGENTS":       "代理",
	"All agents":   "全部代理",
	"Watching Claude Code, Codex, Antigravity & Grok": "正在监视 Claude Code、Codex、Antigravity 与 Grok",
	"Outside sessions idle 2 h move to Done.":         "外部会话闲置 2 小时后移入「完成」。",
	"SCHEDULES":                           "定时任务",
	"Next ":                               "下次 ",
	"Run now":                             "立即运行",
	"Delete schedule":                     "删除定时任务",
	"Delete the schedule; its tasks stay": "删除定时任务，任务本身保留",
	"Next waiting for you":                "下一个待你处理",
	"%d waiting for you":                  "%d 个待你处理",
	"Copy the command":                    "复制命令",
	"Copied: paste it in a terminal":      "已复制：粘贴到终端",
	"Use the board from your terminal":    "在终端中使用看板",
	"Use from your terminal":              "从终端使用",
	"Agents at once":                      "同时运行的代理数",
	"as of ":                              "截至 ",
	" ago":                                " 前",
	"%d running":                          "%d 个运行中",
	" · %d queued":                        " · %d 个排队",
	" · %d need you":                      " · %d 个需要你",
	"Describe the task. The agent works in the folder below.": "描述任务。代理将在下方文件夹中工作。",
	"Prompt":            "提示词",
	"Agent":             "代理",
	"Model (default)":   "模型（默认）",
	"Model":             "模型",
	"Choose folder":     "选择文件夹",
	"Working directory": "工作目录",
	"Title (optional)":  "标题（可选）",
	"Title":             "标题",
	"Repeat":            "重复",
	"Run it on a timetable: each run is a new task": "按计划运行：每次运行生成一个新任务",
	"At": "时间",
	"The time it runs, 24-hour; every hour runs at its minute": "运行时间，24 小时制；每小时在该分钟运行",
	"Plan first": "先规划",
	"The agent writes a plan, without changing files, and waits for you to confirm it": "代理先写计划，不改文件，等你确认",
	"Lead": "主导",
	"The agent leads: it splits the work into subtasks for other agents, waits for them and merges their branches": "代理主导：把工作拆给其他代理，等待并合并其分支",
	"Cancel":                     "取消",
	"Schedule":                   "定时",
	"Add":                        "添加",
	"Add & Run":                  "添加并运行",
	"Nothing here":               "暂无内容",
	"Double-click to add a task": "双击添加任务",
	"Add a task":                 "添加任务",
	"Add a task (or double-click the column)": "添加任务（或双击该列）",
	"Auto":                               "自动",
	"Auto pickup":                        "自动领取",
	"What should an agent do?":           "代理要做什么？",
	"Folder":                             "文件夹",
	"Question":                           "问题",
	"Queued":                             "排队中",
	"AI review":                          "AI 评审",
	"Plan":                               "计划",
	"Read-only":                          "只读",
	"Scheduled":                          "已定时",
	"Waiting for you: ⌘J opens the next": "等待你处理：⌘J 打开下一个",
	"Started outside the board: watched read-only": "在看板外启动：只读监视",
	"Close":                                "关闭",
	"Minimize":                             "最小化",
	"Maximize":                             "最大化",
	"Show all":                             "显示全部",
	"Hide idle":                            "隐藏零消耗",
	"Show CLIs with 0 tokens":              "显示 token 数为 0 的 CLI",
	"ACTIVITY":                             "活动",
	"No activity yet":                      "暂无活动",
	"Reply":                                "回复",
	"Send":                                 "发送",
	"Plan ready":                           "计划就绪",
	"Reviewing · %d/%d":                    "评审中 · %d/%d",
	"Revising":                             "修订中",
	"Planning":                             "规划中",
	"Queued · %d of %d":                    "排队中 · 第 %d / %d",
	" · from #%d":                          " · 来自 #%d",
	"Sub of #%d":                           "#%d 的子任务",
	"Change folder":                        "更改文件夹",
	"Choose the folder the agent works in": "选择代理工作的文件夹",
	"Open PR":                              "创建 PR",
	"Update PR":                            "更新 PR",
	"Pushing…":                             "推送中…",
	"IN":                                   "输入",
	"OUT":                                  "输出",
	"CACHE":                                "缓存",
	"COST":                                 "成本",
	"TIME":                                 "耗时",
	"TURNS":                                "轮次",
	"TOKENS":                               "TOKENS",
	"Stop":                                 "停止",
	"Take it off the queue":                "从队列中移除",
	"Confirm plan":                         "确认计划",
	"Build it: the agent implements the plan in the same conversation": "开始实现：代理在同一会话中执行该计划",
	"Run":        "运行",
	"Start over": "重新开始",
	"Run the task again in a new conversation, on a new branch": "在新会话、新分支上重新运行该任务",
	"Merge into ": "合并到 ",
	"Merging…":    "合并中…",
	"Undo turn":   "撤销上一轮",
	"Delete":      "删除",
	"Detail view": "详情视图",
	"Activity":    "活动",
	"Changes":     "变更",
	"Working":     "工作中",
	"Needs you":   "需要你",
	"Done":        "完成",
	"Failed":      "失败",
	"Outside the board · read-only · last active ":               "在看板之外 · 只读 · 最后活跃于 ",
	"Continue on the board":                                      "接管到看板",
	"Make it a task: replies resume this session, in its folder": "转为任务：回复将在其文件夹中续接此会话",
	"now":                                  "刚刚",
	"Binary file":                          "二进制文件",
	"The changes show when the turn ends.": "回合结束后显示变更。",
	"No changes on ":                       "无变更：",
	" yet.":                                "。",
	"binary":                               "二进制",
	"Another agent":                        "其他代理",
	"Rounds":                               "轮次",
	"1 round":                              "1 轮",
	"2 rounds":                             "2 轮",
	"3 rounds":                             "3 轮",
	"Start review":                         "开始评审",
	"Hand off":                             "交接",
	"merged":                               "已合并",
	"Open in ":                             "在 ",
	"Open ":                                "打开 ",
	" in ":                                 " 中的 ",
	"Reply to revise the plan, or confirm it to build": "回复以修改计划，或确认后开始实现",
	"Tell ":                            "告诉 ",
	"Answer ":                          "回答 ",
	"Reply to ":                        "回复 ",
	"ask for changes or the next step": "要求修改或下一步",
	"something while it works: it reads it at its next step": "一些内容：代理会在下一步读取",
	"s question":          " 的问题",
	"asks":                "询问",
	"not started":         "未开始",
	"working":             "工作中",
	"needs you":           "需要你处理",
	"finished":            "已完成",
	"stopped on an error": "因错误停止",
	"Plan · v%d":          "计划 · 第 %d 版",
	"Changes · %d":        "变更 · %d 项",
	" asks":               " 询问",
	"Tell %s something while it works: it reads it at its next step": "告诉 %s 一些内容：它会在下一步读取",
	"Tell %s something: it gets it when this turn ends":              "告诉 %s 一些内容：本回合结束后它会收到",
	"Answer %s's question":                          "回答 %s 的问题",
	"Reply to %s: ask for changes or the next step": "回复 %s：要求修改或进入下一步",
	"Adds the board to Claude Code as an MCP server: in your terminal, it can file tasks here, wait for them and message them": "将看板以 MCP 服务器添加到 Claude Code：在终端里它可以建任务、等待任务并给任务发消息",
}
