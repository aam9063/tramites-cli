// Package cli owns the cobra command tree and the CLI rendering layer.
//
// The command logic stays thin here: it only collects input and delegates to
// internal/app (ARCH-01). No business logic yet (OPS-01 skeleton); the root
// command lives in cmd/tramites.
package cli
