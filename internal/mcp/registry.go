package mcp

// The read-only tool registry (MCP-01). Every tool mirrors a `--json` command
// through internal/app; nothing here writes. The Mutating mark exists so that the
// registry can refuse the ones that do, which is the rule docs/ARRANQUE.md §6.6
// and AGENTS.md §5.1 commit to: a tool that changes state is never listed.

import (
	"fmt"
	"io"

	"github.com/aam9063/tramites-cli/internal/errs"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tool is one entry of the registry.
type Tool struct {
	// Name is the tool name a client calls. It must not be empty.
	Name string
	// Description tells a model what the tool answers and what it does not. It
	// is part of the tool's contract, not a comment.
	Description string
	// Mutating marks a tool that changes state. The registry refuses to hold
	// one: the MCP exposes no writes, and `data update` never travels over it
	// (docs/ARRANQUE.md:364).
	Mutating bool
	// Register attaches the tool to the SDK server. It is a closure because the
	// SDK's registration is generic: the input and output types of one tool stay
	// with that tool and never leak into this registry.
	Register func(*sdk.Server)
}

// Registry is the closed set of tools one server exposes.
type Registry struct {
	tools []Tool
}

// NewRegistry checks the set and returns it. It fails on a tool that mutates, on
// a tool without a name and on a duplicate, so a listing can never contain
// something the MCP promised not to expose.
func NewRegistry(tools ...Tool) (*Registry, error) {
	seen := make(map[string]bool, len(tools))
	out := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		switch {
		case tool.Name == "":
			return nil, errs.Internal(
				"mcp: a tool without a name cannot be registered",
				"give the tool the name of the JSON command it mirrors")
		case tool.Mutating:
			return nil, errs.Internal(
				fmt.Sprintf("mcp: refusing to register %q: no tool may change state (AGENTS.md §5.1)", tool.Name),
				"data update and every other write stay in the CLI, never in the MCP")
		case seen[tool.Name]:
			return nil, errs.Internal(
				fmt.Sprintf("mcp: refusing to register %q twice", tool.Name),
				"one tool per command")
		}
		seen[tool.Name] = true
		out = append(out, tool)
	}
	return &Registry{tools: out}, nil
}

// Tools returns the registered tools, in registration order. A nil registry
// exposes nothing rather than panicking: an empty set is an ordinary answer.
func (r *Registry) Tools() []Tool {
	if r == nil {
		return nil
	}
	return r.tools
}

// nopWriteCloser adapts the writer the caller owns to the SDK's transport, which
// wants a Closer it may close at the end of the session. The process's stdout is
// not ours to close, so closing it does nothing.
type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
