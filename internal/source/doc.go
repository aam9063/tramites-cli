// Package source is the only package allowed to make HTTP calls (ARCH-01): a
// polite shared client plus the SIA and DIR3 parsers. Those parsers live in
// internal/source/sia and internal/source/dir3; the DIR3 package (SRC-02a)
// reads the DIR3 XLSX distributions already on disk and does no HTTP of its
// own. Downloads, when they arrive with SRC-02b, are bulk, rate-limited,
// identify with an honest User-Agent, and stop on 429, 403 or a challenge
// (docs/ARRANQUE.md §2.5).
package source
