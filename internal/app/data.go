package app

// The data use cases (CMD-02a, T1; docs/ARRANQUE.md §2.5, §5.1, P-06):
// `data update` drives the DIR3 importer of internal/source into the
// local snapshot; `data status` reports when that snapshot was taken,
// what it holds and how old it is. The commands serve one snapshot
// stamp record (the stamp and the last run's numbers) beside the SQLite
// database, both under the XDG data directory (docs/ARRANQUE.md §7).
//
// The fetcher is injected (the same seam internal/source already
// separates fetching from the import): the real path is the courteous
// HTTP client of internal/source; every test of this suite hands a fake
// that serves fixture bytes, and no test touches the network. The run's
// instant enters as an input too, so the once-a-day gate of §2.5 is
// testable without the wall clock.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	// The embedded tz database keeps Europe/Madrid deterministic on
	// every platform the binary ships for: the once-a-day gate and the
	// ages are civil days of this zone, never of the machine's.
	_ "time/tzdata"

	"github.com/aam9063/tramites-cli/internal/config"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/source"
	"github.com/aam9063/tramites-cli/internal/store"
)

// databaseFile and snapshotFile are the two files of the snapshot: the
// queryable database and the stamp record that reports it without
// opening SQLite.
const (
	databaseFile = "tramites.db"
	snapshotFile = "snapshot-dir3.json"
)

// SnapshotSidecarPath is the path of the snapshot stamp record inside a
// data directory. internal/app owns it because every layer that reads
// the snapshot reads it through the use case, never by name.
func SnapshotSidecarPath(dataDir string) string {
	return filepath.Join(dataDir, snapshotFile)
}

// DatabasePath is the path of the snapshot database inside a data
// directory — the §7 location $XDG_DATA_HOME/tramites-cli/tramites.db.
func DatabasePath(dataDir string) string {
	return filepath.Join(dataDir, databaseFile)
}

// snapshotRecord is the stamp record an update writes next to the
// database: the instant of the successful run and the numbers of that
// run's report. The record is data only; the counts of what the
// snapshot holds are read live from the database at answer time,
// never carried forward from a previous run.
type snapshotRecord struct {
	// UpdatedAt is the RFC 3339 instant in the Europe/Madrid offset the
	// run saw.
	UpdatedAt string `json:"updated_at"`
	// Files counts the distributions the run read.
	Files int `json:"files"`
	// Deleted counts the records the run removed as stale.
	Deleted int `json:"deleted"`
	// DeclaredUnparsed counts the distributions declared but unread.
	DeclaredUnparsed int `json:"declared_unparsed"`
}

// fetchedRecord is one read record: the parsed stamp instant beside the
// verbatim record.
type fetchedRecord struct {
	instant time.Time
	record  snapshotRecord
}

// DataFetcher is the download seam of data update: one URL in, the
// file's bytes or a typed failure out. source.HTTPFetcher satisfies it;
// tests inject their fakes here.
type DataFetcher interface {
	Fetch(url string) ([]byte, error)
}

// DataUpdateInput is one update run. Now carries the run instant (the
// zero value means the wall clock, which only the real binary sends);
// DataDir carries the XDG snapshot directory; Fetch the downloader.
type DataUpdateInput struct {
	// Force overrules the at-most-once-a-day gate of §2.5. Without it a
	// snapshot already updated on the same civil Madrid day is left
	// untouched and reported again instead of downloaded.
	Force bool
	// Now is the run's instant; tests inject the date.
	Now time.Time
	// DataDir is the snapshot directory; empty means the paths
	// internal/config resolves from the XDG variables.
	DataDir string
	// Fetch downloads the declared files; nil is the real HTTP client
	// with the §2.5 courtesy (one request at a time, honest
	// User-Agent, no silent retries).
	Fetch DataFetcher
}

// DataStatusInput is one status query.
type DataStatusInput struct {
	// Now is the query's instant, for the P-06 age; tests inject it.
	Now time.Time
	// DataDir is the snapshot directory; empty means the config paths.
	DataDir string
}

// Kind indexes the data command a result answers, for the renderer.
const (
	KindUpdate = "update"
	KindStatus = "status"
)

// staleSnapshotDays is the freshness window of P-06: a snapshot older
// than 31 civil days is warned about in every output. It warns; it
// never blocks (§6.3: code 0 also carries warnings).
const staleSnapshotDays = 31

// hintUpdate is the hint that names the command clearing a missing or
// stale snapshot (docs/ARRANQUE.md §6.3, the data_missing row).
const hintUpdate = "Run `tramites data update` to download it."

