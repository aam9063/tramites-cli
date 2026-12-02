package app

// The unit query (UNIT-01): `unit show` and `unit tree` serve one organic unit as
// the DIR3 listing transcribes it, plus its place in the hierarchy. It reads the
// snapshot and nothing else — no search, no network — and it never fills a gap:
// an ancestor whose record is not in the snapshot says so instead of being
// invented (docs/ARRANQUE.md §4.2, P-04).

import (
	"fmt"
	"strings"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/source"
	"github.com/aam9063/tramites-cli/internal/store"
)

// The keys the DIR3 importer writes into a unit's body, one `key: value` line
// each (internal/source/dir3docs.go). They are the source's column names
// verbatim, so a reader can trace every value back to its column.
const (
	unitFieldLevel          = "N_NIVEL_JERARQUICO"
	unitFieldAdministration = "C_ID_NIVEL_ADMON"
	unitFieldEntityType     = "C_ID_TIPO_ENT_PUBLICA"
	unitFieldState          = "C_ID_ESTADO"
	unitFieldOfficialSince  = "D_VIG_ALTA_OFICIAL"
	unitFieldTaxID          = "NIF_CIF"
	unitFieldParentID       = "C_ID_DEP_UD_SUPERIOR"
	unitFieldParentName     = "C_DNM_UD_ORGANICA (superior)"
	unitFieldRootID         = "C_ID_DEP_UD_PRINCIPAL"
	unitFieldRootName       = "C_DNM_UD_ORGANICA (principal)"
	unitFieldEDPID          = "C_ID_DEP_EDP_PRINCIPAL"
	unitFieldEDPName        = "EDP.C_DNM_UD_ORGANICA"
)

// maxTreeDepth bounds the walk up the hierarchy: a cycle in the source data, or a
// chain longer than any real administration, stops here instead of hanging.
const maxTreeDepth = 32

// UnitRef is one unit's identity, the shape both the query and the search
// hand over: the DIR3 identifier and the name the record declares.
type UnitRef = model.UnitRef

// SearchUnits answers the organic units of the local snapshot whose indexed
// text matches a free-text query (TUI-04b T1): it delegates to the store's
// search, keeps only records of its own kind (dir3_unit) and hands every hit
// over with the identifier and the denomination the record declares. Without
// a snapshot it is the typed data_missing failure, like the unit query.
func SearchUnits(query string, limit int) ([]UnitRef, error) {
	return searchUnits("", query, limit)
}

// searchUnits is the search behind SearchUnits, with the data directory a
// parameter so its behavior tests seed their own snapshot (never the user's).
func searchUnits(dataDir, query string, limit int) ([]UnitRef, error) {
	dir, err := resolveDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	if !databasePresent(dir) {
		return nil, errs.DataMissing(noSnapshotMessage, hintUpdate)
	}
	st, err := store.Open(DatabasePath(dir))
	if err != nil {
		return nil, err
	}
	defer func() { _ = st.Close() }()

	// More hits than the caller asked for, because the kinds that never reach
	// the answer must not spend the unit budget: the cap applied below is what
	// keeps the promise about units. The over-fetch is bounded — twenty times
	// the asked limit, never under 200 nor over 2000 — so a one-word query like
	// "de" cannot load the whole catalogue. If a ranking ever buried every unit
	// below that ceiling the answer would be shorter than asked, which is the
	// price of not reading 20,000 rows to satisfy a list of twenty.
	overFetch := limit * 20
	if overFetch < 200 {
		overFetch = 200
	}
	if overFetch > 2000 {
		overFetch = 2000
	}
	hits, err := st.Search(query, overFetch)
	if err != nil {
		return nil, err
	}
	units := make([]UnitRef, 0, len(hits))
	for _, hit := range hits {
		if hit.Document.Kind != source.KindDir3Unit {
			continue
		}
		units = append(units, UnitRef{Dir3: hit.Document.ExternalID, Name: hit.Document.Title})
	}
	if limit > 0 && len(units) > limit {
		units = units[:limit]
	}
	return units, nil
}

// UnitInput is one unit query. WithTree asks for the hierarchy from the root down
// to the unit; an empty DataDir means the XDG data directory.
type UnitInput struct {
	Dir3     string
	WithTree bool
	DataDir  string
}

// UnitResult is one unit beside the provenance of the snapshot it came from.
type UnitResult struct {
	Payload  model.UnitPayload
	DataAsOf string
	Sources  []model.Source
}

// Envelope assembles the CORE-01 frame with the unit payload at its top level
// (docs/ARRANQUE.md §6.1).
func (r UnitResult) Envelope() model.Envelope {
	return model.Envelope{
		Meta:        model.Meta{DataAsOf: r.DataAsOf},
		UnitPayload: &r.Payload,
		Sources:     r.Sources,
	}
}

