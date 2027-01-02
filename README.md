<div align="center">

# mcpcast

**Write your MCP server config once — deterministically compile &amp; sync it to Claude Code, Cursor, VS Code Copilot, Windsurf, and OpenAI Codex TOML while blocking hardcoded secrets and IDE drift.**

[![CI](https://github.com/zhaizhoux/mcpcast/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/mcpcast/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/Live_Playground-Try_in_Browser-38bdf8?style=flat&logo=googlechrome&logoColor=white)](https://zhaizhoux.github.io/mcpcast/)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#architecture)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**[Try the Live Browser Playground (100% Client-Side) &rarr;](https://zhaizhoux.github.io/mcpcast/)** &nbsp;|&nbsp; [Quick Start](#quick-start) &nbsp;|&nbsp; [中文文档](README_CN.md)

</div>

<p align="center">
  <img src="./assets/demo.svg" alt="mcpcast demo showing 7-rule security audit and 5-IDE deterministic MCP compilation" width="100%"/>
</p>

Zero external dependencies. Single Go binary. Ends manual copy-pasting across 5 incompatible IDE MCP schemas.

## Why mcpcast?

Every AI coding IDE invented a slightly different MCP config path and schema:

| IDE / Agent | File Path | Native Schema Quirks Handled by `mcpcast` |
|---|---|---|
| **Claude Code** | `.mcp.json` | Root `"mcpServers"`, `"url"` for remote |
| **Cursor** | `.cursor/mcp.json` | Root `"mcpServers"` |
| **VS Code Copilot** | `.vscode/mcp.json` | Root `"servers"`, explicit `"type": "stdio"\|"http"`, `${env:VAR}` |
| **Windsurf** | `.windsurf/mcp_config.json` | Root `"mcpServers"`, `"serverUrl"` for remote |
| **OpenAI Codex CLI** | `.codex/config.toml` | TOML `[mcp_servers.<name>]` & `[mcp_servers.<name>.env]` |

## Try Online (Zero Install, 100% Client-Side)

Paste any `mcpcast.json` or existing `mcpServers` block into the **[Live Interactive Playground](https://zhaizhoux.github.io/mcpcast/)** to instantly preview all 5 compiled IDE formats side-by-side and run the `MC001`–`MC007` security audit directly in your browser. Zero network calls — nothing leaves your device.

## Features

- **5-Target Deterministic Compiler (`mcpcast compile`)**: Compiles one canonical `mcpcast.json` into all 5 native IDE formats with sorted keys and zero hand-editing.
- **7 Security & Drift Rules (`MC001`–`MC007`)**:
  - `MC001` (`HIGH`): Hardcoded secrets/API keys in `env` or `headers`
  - `MC002` (`HIGH`): Generated IDE config drifted out of sync from canonical manifest
  - `MC003` (`HIGH`): Plaintext `http://` remote MCP server (non-localhost)
  - `MC004` (`MEDIUM`): Unpinned `npx`/`uvx` package without explicit `@version`
  - `MC005` (`MEDIUM`): Broad filesystem MCP root grant (`/` or `$HOME`)
  - `MC006` (`MEDIUM`): Invalid transport (missing or ambiguous `command` + `url`)
  - `MC007` (`LOW`): Duplicate server command doubling cold-start context token tax
- **CI Ready**: Supports `--format table|json|markdown` and `--fail-on high|medium|low|none`.
- **Zero External Dependencies**: Pure Go 1.22+ standard library.

## Quick Start

```bash
# Homebrew (macOS / Linux — no Go toolchain required)
brew install zhaizhoux/tap/mcpcast

# Or install via Go (prebuilt macOS/Linux/Windows binaries also in GitHub Releases)
go install github.com/zhaizhoux/mcpcast/cmd/mcpcast@latest

# 1) Try the 100% offline audit + 5-IDE compilation + drift-check demo
mcpcast demo

# 2) Compile one canonical manifest to all 5 IDEs
mcpcast compile mcpcast.json --out-dir .

# 3) Enforce zero secrets and zero IDE drift in CI
mcpcast check mcpcast.json --out-dir . --fail-on high --format markdown
```

## GitHub Action (3-Line CI Gate)

Zero Go setup required — downloads the verified prebuilt binary, checks SHA-256, and writes a Markdown audit table directly to your GitHub Step Summary:

```yaml
- uses: zhaizhoux/mcpcast@v1
  with:
    manifest: mcpcast.json
    out-dir: .
    fail-on: high
```

## Real Demo Output (`mcpcast demo`)

```text
=== 1) Auditing Vulnerable MCP Config (`mcpcast check`) ===
mcpcast — Cross-IDE MCP Config Compiler & Security Auditor
============================================================
Manifest     : demo/mcpcast.broken.json (4 servers, 0 IDE targets checked)
Health Score : 18/100 (Grade F) | HIGH=2 MEDIUM=3 LOW=1

Findings
------------------------------------------------------------
  [MEDIUM] MC005 BROAD_FS_SCOPE      [filesystem]
          Filesystem MCP server "filesystem" is granted overly broad path "/".
          Fix: Scope filesystem access to the workspace directory (e.g. `./` or `${WORKSPACE}`).
  [HIGH  ] MC001 HARDCODED_SECRET    [github]
          Literal secret found in env.GITHUB_PERSONAL_ACCESS_TOKEN instead of an `${ENV_VAR}` placeholder.
          Fix: Replace literal value with `${GITHUB_PERSONAL_ACCESS_TOKEN}` and inject via environment variables.
  [MEDIUM] MC004 UNPINNED_PACKAGE    [github]
          npx launches unpinned package "@modelcontextprotocol/server-github" without an explicit version.
          Fix: Pin an audited version (e.g. `@modelcontextprotocol/server-github@1.2.3`) to prevent silent supply-chain rug-pulls.
  [MEDIUM] MC004 UNPINNED_PACKAGE    [github-dup]
          npx launches unpinned package "@modelcontextprotocol/server-github" without an explicit version.
          Fix: Pin an audited version (e.g. `@modelcontextprotocol/server-github@1.2.3`) to prevent silent supply-chain rug-pulls.
  [LOW   ] MC007 DUPLICATE_COMMAND   [github-dup]
          Server "github-dup" duplicates exact command of "github", doubling tool context token tax.
          Fix: Remove the redundant duplicate server definition.
  [HIGH  ] MC003 REMOTE_HTTP_NO_TLS  [remote-docs]
          Remote MCP server "remote-docs" uses unencrypted HTTP (http://mcp.internal.example.com/sse).
          Fix: Switch to `https://` to protect tool calls and credentials in transit.

=== 2) Compiling Hardened Manifest to All 5 IDEs (`mcpcast compile`) ===
  - claude   -> .mcp.json                  (551 bytes)
  - cursor   -> .cursor/mcp.json           (551 bytes)
  - vscode   -> .vscode/mcp.json           (624 bytes)
  - windsurf -> .windsurf/mcp_config.json  (557 bytes)
  - codex    -> .codex/config.toml         (399 bytes)

--- Generated .codex/config.toml ---
# Generated by mcpcast — do not edit by hand.

[mcp_servers.filesystem]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-filesystem@0.6.2", "./"]

[mcp_servers.github]
command = "npx"
args = ["-y", "@modelcontextprotocol/server-github@0.6.2"]

[mcp_servers.github.env]
GITHUB_PERSONAL_ACCESS_TOKEN = "${GITHUB_TOKEN}"

[mcp_servers.remote-docs]
url = "https://mcp.docs.example.com/sse"

=== 3) Verifying Zero Drift Across All 5 IDE Targets (`mcpcast check`) ===
mcpcast — Cross-IDE MCP Config Compiler & Security Auditor
============================================================
Manifest     : demo/mcpcast.json (3 servers, 5 IDE targets checked)
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — canonical MCP manifest is hardened and all IDE targets are in sync.
```

## Architecture

- `internal/cast/cast.go`: Canonical manifest loader, 5-IDE compilers (including VS Code `servers`/`${env:...}`, Windsurf `serverUrl`, and Codex TOML), and 7-rule security/drift engine (`MC001`–`MC007`).
- `internal/cast/render.go`: Table, PR Markdown, and JSON formatters.
- `cmd/mcpcast/main.go`: CLI entry point (`compile`, `check`, `demo`, `version`).
- `docs/index.html`: Zero-dependency client-side Playground hosted on GitHub Pages.

## Development

```bash
go test -count=1 -race -cover ./...
./scripts/smoke.sh
```

## Related Zero-Dep AI-Agent DevTools

Part of a cohesive suite of zero-dependency Go CLIs built for AI coding agent teams:

| Tool | Purpose | Key Output / Hook |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | Compile 1 MCP manifest -> **Claude Code, Cursor, VS Code, Windsurf & Codex TOML** + 7 security/drift gates | [Live Playground](https://zhaizhoux.github.io/mcpcast/) |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | Compile `.agents/rules/*.md` -> `CLAUDE.md`, `.cursor/rules/*.mdc`, `AGENTS.md`, Copilot & Windsurf + dead-glob & injection CI gate | SARIF 2.1.0 / CI Gate |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | Block `\uXXXX` escape leaks, single-nibble CJK/Hangul drift, mojibake & Trojan Source BiDi before disk writes | Claude Code `PreToolUse` Hook |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | Token-budgeted, BM25 + `git diff`-ranked codebase packer with 5-language symbol skeletons & secret redaction | XML / Markdown / JSON |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | Sub-3ms Pre-Tool execution firewall, workspace path jail & SHA-256 tamper-evident audit log | PreToolUse Firewall |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge bias & calibration auditor (position flip, length bias, continuous quadratic weighted kappa) | JSON / Markdown Report |

## License

MIT — see [LICENSE](LICENSE).

## Claude Code Native Plugin

Install `mcpcast` directly via the Claude Code plugin marketplace (also ships `.codex-plugin/plugin.json` & `skills/mcpcast/SKILL.md` for OpenAI Codex):

```bash
claude plugin marketplace add zhaizhoux/mcpcast
claude plugin install mcpcast@mcpcast
```