// DataResult is what internal/cli renders and serialises for both data
// commands: the snapshot stamps beside the live counts of what the
// snapshot holds and the last import's run report. internal/cli quotes
// it and computes nothing (T1 rule).
type DataResult struct {
	// Kind says which command produced the answer (update or status).
	Kind string
	// Stamp is the snapshot instant as a time, for the renderer's
	// Madrid clock and dates.
	Stamp time.Time
	// UpdatedAt is the snapshot stamp verbatim (RFC 3339 with zone),
	// as the stamp record carries it.
	UpdatedAt string
	// AgeDays is the snapshot's age in Madrid civil days: 0 today.
	AgeDays int

	// Units, UGEPs and Services are what the snapshot holds now, read
	// live from the database at answer time.
	Units, UGEPs, Services int

	// Files, Deleted and DeclaredUnparsed repeat the last successful
	// import's report: how many declared files it read, how many stale
	// records it removed, how many declared distributions no reader
	// covers (the six reference catalogs of docs/fuentes.md#dir3).
	Files, Deleted, DeclaredUnparsed int

	// Force echoes the update's --force as entered; status leaves nil.
	Force *bool

	// Sources is the provenance of the answer (the DIR3 record with the
	// citation the PAe demands); Warnings the stale-snapshot and
	// updated-today notices (P-06; §6.3 code 0 carries warnings).
	Sources  []model.Source
	Warnings []model.Warning
}

// Envelope assembles the §6.1 success envelope for this result: the
// CORE-01 frame with the data payload at the top level (S4), built
// from what the result already carries. The importer is not touched.
func (r DataResult) Envelope() model.Envelope {
	return model.Envelope{
		Meta: model.Meta{DataAsOf: r.Stamp.Format("2006-01-02")},
		DataPayload: &model.DataPayload{
			UpdatedAt:        r.UpdatedAt,
			AgeDays:          r.AgeDays,
			Files:            r.Files,
			Units:            r.Units,
			UGEPs:            r.UGEPs,
			Services:         r.Services,
			Deleted:          r.Deleted,
			DeclaredUnparsed: r.DeclaredUnparsed,
			Force:            r.Force,
		},
		Sources:  r.Sources,
		Warnings: r.Warnings,
	}
}

// The DIR3 provenance every data answer carries (docs/fuentes.md#dir3):
// the record name of the datos.gob.es ficha, its download page, and the
// citation formula the PAe demands.
const (
	dir3SourceName = "Directorio Común de Unidades Orgánicas y Oficinas (DIR3)"
	dir3SourceURL  = "https://administracionelectronica.gob.es/ctt/dir3"
	dir3Citation   = "Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública"
)

// dir3Sources builds the provenance block: one entry, retrieved_at
// stamped with the snapshot instant (the provenance of the whole answer
// is the snapshot the facts were read from).
func dir3Sources(updatedAt string) []model.Source {
	return []model.Source{{
		Name:        dir3SourceName,
		URL:         dir3SourceURL,
		Citation:    dir3Citation,
		RetrievedAt: updatedAt,
	}}
}

// DataUpdate runs one update over the recorded catalogue: the
// once-a-day gate of §2.5, the importer, the stamp record. Write
// discipline: the importer writes the database in one transaction
// (internal/source's own guarantee, untouched here) and the stamp
// record is written only after that transaction succeeded, so a
// failing download leaves BOTH the database and the previous report
// whole.
func DataUpdate(in DataUpdateInput) (DataResult, error) {
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}
	dir, err := resolveDataDir(in.DataDir)
	if err != nil {
		return DataResult{}, err
	}

	// The once-a-day gate (§2.5): a snapshot stamped on the same civil
	// Madrid day is reported, not re-downloaded, unless --force.
	prev, hasPrev := readRecord(dir)
	// A stamp on its own is not a snapshot. If the database is gone but the
	// sidecar still says "updated today", trusting the stamp would create an
	// empty database and report it as today's download: eleven files, zero
	// units, and the user unable to recover until tomorrow. The gate only
	// counts when the record's other half is there.
	if !in.Force && hasPrev && sameCivilDay(prev.instant, now) && databasePresent(dir) {
		res, err := buildSnapshotResult(KindUpdate, prev, dir, now)
		if err != nil {
			return DataResult{}, err
		}
		force := false
		res.Force = &force
		res.Warnings = append(res.Warnings, model.Warning{
			Code:    "updated_today",
			Message: "La instantánea ya se actualizó hoy: no se ha descargado nada nuevo.",
			Hint:    "tramites data update --force",
		})
		return res, nil
	}

	fetch := in.Fetch
	if fetch == nil {
		fetch = source.NewHTTPFetcher(programVersion())
	}
	st, err := store.Open(DatabasePath(dir))
	if err != nil {
		return DataResult{}, err
	}
	defer func() { _ = st.Close() }()

	stats, err := source.ImportDir3(st, fetch)
	if err != nil {
		// The importer never wrote half a snapshot; the previous stamp
		// stays valid, exactly as §6.3 row 5 describes the failure.
		return DataResult{}, err
	}

	record := snapshotRecord{
		UpdatedAt:        now.In(madridLoc()).Format(time.RFC3339),
		Files:            stats.Files,
		Deleted:          stats.Deleted,
		DeclaredUnparsed: stats.Declared,
	}
	if err := writeRecord(dir, record); err != nil {
		return DataResult{}, err
	}

	stamp, _ := parseStamp(record.UpdatedAt)
	res, err := buildSnapshotResult(KindUpdate, fetchedRecord{instant: stamp, record: record}, dir, now)
	if err != nil {
		return DataResult{}, err
	}
	res.Force = &in.Force
	return res, nil
}

