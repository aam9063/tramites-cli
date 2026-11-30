package output

import (
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// Envelope writes the success envelope of §6.1 to w as exactly one JSON
// value followed by a newline. Output owns the invariants every output
// must keep: it stamps schema_version and the not_affiliated
// disclosure (§9) rather than trusting each caller, and it turns nil
// sources/warnings into empty arrays so the value never renders null.
func Envelope(w io.Writer, env model.Envelope) error {
	env.SchemaVersion = model.SchemaVersion
	env.Meta.NotAffiliated = true
	if env.Sources == nil {
		env.Sources = []model.Source{}
	}
	if env.Warnings == nil {
		env.Warnings = []model.Warning{}
	}
	return writeOne(w, env)
}

// ErrorEnvelope writes the error envelope of §6.3 to w as exactly one JSON
// value followed by a newline: {"error": {type, message, exit_code, hint}}.
func ErrorEnvelope(w io.Writer, e errs.Error) error {
	return writeOne(w, errorEnvelope{Error: e})
}

// errorEnvelope is the wire form of the §6.3 example; the key order is
// part of the contract the golden file pins.
type errorEnvelope struct {
	Error errs.Error `json:"error"`
}

// writeOne emits one JSON value with HTML escaping off, so URLs and
// official text reach the wire literally.
func writeOne(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// ExitCode resolves the process exit code of err (§6.3): 0 for success,
// the table code of a typed error, 1 internal for anything that reached
// here untyped. It is the decision point; Exit applies it.
func ExitCode(err error) int {
	if err == nil {
		return errs.ExitSuccess
	}
	var e errs.Error
	if errors.As(err, &e) {
		return e.ExitCode
	}
	return errs.ExitInternal
}

// Diagnostic writes an error as readable text for stderr: type, message,
// then the hint when one exists. It never touches stdout; Exit decides
// which stream it belongs to.
func Diagnostic(w io.Writer, e errs.Error) error {
	if _, err := io.WriteString(w, "error: "+e.Type+": "+e.Message+"\n"); err != nil {
		return err
	}
	if e.Hint == "" {
		return nil
	}
	_, err := io.WriteString(w, "hint: "+e.Hint+"\n")
	return err
}

// Exit renders a failed run and ends the process with the code err
// carries (§6.3). It is the single os.Exit point of the program: JSON mode
// sends the machine-readable error envelope to stdout, text mode sends a
// diagnostic to stderr, and a write failure does not move the exit code —
// the code belongs to the failure, not to the failed render. A nil err
// exits 0 without writing anything.
func Exit(err error, jsonMode bool) {
	if err == nil {
		os.Exit(errs.ExitSuccess)
	}
	var e errs.Error
	if errors.As(err, &e) {
		os.Exit(fail(os.Stdout, os.Stderr, e, jsonMode))
	}
	_ = Diagnostic(os.Stderr, errs.Internal(err.Error(), ""))
	os.Exit(errs.ExitInternal)
}

// fail renders err through the channel its mode demands and returns the
// exit code for it. Separated from Exit so tests pin the rendering with
// injected writers, not with the process.
func fail(stdout, stderr io.Writer, e errs.Error, jsonMode bool) int {
	if jsonMode {
		_ = ErrorEnvelope(stdout, e)
	} else {
		_ = Diagnostic(stderr, e)
	}
	return e.ExitCode
}
