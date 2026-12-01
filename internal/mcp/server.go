package mcp

// The stdio server (MCP-01, docs/ARRANQUE.md §6.6): the official SDK, no port and
// no token, and the streams injected by the caller.
//
// The injection is not a detail. internal/arch forbids every package except
// internal/output from naming os.Stdout or printing, and a stdio server writes to
// stdout for a living: with the streams passed in, the rule holds without an
// exception and stdout keeps one owner (internal/cli/mcp.go).

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aam9063/tramites-cli/internal/errs"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions is what a client reads before calling anything. It repeats the
// disclosure every presentation carries (docs/ARRANQUE.md:46 and :113) and the
// two facts a model must not get wrong: the answers are the CLI's own JSON, and
// nothing here writes.
const instructions = `tramites-cli answers three questions about Spanish administrative
procedures, from official local data: which procedure it is (SIA), where it is
filed (DIR3) and when its deadline expires (official non-working-day calendars,
explained step by step).

Proyecto independiente, sin vinculación con ninguna Administración. No es
asesoramiento jurídico.

Every tool answers with the same JSON the equivalent --json command serves, and
every date it gives is orientative: what the notification and the organ say
prevails. Nothing here writes: no tool files, signs or changes anything, and the
data download is not exposed.`

// Serve runs the server over the streams it is given until the context ends or
// the client closes the session. It never touches the process's own streams.
func Serve(ctx context.Context, in io.Reader, out io.Writer, reg *Registry, version string) error {
	if in == nil || out == nil {
		return errs.Internal(
			"mcp: the server needs both streams",
			"start it through tramites mcp, which passes the process streams from internal/cli")
	}

	server := sdk.NewServer(&sdk.Implementation{
		Name:        "tramites",
		Title:       "tramites-cli",
		Description: "Spanish administrative procedures, offices and deadlines, from official local data.",
		Version:     version,
	}, &sdk.ServerOptions{Instructions: instructions})

	for _, tool := range reg.Tools() {
		if tool.Register != nil {
			tool.Register(server)
		}
	}

	transport := &sdk.IOTransport{Reader: io.NopCloser(in), Writer: nopWriteCloser{out}}
	if err := server.Run(ctx, transport); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, io.ErrClosedPipe) {
			// A client that hangs up ends the session; that is not a failure.
			return nil
		}
		return errs.Internal(
			fmt.Sprintf("mcp: the server stopped: %v", err),
			"run it again; the session ends when the client closes the stream")
	}
	return nil
}