// DataStatus reports the snapshot: the stamp, the live counts, the last
// successful run's report and the P-06 staleness warning. With no
// snapshot — no database and no stamp, or only one of the two — it is a
// data_missing failure (§6.3), never a half answer.
func DataStatus(in DataStatusInput) (DataResult, error) {
	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}
	dir, err := resolveDataDir(in.DataDir)
	if err != nil {
		return DataResult{}, err
	}
	if missing := snapshotMissing(dir); missing != "" {
		return DataResult{}, errs.DataMissing(missing, hintUpdate)
	}
	record, ok := readRecord(dir)
	if !ok {
		// The database is there (snapshotMissing already said so) and the stamp
		// is not: saying "nothing has been downloaded" would be a lie.
		return DataResult{}, errs.DataMissing(
			"the snapshot is on disk but its stamp record cannot be read; the date and the last report are unknown",
			hintUpdate+" (it rewrites the stamp)")
	}
	return buildSnapshotResult(KindStatus, record, dir, now)
}

// noSnapshotMessage is the data_missing message of the absent-snapshot
// path: English per the program-message rule (§6.4).
const noSnapshotMessage = "there is no local snapshot yet: nothing has been downloaded"

// snapshotMissing names the absent half of the snapshot, or returns
// empty when both the database and the stamp record are in place.
func snapshotMissing(dir string) string {
	if _, err := os.Stat(DatabasePath(dir)); err != nil {
		return noSnapshotMessage
	}
	if _, err := os.Stat(SnapshotSidecarPath(dir)); err != nil {
		return "there is a local database but no stamp record stamps it; run the update once to recover the report"
	}
	return ""
}

// buildSnapshotResult assembles the answer both commands share: the
// live counts of the database beside the stamp records and the
// staleness warning (P-06), computed against the requested instant.
func buildSnapshotResult(kind string, got fetchedRecord, dir string, now time.Time) (DataResult, error) {
	st, err := store.Open(DatabasePath(dir))
	if err != nil {
		return DataResult{}, err
	}
	defer func() { _ = st.Close() }()

	units, ugeps, services, err := heldCounts(st)
	if err != nil {
		return DataResult{}, err
	}

	age := civilDaysBetween(got.instant, now)
	// A stamp later than now means the clock ran ahead when the snapshot was
	// written. Age zero is the honest reading ("as far as this machine knows,
	// it is not old"); a negative age would break the schema and print a
	// sentence nobody can read.
	futureStamp := age < 0
	if futureStamp {
		age = 0
	}
	res := DataResult{
		Kind:             kind,
		Stamp:            got.instant,
		UpdatedAt:        got.record.UpdatedAt,
		AgeDays:          age,
		Units:            units,
		UGEPs:            ugeps,
		Services:         services,
		Files:            got.record.Files,
		Deleted:          got.record.Deleted,
		DeclaredUnparsed: got.record.DeclaredUnparsed,
		Sources:          dir3Sources(got.record.UpdatedAt),
	}
	if futureStamp {
		res.Warnings = append(res.Warnings, model.Warning{
			Code:    "future_stamp",
			Message: "La instantánea está fechada en el futuro: el reloj de esta máquina ha cambiado.",
			Hint:    "tramites data update --force",
		})
	}
	if age > staleSnapshotDays {
		res.Warnings = []model.Warning{{
			Code: "stale_snapshot",
			Message: fmt.Sprintf(
				"La instantánea tiene más de 31 días (hace %d). Mira su frescura antes de usarla.", age),
			Hint: hintUpdate,
		}}
	}
	return res, nil
}

// heldCounts counts the snapshot's records per record family, live from
// the database (the database is the truth of what it holds; the stamp
// record only carries the last run's report).
func heldCounts(st *store.Store) (units, ugeps, services int, err error) {
	for kind, out := range map[string]*int{
		source.KindDir3Unit:    &units,
		source.KindDir3UGEP:    &ugeps,
		source.KindDir3Service: &services,
	} {
		ids, listErr := st.ExternalIDs(kind)
		if listErr != nil {
			return 0, 0, 0, listErr
		}
		*out = len(ids)
	}
	return units, ugeps, services, nil
}

