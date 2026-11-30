// Package calendarios serves the transcribed official calendars to the
// rest of the program as bytes (CMD-01 task T2, docs/ARRANQUE.md §2.3: the
// calendars are compiled into the binary).
//
// It lives next to the YAML files because a go:embed pattern can never
// escape its own directory, and no copy of human-reviewed data is kept
// anywhere else: this directory is the single source of the bytes.
//
// The package is a serving layer only: it never reads, rewrites or
// validates the YAML it embeds. Decoding and validation belong to
// internal/calendar, which receives the bytes through internal/app; the
// transcription gate (scripts/check-calendars.sh) is what keeps the data
// honest at build time.
package calendarios

import (
	"embed"
	"io/fs"
	"sort"
)

//go:embed */*.yaml
var files embed.FS

// YAML returns every embedded calendar document keyed by its
// repository-relative name ("2026/state.yaml", "2026/region-AN.yaml").
// The map is safe to use concurrently and its iteration order is left to
// the caller, which must sort what it shows.
//
// A read failure here means the binary itself is broken: a valid
// embed pattern cannot produce one at run time at all — so the
// accessor panics with a plain message instead of returning an error
// every caller would have to pretend to handle.
func YAML() map[string][]byte {
	out := make(map[string][]byte)
	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() == "embed.go" {
			return nil
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		out[path] = data
		return nil
	})
	if err != nil {
		panic("calendarios: the embedded calendar tree cannot be read: " + err.Error())
	}
	return out
}

// Names returns the embedded calendar names in sorted order.
func Names() []string {
	m := YAML()
	names := make([]string, 0, len(m))
	for k := range m {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}
