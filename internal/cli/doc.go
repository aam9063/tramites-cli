// Package cli owns the cobra command tree and the CLI rendering layer.
//
// The command logic stays thin here: it collects input, delegates to
// internal/app (ARCH-01) and renders the page from the pieces of
// internal/output. The root command and every business command are built
// here; cmd/tramites owns only the run loop and the exit path.
package cli
