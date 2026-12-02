package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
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

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	restore := output.Stdout
	output.Stdout = outW
	t.Cleanup(func() { output.Stdout = restore })

	answered := make(chan string, 1)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := outR.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
				if strings.Contains(sb.String(), `"tools"`) {
					answered <- sb.String()
					return
				}
			}
			if err != nil {
				answered <- sb.String()
				return
			}
		}
	}()

	root := NewRootCommand()
	root.SetIn(inR)
	root.SetErr(&bytes.Buffer{})
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"mcp"})

	done := make(chan error, 1)
	go func() { done <- root.Execute() }()
	go func() { _, _ = io.WriteString(inW, requests) }()

	var got string
	select {
	case got = <-answered:
	case <-time.After(20 * time.Second):
		t.Fatal("the server answered nothing within 20s")
	}
	if !strings.Contains(got, `"id":1`) {
		t.Errorf("the server did not answer initialize; stdout was %q", got)
	}
	if !strings.Contains(got, `"tools"`) {
		t.Errorf("the server did not answer tools/list; stdout was %q", got)
	}
	if strings.Contains(got, "data_update") {
		t.Errorf("the listing exposes the download: %q", got)
	}

	_ = inW.Close()
	// The client hanging up must end the command, not just stop its answers.
	// The budget is generous on purpose: a hosted runner under load made this
	// 10s wait fail on macOS while the server had answered everything (run
	// 46858723836), and a real hang never returns whatever the budget is. The
	// elapsed time is printed so the next failure says how long it really took
	// instead of only that it was slow.
	shutAt := time.Now()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("tramites mcp returned %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Errorf("the command did not return %s after the client hung up", time.Since(shutAt).Round(time.Second))
	}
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
