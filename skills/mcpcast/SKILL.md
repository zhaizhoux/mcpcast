---
name: mcpcast
description: Compile one canonical mcpcast.json into native MCP configs for Claude Code, Cursor, VS Code Copilot, Windsurf, and OpenAI Codex CLI, and run MC001-MC007 security/drift checks.
---

# mcpcast — Cross-IDE MCP Config Compiler & Security Linter

## Workflow
1. Install zero-dependency Go binary: `brew install zhaizhoux/tap/mcpcast`
2. Compile all 5 IDE targets deterministically: `mcpcast sync`
3. Verify zero secret leaks or drift in CI: `mcpcast check`
4. Interactive browser playground: https://zhaizhoux.github.io/mcpcast/
