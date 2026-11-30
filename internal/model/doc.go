// Package model owns the shared contract types every layer speaks: the
// JSON envelope with its meta, sources and warnings (CORE-01), and later
// the procedure, the filing target and the explained deadline with rule,
// starts_on, skipped and deadline. Pure code with no net/http, os or
// time.Now (ARCH-01): data only, filled by the callers.
package model
