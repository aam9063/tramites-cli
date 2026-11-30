// Package source is the only package allowed to make HTTP calls (ARCH-01): a
// polite shared client plus the SIA and DIR3 parsers (internal/source/sia,
// internal/source/dir3).
//
// Downloads are bulk, rate-limited to one request per second during the SIA
// split queries, identify with an honest User-Agent, and stop on 429, 403 or a
// challenge (docs/ARRANQUE.md §2.5). Nothing implemented yet (OPS-01 skeleton).
package source
