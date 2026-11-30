// Package mcp owns the MCP server (stdio) and its read-only tool registry.
//
// Every tool mirrors a `--json` command through internal/app; no tool may
// mutate state (AGENTS.md §5.1). No tools registered yet (OPS-01 skeleton).
package mcp
