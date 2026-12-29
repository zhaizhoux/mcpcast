package cast

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatTable renders a crisp terminal audit report.
func FormatTable(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "mcpcast — Cross-IDE MCP Config Compiler & Security Auditor\n")
	fmt.Fprintf(&b, "============================================================\n")
	fmt.Fprintf(&b, "Manifest     : %s (%d servers, %d IDE targets checked)\n", r.Source, r.ServerCount, r.TargetsChecked)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — canonical MCP manifest is hardened and all IDE targets are in sync.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-19s [%s]\n", f.Severity, f.RuleID, f.Kind, f.Server)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR-ready markdown table.
func FormatMarkdown(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### mcpcast Audit — `%s` (%d/100, Grade `%s`)\n\n", r.Source, r.HealthScore, r.Grade)
	if len(r.Findings) == 0 {
		b.WriteString("All MCP configs are hardened and synchronized across IDEs.\n")
		return b.String()
	}
	b.WriteString("| Severity | Rule | Kind | Server/Target | Detail |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | %s |\n",
			f.Severity, f.RuleID, f.Kind, f.Server, strings.ReplaceAll(f.Detail, "|", "\\|"))
	}
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
