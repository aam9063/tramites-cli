package source

// DIR3 import (SRC-02b, T3–T5): the path from the 17 recorded
// distributions to a queryable local database. Every file is fetched, fed
// to its recorded SRC-02a reader and turned into store documents; the
// reader sentinels map to source_changed; the run writes everything in
// ONE store transaction — the upserts of every parsed file and the
// deletions of the external ids no longer present — so a file that breaks
// leaves the database with no half of a DIR3: the previous content, not a
// partial this run.
//
// This file does not touch the network itself: downloads go through the
// courtesy Fetcher of fetch.go, one file after another, in catalogue
// order.

import (
	"errors"
	"fmt"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source/dir3"
	"github.com/aam9063/tramites-cli/internal/store"
)

// The document families the DIR3 import writes. Only these kinds are ever
// upserted or deleted by this importer; anything already in the store
// under another kind is not its business.
const (
	KindDir3Unit    = "dir3_unit"
	KindDir3UGEP    = "dir3_ugep"
	KindDir3Service = "dir3_service"
)

// Dir3ImportStats reports one finished run: how many distributions were
// fetched and parsed, how many documents of each family they produced,
// and how many stale documents the run deleted.
type Dir3ImportStats struct {
	Files     int // distributions successfully downloaded, parsed and written
	Units     int
	UGEPCount int
	Services  int
	Deleted   int
	// Declared counts the distributions the catalogue declares but this
	// importer does not read (their layout was never observed). The report
	// must be able to say "declared, not parsed" instead of implying full
	// coverage.
	Declared int
}

// dir3Source is one parsed distribution: its documents plus the url they
// came from, kept for the diagnostics of the write phase.
type dir3Source struct {
	url  string
	docs []store.Document
}

// ImportOption tunes one import run.
type ImportOption func(*importOptions)

type importOptions struct {
	stamp string
}

// WithStamp stamps the run: the instant of a successful update is written as the
// snapshot stamp inside the same transaction as the records it describes, so the
// database can never hold data newer than its stamp (REF-03). Without it the run
// writes records and leaves the stamp the database already had.
func WithStamp(updatedAt string) ImportOption {
	return func(o *importOptions) { o.stamp = updatedAt }
}

// ImportDir3 brings the current content of the recorded 17 distributions
// into the store. Fetch downloads the bytes, in the catalogue order, with
// the §2.5 courtesy; the run writes nothing before every file parsed and
// deletes no stale id before the upserts are done.
func ImportDir3(st *store.Store, fetch Fetcher, opts ...ImportOption) (Dir3ImportStats, error) {
	return importDir3(st, fetch, dir3.Catalogue(), opts...)
}

// importDir3 is the same run over an explicit distribution list — the
// shape the tests exercise with fitted fixtures. The declared count is a fact of
// the list, not of the download: it is counted here so both entry points report
// it and the stamp carries it.
func importDir3(st *store.Store, fetch Fetcher, dists []dir3.Distribution, opts ...ImportOption) (Dir3ImportStats, error) {
	var cfg importOptions
	for _, opt := range opts {
		opt(&cfg)
	}
	declared := 0
	for _, d := range dists {
		if d.Reader == dir3.ReaderNone {
			declared++
		}
	}
	list, err := downloadDir3(fetch, dists)
	if err != nil {
		return Dir3ImportStats{}, err
	}
	stats, err := writeDir3(st, list, cfg.stamp, declared)
	if err != nil {
		return Dir3ImportStats{}, err
	}
	stats.Declared = declared
	return stats, nil
}

// downloadDir3 fetches and parses every distribution that has a reader.
// A fetch failure aborts the run before anything is written; a shape the
// readers refuse aborts it with source_changed. The readerless entries of
// the catalogue (the six reference catalogs without a recorded layout)
// are skipped here: declared, not guessable.
func downloadDir3(fetch Fetcher, dists []dir3.Distribution) ([]dir3Source, error) {
	var parsed []dir3Source
	for _, d := range dists {
		if d.Reader == dir3.ReaderNone {
			continue
		}
		data, err := fetch.Fetch(d.URL)
		if err != nil {
			return nil, fmt.Errorf("dir3: cannot download %q: %w", d.URL, err)
		}
		docs, err := parseDistribution(data, d)
		if err != nil {
			return nil, fmt.Errorf("dir3: %s: %w", d.URL, err)
		}
		parsed = append(parsed, dir3Source{url: d.URL, docs: docs})
	}
	return parsed, nil
}

