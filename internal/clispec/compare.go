package clispec

import "strings"

// Difference is where a document on disk stops matching the document the binary
// renders. Want is the file's line and Got the binary's; an empty side means the
// document ends there, so a truncated file still reports a line.
type Difference struct {
	Line  int
	Want  string
	Got   string
	Lines int // how many lines the binary renders
}

// Compare reports the first difference between the checked-in document (want)
// and the one this binary renders (got), or nil when they agree byte for byte.
// It only reports: the caller decides what a difference means and how to say it.
func Compare(want, got []byte) *Difference {
	if string(want) == string(got) {
		return nil
	}
	wantLines := splitLines(string(want))
	gotLines := splitLines(string(got))
	for i := 0; i < len(wantLines) || i < len(gotLines); i++ {
		var w, g string
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if w != g {
			return &Difference{Line: i + 1, Want: w, Got: g, Lines: len(gotLines)}
		}
	}
	return nil
}

// splitLines splits on newlines without inventing a trailing empty line: a
// document that ends with a newline prints as many lines as it has.
func splitLines(doc string) []string {
	if doc == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(doc, "\n"), "\n")
}
