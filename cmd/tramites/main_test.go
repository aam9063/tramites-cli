package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/aam9063/tramites-cli/internal/cli"
)

// exitProbeEnv marks a test subprocess that replays run() to observe the
// exit code output.Exit applies; in-process tests cannot, because the
// single os.Exit point ends the test process itself.
const exitProbeEnv = "TRAMITES_EXIT_PROBE"

// TestMain replays scripted invocations in a subprocess (probe modes), or
// runs the suite normally.
func TestMain(m *testing.M) {
	if mode, ok := os.LookupEnv(exitProbeEnv); ok {
		probe(mode)
		os.Exit(0) // reached only when run() saw no failure
	}
	os.Exit(m.Run())
}

// probe replays one invocation of run() in a subprocess: the same code
// path main() takes, ending the process wherever output.Exit decides.
func probe(mode string) {
	switch mode {
	case "help":
		os.Args = []string{"tramites"}
	case "usage-json":
		os.Args = []string{"tramites", "--json", "--not-a-flag"}
	case "usage-text":
		os.Args = []string{"tramites", "--not-a-flag"}
	default:
		io.WriteString(os.Stderr, "unknown probe mode: "+mode+"\n")
		os.Exit(70)
	}
	run(os.Args[1:])
}

// runProbe launches the test binary as a subprocess for one scripted
// invocation and returns its outcome.
func runProbe(t *testing.T, mode string) (code int, stdout, stderr string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), exitProbeEnv+"="+mode)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err == nil {
		code = 0
	} else {
		code = cmd.ProcessState.ExitCode()
	}
	return code, outBuf.String(), errBuf.String()
}

// runRoot executes the root command with the given args and returns everything
// it printed. It pins the OPS-01 invariant: the only behaviour of the
// skeleton is printing help (AGENTS.md §5.1); CORE-01 owns the real contract.
func runRoot(t *testing.T, args ...string) string {
	t.Helper()
	var buf bytes.Buffer
	root := cli.NewRootCommand()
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

// --json is part of the CORE-01 contract: it must exist and be named in
// the help before any business command needs it.
func TestRootRegistersJSONFlag(t *testing.T) {
	out := runRoot(t, "--help")
	if !strings.Contains(out, "--json") {
		t.Error("help must name the --json flag, got:\n" + out)
	}
	if root := cli.NewRootCommand(); root.PersistentFlags().Lookup("json") == nil {
		t.Error("root must register --json as a persistent flag")
	}
}

// TestHelpPathExitsZeroWithNoFlag pins the success path end to end: no
// failure means exit 0 and no envelope, so the error machinery stays a
// failure-path machinery.
func TestHelpPathExitsZeroWithNoFlag(t *testing.T) {
	code, stdout, stderr := runProbe(t, "help")
	if code != 0 {
		t.Errorf("help exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Errorf("help stdout missing usage, got: %q", stdout)
	}
	if strings.Contains(stderr, "error:") {
		t.Errorf("help stderr must not carry an error diagnostic, got: %q", stderr)
	}
}

// TestUnknownFlagJSONExitsUsageWithEnvelopeOnStdout pins the §6.3 error
// path end to end in JSON mode: exit code 2, exactly one error envelope on
// stdout with the four fields, cobra's own diagnostic on stderr.
func TestUnknownFlagJSONExitsUsageWithEnvelopeOnStdout(t *testing.T) {
	code, stdout, stderr := runProbe(t, "usage-json")
	if code != 2 {
		t.Errorf("usage exit code = %d, want 2", code)
	}
	dec := json.NewDecoder(strings.NewReader(stdout))
	var env struct {
		Error struct {
			Type     string `json:"type"`
			Message  string `json:"message"`
			ExitCode int    `json:"exit_code"`
			Hint     string `json:"hint"`
		} `json:"error"`
	}
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("stdout is not the error envelope: %v (stdout %q)", err, stdout)
	}
	if env.Error.Type != "usage" || env.Error.ExitCode != 2 || env.Error.Message == "" || env.Error.Hint == "" {
		t.Errorf("envelope fields incomplete: %+v", env.Error)
	}
	if !strings.Contains(stderr, "unknown flag") {
		t.Errorf("cobra diagnostic missing from stderr, got: %q", stderr)
	}
}

// TestUnknownFlagTextExitsUsageWithNothingOnStdout pins the text failure
// mode end to end: the diagnostic goes to stderr and stdout stays empty.
func TestUnknownFlagTextExitsUsageWithNothingOnStdout(t *testing.T) {
	code, stdout, stderr := runProbe(t, "usage-text")
	if code != 2 {
		t.Errorf("usage exit code = %d, want 2", code)
	}
	if stdout != "" {
		t.Errorf("text mode must keep stdout clean, got: %q", stdout)
	}
	if !strings.Contains(stderr, "error: usage: unknown flag: --not-a-flag") {
		t.Errorf("stderr missing the classified diagnostic, got: %q", stderr)
	}
}

// TestJSONRequestedScansTheRawCommandLine pins the mode scan around cobra's
// abort-at-first-unknown-flag parsing.
func TestJSONRequestedScansTheRawCommandLine(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{[]string{"--json"}, true},
		{[]string{"--json=true", "--not-a-flag"}, true},
		{[]string{"--not-a-flag", "--json"}, true},
		{[]string{"--json=false"}, false},
		{[]string{"--", "--json"}, false},
		{[]string{"--help"}, false},
		{nil, false},
	}
	for _, tt := range tests {
		if got := jsonRequested(tt.args); got != tt.want {
			t.Errorf("jsonRequested(%v) = %v, want %v", tt.args, got, tt.want)
		}
	}
}

// TestShellGate pins the §5.4 TTY decision: the shell opens only when
// there are no arguments and both streams are terminals (the detection
// is this file's job; internal/tui receives its streams checked).
func TestShellGate(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		inTTY, outTTY bool
		want          bool
	}{
		{"terminal both ends", nil, true, true, true},
		{"piped stdin", nil, false, true, false},
		{"piped stdout", nil, true, false, false},
		{"agent redirects both", nil, false, false, false},
		{"arguments win", []string{"deadline"}, true, true, false},
		{"help flag wins", []string{"--help"}, true, true, false},
	}
	for _, tt := range tests {
		if got := opensShell(tt.args, tt.inTTY, tt.outTTY); got != tt.want {
			t.Errorf("%s: opensShell(%v, %v, %v) = %v, want %v", tt.name, tt.args, tt.inTTY, tt.outTTY, got, tt.want)
		}
	}
}

// TestNoTTYPrintsHelpAndDrawsNothing replays run() without args in a
// subprocess whose streams are pipes: the help of always, code 0, and
// not one frame glyph: a pipe must never be drawn on (§5.4 S1).
func TestNoTTYPrintsHelpAndDrawsNothing(t *testing.T) {
	code, stdout, stderr := runProbe(t, "help")
	if code != 0 {
		t.Errorf("no-TTY exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Errorf("no-TTY stdout missing the help usage, got: %q", stdout)
	}
	for _, glyph := range []string{"╭", "╰", "│▐█"} {
		if strings.Contains(stdout, glyph) {
			t.Errorf("no-TTY stdout must draw nothing, found %q in: %q", glyph, stdout)
		}
	}
	if strings.Contains(stderr, "error:") {
		t.Errorf("no-TTY stderr must carry no error diagnostic, got: %q", stderr)
	}
}
