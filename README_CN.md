# mcpcast

**一次编写规范 MCP 配置，确定性编译同步至 Claude Code / Cursor / VS Code Copilot / Windsurf / OpenAI Codex TOML 五大编码 IDE，并在 CI 中拦截硬编码密钥与配置漂移。**

纯 Go 1.22+ 标准库零外部依赖，自动处理 VS Code 的 `"servers"`/`"type"`/`${env:VAR}`、Windsurf 的 `"serverUrl"` 以及 Codex CLI 的 `[mcp_servers.<name>]` TOML 差异，同时提供 7 项安全与漂移审计规则（`MC001`–`MC007`）。

## 快速开始

```bash
go install github.com/zhaizhoux/mcpcast/cmd/mcpcast@latest

# 1) 100% 离线体验安全审计 + 5 大 IDE 编译 + 零漂移校验演示
mcpcast demo

# 2) 一键编译同步至 5 大 IDE
mcpcast compile mcpcast.json --out-dir .

# 3) 在 CI 中拦截硬编码密钥与 IDE 配置漂移
mcpcast check mcpcast.json --out-dir . --fail-on high --format markdown
```

## 开源协议

MIT License — 详见 [LICENSE](LICENSE)。
