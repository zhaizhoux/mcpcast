<div align="center">

# mcpcast

**一次编写规范 MCP 配置（`mcpcast.json`），确定性编译同步至 Claude Code、Cursor、VS Code Copilot、Windsurf 与 OpenAI Codex TOML 五大 AI 编程 IDE，并在 CI 中拦截硬编码密钥与配置漂移。**

[![CI](https://github.com/zhaizhoux/mcpcast/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/mcpcast/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/在线体验-Live_Playground-38bdf8?style=flat&logo=googlechrome&logoColor=white)](https://zhaizhoux.github.io/mcpcast/)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/外部依赖-0-brightgreen)](#项目架构)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**[立即打开在线 Playground（纯浏览器本地运行，零数据上传）&rarr;](https://zhaizhoux.github.io/mcpcast/)** &nbsp;|&nbsp; [快速开始](#快速开始) &nbsp;|&nbsp; [English README](README.md)

</div>

<p align="center">
  <img src="./assets/demo.svg" alt="mcpcast 演示：7 项安全门禁与 5 大 AI IDE MCP 配置确定性编译" width="100%"/>
</p>

## 为什么需要 `mcpcast`？

在混合使用多种 AI 编程助手的团队中，每个 IDE 都定义了互不兼容的 MCP 配置文件路径与 Schema，人工同步极易遗漏甚至把明文 Token 提交进仓库：

| IDE / Agent | 目标路径 | `mcpcast` 自动抹平的原生格式差异 |
|---|---|---|
| **Claude Code** | `.mcp.json` | 顶层 `"mcpServers"`，远程端点使用 `"url"` |
| **Cursor** | `.cursor/mcp.json` | 顶层 `"mcpServers"` |
| **VS Code Copilot** | `.vscode/mcp.json` | 顶层 `"servers"`，显式 `"type": "stdio"\|"http"`，自动将 `${VAR}` 转换为 `${env:VAR}` |
| **Windsurf** | `.windsurf/mcp_config.json` | 顶层 `"mcpServers"`，远程端点改写为 `"serverUrl"` |
| **OpenAI Codex CLI** | `.codex/config.toml` | 原生 TOML 格式 `[mcp_servers.<name>]` 与 `[mcp_servers.<name>.env]` |

## 核心特性

- **5 大目标确定性编译 (`mcpcast compile`)**：一份 `mcpcast.json`（兼容 `"servers"` 与 `"mcpServers"`）一键确定性输出 5 份键名有序的原生 IDE 配置。
- **7 项安全与漂移门禁 (`MC001`–`MC007`)**：
  - `MC001` (`HIGH`)：拦截 `env` / `headers` 中的明文密钥（GitHub PAT、`sk-`、AWS `AKIA`、Slack Token 等）
  - `MC002` (`HIGH`)：检测任意目标 IDE 配置文件缺失或与主清单发生漂移
  - `MC003` (`HIGH`)：拦截非本机 `http://` 明文远程 MCP Server
  - `MC004` (`MEDIUM`)：拦截未锁定 `@version` / `==version` 的 `npx` / `uvx` 供应链隐患
  - `MC005` (`MEDIUM`)：拦截向 Filesystem MCP 授予 `/`、`~`、`$HOME` 过宽根目录权限
  - `MC006` (`MEDIUM`)：拦截缺失或同时设置 `command` 与 `url` 的非法传输配置
  - `MC007` (`LOW`)：拦截重复的 Server 启动命令，避免浪费冷启动上下文 Token
- **CI 原生友好**：支持 `--format table|json|markdown` 与 `--fail-on high|medium|low|none`。
- **零外部依赖**：纯 Go 1.22+ 标准库静态编译，Linux / macOS / Windows 全平台单文件运行。

## 快速开始

```bash
# Homebrew (macOS / Linux，无需安装 Go 环境)
brew install zhaizhoux/tap/mcpcast

# 或使用 Go 直接安装（预编译全平台二进制见 GitHub Releases）
go install github.com/zhaizhoux/mcpcast/cmd/mcpcast@latest

# 1) 100% 离线体验安全审计 + 5 大 IDE 编译 + 零漂移校验演示
mcpcast demo

# 2) 一键编译同步至 5 大 IDE
mcpcast compile mcpcast.json --out-dir .

# 3) 在 CI 中拦截硬编码密钥与 IDE 配置漂移，并输出 PR Markdown 报告
mcpcast check mcpcast.json --out-dir . --fail-on high --format markdown
```

## 项目架构

- `internal/cast/cast.go`：规范清单加载器、5 大 IDE 编译器（含 VS Code `${env:...}`、Windsurf `serverUrl`、Codex TOML）以及 7 规则安全/漂移引擎。
- `internal/cast/render.go`：终端表格、GitHub PR Markdown 与 JSON 输出渲染器。
- `cmd/mcpcast/main.go`：CLI 入口（`compile`, `check`, `demo`, `version`）。
- `docs/index.html`：托管于 GitHub Pages 的纯前端零依赖在线 Playground。

## 相关零依赖 AI Agent 工程工具矩阵

同属纯 Go 标准库零依赖的 AI 编程助手工程化工具套件：

| 工具 | 解决的核心痛点 | 亮点能力 |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | 一次编写 MCP 配置 -> 确定性编译同步至 **Claude Code / Cursor / VS Code / Windsurf / Codex TOML** + 7 项安全审计 | [在线交互 Playground](https://zhaizhoux.github.io/mcpcast/) |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | 一次编写编码规则 -> 编译至 `CLAUDE.md`、`.cursor/rules/*.mdc`、`AGENTS.md`、Copilot 与 Windsurf + 死 Glob / Token 预算 / 提示词注入门禁 | SARIF 2.1.0 / CI 门禁 |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | 拦截大模型工具调用中的 `\uXXXX` 转义泄漏、单半字节中日韩字符漂移、乱码与 BiDi 隐藏字符 | Claude Code `PreToolUse` Hook |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | 基于 `--budget` Token 预算与 BM25 + `git diff` 相关性排序的代码库打包器（5 语言符号骨架 + 自动密钥脱敏） | XML / Markdown / JSON |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | 亚 3ms AI Agent 工具调用前防火墙、工作区路径沙箱与 SHA-256 防篡改审计日志 | PreToolUse 安全防火墙 |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge 评测偏差与校准审计工具（位置翻转、长度偏好与连续二次加权 Kappa） | JSON / Markdown 报告 |

## 开源协议

MIT License — 详见 [LICENSE](LICENSE)。