// parseDistribution opens the downloaded bytes as a spreadsheet and reads
// it with the reader the catalogue assigned. The level listings carry one
// data sheet among documentation sheets whose names are not recorded, so
// the data sheet is the one the reader accepts: exactly one, or the file
// no longer has the recorded shape.
func parseDistribution(data []byte, d dir3.Distribution) ([]store.Document, error) {
	book, err := dir3.OpenBytes(data)
	if err != nil {
		return nil, dir3SourceChanged(fmt.Errorf("%s: %w", d.URL, err))
	}
	defer func() { _ = book.Close() }()

	var (
		good   []store.Document
		goodOn string
		cause  error
	)
	for _, sheet := range book.SheetNames() {
		docs, err := parseSheet(book, sheet, d.Reader, d.URL)
		if err != nil {
			cause = errors.Join(cause, fmt.Errorf("sheet %q: %w", sheet, err))
			continue
		}
		// A sheet with the recorded header and ZERO data rows is not something
		// the source publishes: the DIR3 listings always carry entities. If a
		// run accepted it as valid, the previous data of that kind would stay
		// in the store — nothing produced this run means nothing gets deleted —
		// and the run would report success while serving stale records.
		if len(docs) == 0 {
			cause = errors.Join(cause, fmt.Errorf("sheet %q: %w: the header matches but the sheet has no records",
				sheet, dir3.ErrUnexpectedLayout))
			continue
		}
		switch {
		case good == nil:
			good, goodOn = docs, sheet
		default:
			// Two sheets claiming the recorded shape make the import
			// ambiguous: refused, not guessed.
			return nil, errs.SourceChanged(
				fmt.Sprintf("%s: two sheets carry the recorded shape: %q and %q", d.URL, goodOn, sheet),
				sourceChangedHint())
		}
	}
	if good == nil {
		return nil, errs.SourceChanged(
			fmt.Sprintf("%s: no sheet carries the recorded shape: %v", d.URL, cause),
			sourceChangedHint())
	}
	return good, nil
}

// parseSheet reads one sheet of a downloaded distribution with the reader
// the catalogue assigned it. Reader sentinels become source_changed (all
// four mean the recorded shape is gone); a builder failure keeps its
// already-typed identity.
func parseSheet(book *dir3.Book, sheet string, reader dir3.Reader, url string) ([]store.Document, error) {
	switch reader {
	case dir3.ReaderUnits:
		units, err := book.ParseUnits(sheet)
		if err != nil {
			return nil, dir3SourceChanged(err)
		}
		return unitsToDocs(units)
	case dir3.ReaderUGEP:
		units, err := book.ParseUGEP(sheet)
		if err != nil {
			return nil, dir3SourceChanged(err)
		}
		return ugepsToDocs(units)
	case dir3.ReaderServices:
		services, err := book.ParseServices(sheet)
		if err != nil {
			return nil, dir3SourceChanged(err)
		}
		return servicesToDocs(services)
	default:
		return nil, errs.Internal(
			fmt.Sprintf("the distribution %s carries no reader", url),
			"the catalogue never points a reader at a ReaderNone distribution")
	}
}

// directShapeCause reports whether err came out of the reader sentinels —
// anything else is a pass-through failure, not a shape verdict.
func directShapeCause(err error) bool {
	return errors.Is(err, dir3.ErrUnreadableBook) ||
		errors.Is(err, dir3.ErrUnexpectedHeader) ||
		errors.Is(err, dir3.ErrUnexpectedLayout) ||
		errors.Is(err, dir3.ErrUnexpectedState)
}

// dir3SourceChanged maps one reader sentinel to the typed source_changed
// failure. The message keeps the wrapped context of the reader; the hint
// is the prefilled-issue link.
func dir3SourceChanged(err error) error {
	if !directShapeCause(err) {
		return err
	}
	return errs.SourceChanged(fmt.Sprintf("DIR3: %v", err), sourceChangedHint())
}

// sourceChangedHint is the prefilled issue link of the source_changed
// failure: nothing is filed until the user chooses to.
func sourceChangedHint() string {
	return fmt.Sprintf("file the shape change: %s/issues/new?title=source_changed%%20(DIR3)", dir3.RepoURL)
}
