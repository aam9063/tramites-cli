// Package output owns stdout and the readable-rendering pieces.
package output

import (
	"io"
	"os"
)

// Page writes one finished reading the caller assembled from the pieces
// of this package. It is the only way a command puts prose on stdout: the
// stream itself stays inside this package, so the rule "stdout only from
// internal/output" has one owner and the tests can pin it.
func Page(w io.Writer, page string) error {
	_, err := io.WriteString(w, page)
	return err
}

// Stdout is the standard output stream the program serves. It is
// referenced from here and nowhere else: commands and layers write to
// this value instead of touching the process's own stream.
var Stdout io.Writer = os.Stdout