// Unit answers one unit of the local snapshot.
func Unit(in UnitInput) (UnitResult, error) {
	dir, err := resolveDataDir(in.DataDir)
	if err != nil {
		return UnitResult{}, err
	}
	if !databasePresent(dir) {
		return UnitResult{}, errs.DataMissing(noSnapshotMessage, hintUpdate)
	}
	st, err := store.Open(DatabasePath(dir))
	if err != nil {
		return UnitResult{}, err
	}
	defer func() { _ = st.Close() }()

	record, ok, err := readStamp(st, dir)
	if err != nil {
		return UnitResult{}, err
	}
	if !ok {
		// The counts and the date both come from the stamp: without it the answer
		// would carry a provenance nobody can check.
		return UnitResult{}, errs.DataMissing(
			"the snapshot is on disk but its stamp record cannot be read; the date and the last report are unknown",
			hintUpdate+" (it rewrites the stamp)")
	}

	doc, found, err := st.Get(source.KindDir3Unit, in.Dir3)
	if err != nil {
		return UnitResult{}, err
	}
	if !found {
		return UnitResult{}, errs.NotFound(
			fmt.Sprintf("no organic unit %q in the local DIR3 snapshot", in.Dir3),
			"check the identifier against the DIR3 directory, or run tramites data update to refresh the snapshot")
	}

	fields := unitFields(doc.Body)
	payload := model.UnitPayload{
		Dir3:           doc.ExternalID,
		Name:           doc.Title,
		Level:          fields[unitFieldLevel],
		Administration: fields[unitFieldAdministration],
		EntityType:     fields[unitFieldEntityType],
		State:          fields[unitFieldState],
		OfficialSince:  fields[unitFieldOfficialSince],
		TaxID:          fields[unitFieldTaxID],
		Parent:         unitRef(fields[unitFieldParentID], fields[unitFieldParentName]),
		Root:           unitRef(fields[unitFieldRootID], fields[unitFieldRootName]),
		EDP:            unitRef(fields[unitFieldEDPID], fields[unitFieldEDPName]),
	}
	if in.WithTree {
		payload.Tree = unitHierarchy(st, doc, fields)
	}

	return UnitResult{
		Payload:  payload,
		DataAsOf: record.instant.In(madridLoc()).Format("2006-01-02"),
		Sources:  dir3Sources(record.record.UpdatedAt),
	}, nil
}

// unitFields splits the body back into the source's columns. The importer writes
// `key: value` per line, so the split is on the first separator and the value
// keeps any further colon it carries.
func unitFields(body string) map[string]string {
	fields := make(map[string]string)
	for _, line := range strings.Split(body, "\n") {
		at := strings.Index(line, ": ")
		if at < 0 {
			continue
		}
		fields[line[:at]] = line[at+2:]
	}
	return fields
}

// unitRef names a related unit only when the record declares one; an empty
// identifier is no reference, not a reference to nothing.
func unitRef(dir3, name string) *model.UnitRef {
	if dir3 == "" {
		return nil
	}
	return &model.UnitRef{Dir3: dir3, Name: name}
}

// unitHierarchy walks the parent chain up from the unit and returns it from the
// root down. Each step says whether this snapshot holds it: an ancestor that is
// not there keeps the name its child declared and ends the walk, so the tree is
// short but never invented.
func unitHierarchy(st *store.Store, unit store.Document, fields map[string]string) []model.UnitNode {
	chain := []model.UnitNode{{Dir3: unit.ExternalID, Name: unit.Title, InSnapshot: true}}
	seen := map[string]bool{unit.ExternalID: true}

	parentID, parentName := fields[unitFieldParentID], fields[unitFieldParentName]
	for parentID != "" && len(chain) < maxTreeDepth {
		if seen[parentID] {
			// A cycle in the source data: stop, do not loop, do not invent.
			return reversed(chain)
		}
		seen[parentID] = true

		node := model.UnitNode{Dir3: parentID, Name: parentName}
		doc, found, err := st.Get(source.KindDir3Unit, parentID)
		if err == nil && found {
			node.Name = doc.Title
			node.InSnapshot = true
			ancestor := unitFields(doc.Body)
			parentID, parentName = ancestor[unitFieldParentID], ancestor[unitFieldParentName]
		} else {
			// Not in this snapshot: keep what the child declared and stop.
			parentID = ""
		}
		chain = append(chain, node)
	}
	return reversed(chain)
}

// reversed returns the chain from the root down. The walk builds it upwards
// because that is the direction the data points.
func reversed(chain []model.UnitNode) []model.UnitNode {
	out := make([]model.UnitNode, len(chain))
	for i, node := range chain {
		out[len(chain)-1-i] = node
	}
	return out
}
