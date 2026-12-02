package cli

// The parity test AGENTS.md §5.1 names: the MCP answers with the same JSON as
// `--json`. Both sides go through internal/output, so the comparison is exact
// bytes, not a resemblance (docs/ARRANQUE.md:132, P-10).

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/aam9063/tramites-cli/internal/output"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// NOTE: the harness swaps the package-level output.Stdout, so the tests that use
// it must not run in parallel with one another (no t.Parallel here). The global
// is how internal/output keeps a single owner of stdout; the price is that a
// parallel test would race it, and the native review flagged exactly that.
// callTool runs `tramites mcp` over real streams and calls one tool, the way a
// client does. The input pipe stays open for the whole call: the session lives as
// long as the client keeps it.
func callTool(t *testing.T, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()

	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	restore := output.Stdout
	output.Stdout = outW
	t.Cleanup(func() { output.Stdout = restore })

	root := NewRootCommand()
	root.SetIn(inR)
	root.SetErr(&bytes.Buffer{})
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"mcp"})

	done := make(chan error, 1)
	go func() { done <- root.Execute() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := sdk.NewClient(&sdk.Implementation{Name: "parity", Version: "1"}, nil)
	session, err := client.Connect(ctx, &sdk.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatalf("client cannot connect: %v", err)
	}

	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("calling %s: %v", name, err)
	}

	_ = session.Close()
	_ = inW.Close()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Error("the command did not return after the client hung up")
	}
	return result
}

func textOf(t *testing.T, result *sdk.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("the tool answered with no content")
	}
	text, ok := result.Content[0].(*sdk.TextContent)
	if !ok {
		t.Fatalf("the tool answered with %T, want text", result.Content[0])
	}
	return text.Text
}

// TestMCPAnswersTheSameJSONAsTheCommand is the parity rule itself.
func TestMCPAnswersTheSameJSONAsTheCommand(t *testing.T) {
	tests := []struct {
		name  string
		cli   []string
		tool  string
		args  map[string]any
		setup func(*testing.T)
	}{
		{
			name: "deadline",
			cli: []string{"deadline", "--json", "--from", "2026-12-18",
				"--amount", "10", "--unit", "business_days", "--scope", "state"},
			tool: "calcular_plazo",
			args: map[string]any{
				"from": "2026-12-18", "amount": 10,
				"unit": "business_days", "scope": []string{"state"},
			},
		},
		{
			name: "calendar",
			cli:  []string{"calendar", "--json", "--year", "2026", "--scope", "state"},
			tool: "dias_inhabiles",
			args: map[string]any{"year": 2026, "scope": []string{"state"}},
		},
		{
			// REF-08: the emergency exit rides the same envelope on both
			// paths, so parity is proven on the provisional case itself.
			name: "deadline assume_no_holidays",
			cli: []string{"deadline", "--json", "--from", "2031-12-10", "--amount", "17",
				"--unit", "business_days", "--scope", "state", "--assume-no-holidays"},
			tool: "calcular_plazo",
			args: map[string]any{
				"from": "2031-12-10", "amount": 17,
				"unit": "business_days", "scope": []string{"state"}, "assume_no_holidays": true,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runDeadline(t, tc.cli...)
			if err != nil {
				t.Fatalf("%v: %v", tc.cli, err)
			}
			result := callTool(t, tc.tool, tc.args)
			if result.IsError {
				t.Fatalf("%s answered an error: %s", tc.tool, textOf(t, result))
			}
			if got, want := textOf(t, result), strings.TrimSuffix(out, "\n"); got != want {
				t.Errorf("the tool and --json disagree:\ntool: %s\ncli:  %s", got, want)
			}
		})
	}
}

// TestMCPAnswersTheErrorEnvelope pins the failure path: a typed failure travels
// as the §6.3 envelope, marked as an error, never as an answer with nothing in it.
func TestMCPAnswersTheErrorEnvelope(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	result := callTool(t, "estado_datos", map[string]any{})
	if !result.IsError {
		t.Fatal("estado_datos without a snapshot must be an error, not an answer")
	}

	var envelope struct {
		Error struct {
			Type     string `json:"type"`
			ExitCode int    `json:"exit_code"`
			Hint     string `json:"hint"`
		} `json:"error"`
	}
	text := textOf(t, result)
	if err := json.Unmarshal([]byte(text), &envelope); err != nil {
		t.Fatalf("the error is not the JSON envelope: %v (%q)", err, text)
	}
	if envelope.Error.Type != "data_missing" || envelope.Error.ExitCode != 4 {
		t.Errorf("error = %q/%d, want data_missing/4", envelope.Error.Type, envelope.Error.ExitCode)
	}
	if !strings.Contains(envelope.Error.Hint, "tramites data update") {
		t.Errorf("the hint does not name the update: %q", envelope.Error.Hint)
	}
}

// TestMCPUnitAnswersTheSameJSON extends the parity rule to ver_unidad: the tool
// and `unit show --json` / `unit tree --json` serve the same bytes, because both
// go through the same app use case and the same envelope writer.
func TestMCPUnitAnswersTheSameJSON(t *testing.T) {
	seedUnitSnapshot(t, unitFixtureDocs()...)

	tests := []struct {
		name string
		cli  []string
		tree bool
	}{
		{"show", []string{"unit", "show", "E03168302", "--json"}, false},
		{"tree", []string{"unit", "tree", "E03168302", "--json"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runUnit(t, tc.cli...)
			if err != nil {
				t.Fatalf("%v: %v", tc.cli, err)
			}
			result := callTool(t, "ver_unidad", map[string]any{"dir3": "E03168302", "tree": tc.tree})
			if result.IsError {
				t.Fatalf("ver_unidad answered an error: %s", textOf(t, result))
			}
			if got, want := textOf(t, result), strings.TrimSuffix(out, "\n"); got != want {
				t.Errorf("the tool and --json disagree:\ntool: %s\ncli:  %s", got, want)
			}
		})
	}
}