// resolveDataDir names the snapshot directory: the input when given,
// otherwise the §7 paths internal/config resolves (XDG variables, with
// the platform fallbacks). A directory named but never created is not
// created here: only a store open prepares the trees.
func resolveDataDir(dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	paths, err := config.ResolvePaths(config.OSEnv)
	if err != nil {
		return "", errs.Internal(
			fmt.Sprintf("cannot resolve the data directory: %v", err),
			"check the XDG data variables of the environment")
	}
	return paths.DataDir, nil
}

// readRecord reads the stamp record; a missing file is an ordinary
// absence (no snapshot was ever written), and a corrupt record is
// treated the same way — the database is the truth of what the
// snapshot holds, and the next successful run rewrites the stamp.
func readRecord(dir string) (fetchedRecord, bool) {
	raw, err := os.ReadFile(SnapshotSidecarPath(dir))
	if err != nil {
		return fetchedRecord{}, false
	}
	var record snapshotRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		return fetchedRecord{}, false
	}
	instant, parseErr := parseStamp(record.UpdatedAt)
	if parseErr != nil || instant.IsZero() {
		// A stamp that cannot be parsed cannot gate the once-a-day rule
		// (no day could be compared) and cannot age: report no record.
		return fetchedRecord{}, false
	}
	return fetchedRecord{instant: instant, record: record}, true
}

// writeRecord writes the stamp record atomically (temp file in the
// same directory, then rename), so a reader can never see half a
// record and a crash can never leave a torn stamp claiming an update
// that did not finish.
func writeRecord(dir string, record snapshotRecord) error {
	raw, err := json.MarshalIndent(record, "", "\t")
	if err != nil {
		return errs.Internal(fmt.Sprintf("cannot serialise the snapshot stamp: %v", err), "")
	}
	raw = append(raw, '\n')
	sidecar := SnapshotSidecarPath(dir)
	tmp, err := os.CreateTemp(dir, snapshotFile+".tmp-")
	if err != nil {
		return errs.Internal(
			fmt.Sprintf("cannot stage the snapshot stamp in %s: %v", dir, err),
			"check that the data directory is writable")
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return errs.Internal(fmt.Sprintf("cannot write the snapshot stamp: %v", err), "")
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return errs.Internal(fmt.Sprintf("cannot write the snapshot stamp: %v", err), "")
	}
	if err := os.Rename(tmpName, sidecar); err != nil {
		_ = os.Remove(tmpName)
		return errs.Internal(
			fmt.Sprintf("cannot set the snapshot stamp at %s: %v", sidecar, err),
			"check that the data directory is writable")
	}
	return nil
}

// parseStamp reads the verbatim RFC 3339 stamp of a record.
func parseStamp(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, value)
}

// madrid returns the Europe/Madrid location of the readable
// contract. The embedded tz database makes the lookup deterministic
// everywhere; a failure means the binary itself is broken, never a
// user error.
func madridLoc() *time.Location {
	madridOnce.Do(func() {
		loc, err := time.LoadLocation("Europe/Madrid")
		if err != nil {
			panic("app: cannot load Europe/Madrid: " + err.Error())
		}
		madridTime = loc
	})
	return madridTime
}

var (
	madridTime *time.Location
	madridOnce sync.Once
)

// civilDaysBetween counts whole civil days between two instants,
// measured between their Madrid dates: 0 when both are the same day,
// 1 when the second is the day after, whatever the clock hours said.
// civilDaysBetween counts civil days from a to b. A stamp in the future (the
// clock ran ahead at some point) yields a negative count; callers clamp it,
// because age_days has a minimum of 0 in the envelope schema and "hace -5
// días" is not a sentence.
func civilDaysBetween(prev, now time.Time) int {
	a, b := prev.In(madridLoc()), now.In(madridLoc())
	prevDate := time.Date(a.Year(), a.Month(), a.Day(), 0, 0, 0, 0, time.UTC)
	nowDate := time.Date(b.Year(), b.Month(), b.Day(), 0, 0, 0, 0, time.UTC)
	return int(nowDate.Sub(prevDate) / (24 * time.Hour))
}

// sameCivilDay reports whether two instants belong to the same Madrid
// civil day (the once-a-day gate of §2.5).
func sameCivilDay(a, b time.Time) bool {
	return civilDaysBetween(a, b) == 0
}

// programVersion is the version the honest User-Agent of §2.5 carries:
// the module version the binary was built from, or "dev" when the
// build record carries none.
func programVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || strings.TrimSpace(info.Main.Version) == "" {
		return "dev"
	}
	return strings.TrimSpace(info.Main.Version)
}

// databasePresent reports whether the snapshot database is on disk. The
// once-a-day gate needs it: a stamp without a database is not a snapshot.
func databasePresent(dir string) bool {
	_, err := os.Stat(DatabasePath(dir))
	return err == nil
}
