package mcp_test

// Behavior tests for the MCP registry and the stdio server (MCP-01). The server
// is exercised over real in-memory pipes with the SDK's own client, so the
// handshake and tools/list go through the same protocol a client would use.

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/mcp"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestRegistryRefusesAToolThatWrites is the rule AGENTS.md §5.1 commits to: no
// tool that mutates state can be registered, so it can never be listed.
func TestRegistryRefusesAToolThatWrites(t *testing.T) {
	_, err := mcp.NewRegistry(mcp.Tool{
		Name:        "data_update",
		Description: "downloads the snapshot",
		Mutating:    true,
	})
	if err == nil {
		t.Fatal("a mutating tool was accepted by the registry")
	}
	if !strings.Contains(err.Error(), "data_update") {
		t.Errorf("the refusal does not name the tool: %v", err)
	}
}

// TestRegistryRefusesANamelessTool keeps the listing useful: a tool without a
// name is not a tool.
func TestRegistryRefusesANamelessTool(t *testing.T) {
	if _, err := mcp.NewRegistry(mcp.Tool{Description: "no name"}); err == nil {
		t.Fatal("a tool without a name was accepted")
	}
}

// TestRegistryRefusesADuplicateName keeps the registry a map, not a list where
// the second one silently shadows the first.
func TestRegistryRefusesADuplicateName(t *testing.T) {
	noop := func(*sdk.Server) {}
	_, err := mcp.NewRegistry(
		mcp.Tool{Name: "estado_datos", Register: noop},
		mcp.Tool{Name: "estado_datos", Register: noop},
	)
	if err == nil {
		t.Fatal("two tools with the same name were accepted")
	}
}

// TestServerAnswersTheHandshakeOverStreams proves the transport takes its
// streams from the caller: nothing in the package touches the process's own
// stdin or stdout (the stdout-only rule of internal/arch stays intact).
func TestServerAnswersTheHandshakeOverStreams(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	reg, err := mcp.NewRegistry()
	if err != nil {
		t.Fatalf("empty registry: %v", err)
	}

	// Two pipes: client→server and server→client.
	clientToServerR, clientToServerW := io.Pipe()
	serverToClientR, serverToClientW := io.Pipe()

	served := make(chan error, 1)
	go func() {
		served <- mcp.Serve(ctx, clientToServerR, serverToClientW, reg, "test")
	}()

	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(ctx, &sdk.IOTransport{Reader: serverToClientR, Writer: clientToServerW}, nil)
	if err != nil {
		t.Fatalf("client cannot connect: %v", err)
	}
	defer func() { _ = session.Close() }()

	listed, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	if len(listed.Tools) != 0 {
		t.Errorf("tools/list returned %d tools from an empty registry: %+v", len(listed.Tools), listed.Tools)
	}

	// The MCP has to repeat the disclosure verbatim (docs/ARRANQUE.md:113), and
	// the instructions of the server are where a client reads it. The prose is
	// wrapped, so the comparison collapses the whitespace first: the sentence
	// must be there whole, not the two words the wrapper happened to align.
	const disclosure = "Proyecto independiente, sin vinculación con ninguna Administración. No es asesoramiento jurídico."
	got := collapse(session.InitializeResult().Instructions)
	if !strings.Contains(got, disclosure) {
		t.Errorf("the server instructions do not carry the disclosure verbatim: %q", got)
	}
}

// collapse turns wrapped prose into one line, so a sentence can be compared
// whole no matter where the renderer broke it.
func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }
