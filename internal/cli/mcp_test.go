package cli

import (
	"bytes"
	"errors"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMCPCommandAnswersToolsListOverStdin is the session test AGENTS.md §5.1 asks
// for, over the real command: the CLI wires the streams, the server answers on
// the stdout internal/output owns, and the listing carries no tool that writes.
//
// NOTE: the harness swaps the package-level output.Stdout, so the tests that use
// it must not run in parallel with one another (no t.Parallel here). The global
// is how internal/output keeps a single owner of stdout; the price is that a
// parallel test would race it, and the native review flagged exactly that.
//
// The input stays open on purpose. The protocol's connection lives as long as the
// client keeps it: a client that hangs up immediately after writing its request
// gets no answer, so the test drives it the way a real one does and closes at the
// end.
func TestMCPCommandAnswersToolsListOverStdin(t *testing.T) {
	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	}, "\n") + "\n"

	// A real OS pipe on the input and a guarded buffer on the output: the
	// server writes into memory, so nothing it writes can block on a reader
	// that walked away. (An io.Pipe needs a live reader for every write, and
	// abandoning it after the listing is what made this test hang at 10s on
	// macOS and at 30s on Ubuntu: the product was fine, the test was not.)
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer func() { _ = inR.Close() }()
	out := &syncBuffer{}
	restore := output.Stdout
	output.Stdout = out
	t.Cleanup(func() { output.Stdout = restore })

	root := NewRootCommand()
	root.SetIn(inR)
	root.SetErr(&bytes.Buffer{})
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"mcp"})

	done := make(chan error, 1)
	go func() { done <- root.Execute() }()
	if _, err := io.WriteString(inW, requests); err != nil {
		t.Fatalf("write the requests: %v", err)
	}

	// The listing is what proves the session works; the client then hangs up.
	deadline := time.Now().Add(20 * time.Second)
	for !strings.Contains(out.String(), `"tools"`) {
		if time.Now().After(deadline) {
			t.Fatalf("the server answered nothing within 20s; stdout was %q", out.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	got := out.String()
	if !strings.Contains(got, `"id":1`) {
		t.Errorf("the server did not answer initialize; stdout was %q", got)
	}
	if strings.Contains(got, "data_update") {
		t.Errorf("the listing exposes the download: %q", got)
	}

	// Hanging up must end the command, not just stop its answers.
	_ = inW.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("tramites mcp returned %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Error("the command did not return after the client hung up")
	}
}

// syncBuffer is a writer safe to read while the program under test writes:
// the MCP server writes from its own goroutine and the test reads meanwhile.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestMCPRefusesJSON pins the refusal: the protocol carries its own messages, so
// the command envelope has no place here and the flag is a usage error, not a
// silent no-op.
func TestMCPRefusesJSON(t *testing.T) {
	_, err := runDeadline(t, "mcp", "--json")
	var typed errs.Error
	if !errors.As(err, &typed) {
		t.Fatalf("want a typed error, got %T: %v", err, err)
	}
	if typed.Type != errs.TypeUsage {
		t.Errorf("type = %q, want %q", typed.Type, errs.TypeUsage)
	}
	if typed.ExitCode != errs.ExitUsage {
		t.Errorf("exit code = %d, want %d", typed.ExitCode, errs.ExitUsage)
	}
	if typed.Hint == "" {
		t.Error("the refusal needs a hint: the user has to know to drop --json")
	}
}
