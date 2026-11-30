// Package output owns everything that reaches stdout: readable text, JSON,
// errors, exit codes and provenance (sources[], meta.data_as_of,
// not_affiliated). The architecture test forbids any other package from
// writing stdout (ARCH-01, not enforced yet). Nothing implemented yet
// (OPS-01 skeleton); CORE-01 brings the readable and JSON renderings.
package output
