#!/usr/bin/env bash
set -euo pipefail

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

go build -o "$TMP_DIR/mcpcast" ./cmd/mcpcast

"$TMP_DIR/mcpcast" version | grep -q "mcpcast v"

"$TMP_DIR/mcpcast" demo > "$TMP_DIR/demo.txt"
grep -q "MC001" "$TMP_DIR/demo.txt"
grep -q "\[mcp_servers.github\]" "$TMP_DIR/demo.txt"
grep -q "100/100 (Grade A)" "$TMP_DIR/demo.txt"

cat <<'EOF' > "$TMP_DIR/mcpcast.json"
{
  "servers": {
    "github": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-github@0.6.2"],
      "env": {"GITHUB_PERSONAL_ACCESS_TOKEN": "${GITHUB_TOKEN}"}
    }
  }
}
EOF

"$TMP_DIR/mcpcast" compile "$TMP_DIR/mcpcast.json" --out-dir "$TMP_DIR/ws" | grep -q "5 IDE target(s)"
"$TMP_DIR/mcpcast" check "$TMP_DIR/mcpcast.json" --out-dir "$TMP_DIR/ws" --fail-on low | grep -q "100/100 (Grade A)"

echo "smoke test passed"
