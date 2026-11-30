// Package source is the only package allowed to make HTTP calls (ARCH-01):
// a courteous shared client (fetch.go) plus the SIA and DIR3 readers. The
// DIR3 readers in internal/source/dir3 parse the bulk XLSX distributions
// (SRC-02a), keep the catalogue of the 17 recorded URLs (SRC-02b, T2) and
// never do HTTP of their own: the importer of this package (dir3import.go)
// feeds them the bytes of one Fetcher — the courteous HTTP client or, in
// tests, a fake — and installs the parsed records into internal/store in
// ONE transaction per run (dir3docs.go). Downloads are bulk, paced, identify
// with an honest User-Agent, stop on 429, 403 or a challenge, and map every
// unexpected shape to source_changed (docs/ARRANQUE.md §2.5).
package source
