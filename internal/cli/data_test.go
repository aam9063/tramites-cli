package cli

import (
	"strings"
	"testing"
)

// The data command tests (CMD-02a T2). The run itself is exercised by
// internal/app/data_test.go over the injected fetcher and a temporary
// data directory; these tests pin the wiring the binary serves: the
// tree, the English help of both commands and their flags.

// TestDataTreeListsUpdateAndStatus: the `data` group carries exactly the
// two subcommands of §5.1, and reset flags stay out of the way.
func TestDataTreeListsUpdateAndStatus(t *testing.T) {
	data := NewDataCommand()
	var names []string
	for _, sub := range data.Commands() {
		names = append(names, sub.Name())
	}
	if got := strings.Join(names, ","); got != "status,update" {
		t.Errorf("data subcommands = %q, want \"status,update\"", got)
	}
	if data.Name() != "data" {
		t.Errorf("group name = %q, want \"data\"", data.Name())
	}
}

// TestDataUpdateHelpPinsTheContract: the English help names the
// once-a-day courtesy rule, the --force flag and the atomic run.
func TestDataUpdateHelpPinsTheContract(t *testing.T) {
	root := NewRootCommand()
	buf := &strings.Builder{}
	root.SetOut(buf)
	root.SetArgs([]string{"data", "update", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("data update --help: %v", err)
	}
	help := buf.String()
	for _, needle := range []string{
		"at most once a day",
		"--force",
		"one transaction",
		"tramites data status",
		"legal advice",
	} {
		if !strings.Contains(help, needle) {
			t.Errorf("data update help must mention %q, got:\n%s", needle, help)
		}
	}
}

// TestDataStatusHelpPinsTheContract: the English help names what the
// status reads, the P-06 warning and the data_missing exit.
func TestDataStatusHelpPinsTheContract(t *testing.T) {
	root := NewRootCommand()
	buf := &strings.Builder{}
	root.SetOut(buf)
	root.SetArgs([]string{"data", "status", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("data status --help: %v", err)
	}
	help := buf.String()
	for _, needle := range []string{
		"how old it is",
		"31 days",
		"data_missing",
		"tramites data update",
		"units, UGEPs and services",
	} {
		if !strings.Contains(help, needle) {
			t.Errorf("data status help must mention %q, got:\n%s", needle, help)
		}
	}
}
