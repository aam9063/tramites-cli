package main

import (
	"bytes"
	"strings"
	"testing"
)

// runRoot executes the root command with the given args and returns everything
// it printed. It pins the OPS-01 invariant: the only behaviour of the
// skeleton is printing help (AGENTS.md §5.1); CORE-01 owns the real contract.
func runRoot(t *testing.T, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	root := newRootCommand()
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		t.Fatalf("Execute(): unexpected error: %v", err)
	}
	return buf.String()
}

func TestRootWithNoArgsPrintsHelp(t *testing.T) {
	out := runRoot(t)
	if !strings.Contains(out, "Usage:") {
		t.Error("root with no args must print the help usage, got:\n" + out)
	}
	if !strings.Contains(out, "tramites [flags]") {
		t.Error("help must name the tramites command, got:\n" + out)
	}
}

func TestRootHelpFlagPrintsHelp(t *testing.T) {
	out := runRoot(t, "--help")
	if !strings.Contains(out, "Read-only by design") {
		t.Error("--help must print the read-only, not-affiliated, not-legal-advice note, got:\n" + out)
	}
}
