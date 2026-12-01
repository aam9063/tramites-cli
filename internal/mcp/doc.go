// Package mcp owns the MCP server (stdio) and its read-only tool registry.
//
// Every tool mirrors a `--json` command through internal/app; no tool may
// mutate state, and the registry refuses to hold one that would (AGENTS.md §5.1,
// docs/ARRANQUE.md §6.6). The server takes its streams from the caller instead of
// the process, so internal/output stays the only owner of stdout.
//
// Wave MCP-01 brings the server and the registry; the business tools arrive with
// the use cases they mirror (MCP-02).
package mcp
