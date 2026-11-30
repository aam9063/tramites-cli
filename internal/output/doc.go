// Package output owns everything that reaches stdout: the JSON envelope
// and the error envelope (CORE-01), the readable rendering later, and the
// single exit-code decision of §6.3 — the only os.Exit point of the
// program lives here. The architecture test forbids any other package
// from writing stdout (ARCH-01).
package output
