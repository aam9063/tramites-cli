// Package errs owns the typed errors that carry exit codes: every type of
// docs/ARRANQUE.md §6.3, one constructor per type, and the type→exit_code
// table as the single row set those constructors read (no scattered
// switch). Rendering — envelope or diagnostic — belongs to internal/output.
package errs
