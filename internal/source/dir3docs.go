package source

// The document builders of the DIR3 import and the write phase. Every
// record of a parsed distribution becomes one store document — title the
// denomination, body the remaining columns one per line with the recorded
// field names, and every value verbatim (P-04), empty cells included.
// Nothing here invents, renames or drops a column.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/source/dir3"
	"github.com/aam9063/tramites-cli/internal/store"
)

// dir3Field is one stored column: the recorded field name and the
// verbatim cell text.
type dir3Field struct {
	name  string
	value string
}

// dir3Body renders the stored columns of one record: one line per field,
// in the order of the listing. Empty values keep their line: the absent
// cell is part of the record, and the next import of the same file must
// produce the exact same body with or without content in it.
func dir3Body(fields []dir3Field) string {
	var b strings.Builder
	for i, f := range fields {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(f.name)
		b.WriteString(": ")
		b.WriteString(f.value)
	}
	return b.String()
}

// rejectIDless refuses a record whose identifying column is empty: it
// would be stored under an invented id or not at all, which is exactly
// the choice the import never takes. The verdict is source_changed: a
// listing with unidentifiable rows no longer matches its recorded shape.
func rejectIDless(kind, id string) error {
	if id != "" {
		return nil
	}
	return errs.SourceChanged(
		fmt.Sprintf("DIR3: a %s record carries an empty external id", kind),
		sourceChangedHint())
}

// unitsToDocs maps the organic units of one parsed listing into
// documents. The external id is the unit's C_ID_UD_ORGANICA verbatim; the
// hierarchy travels unchanged in the parent and root columns, to be
// reconstructed by its readers, never filled in here.
func unitsToDocs(units []dir3.OrganicUnit) ([]store.Document, error) {
	docs := make([]store.Document, 0, len(units))
	for _, u := range units {
		if err := rejectIDless(KindDir3Unit, u.ID); err != nil {
			return nil, err
		}
		docs = append(docs, store.Document{
			Kind:       KindDir3Unit,
			ExternalID: u.ID,
			Title:      u.Denomination,
			Body: dir3Body([]dir3Field{
				{"C_ID_NIVEL_ADMON", u.AdministrationLevelID},
				{"C_ID_TIPO_ENT_PUBLICA", u.EntityTypeID},
				{"N_NIVEL_JERARQUICO", u.HierarchicalLevel},
				{"C_ID_DEP_UD_SUPERIOR", u.SuperiorUnitID},
				{"C_DNM_UD_ORGANICA (superior)", u.SuperiorUnitName},
				{"C_ID_DEP_UD_PRINCIPAL", u.PrincipalUnitID},
				{"C_DNM_UD_ORGANICA (principal)", u.PrincipalUnitName},
				{"B_SW_DEP_EDP_PRINCIPAL", u.EDPFlag},
				{"C_ID_DEP_EDP_PRINCIPAL", u.EDPUnitID},
				{"EDP.C_DNM_UD_ORGANICA", u.EDPUnitName},
				{"C_ID_ESTADO", u.StateID},
				{"D_VIG_ALTA_OFICIAL", u.OfficialCreationDate},
				{"NIF_CIF", u.TaxID},
			}),
		})
	}
	return docs, nil
}

// ugepsToDocs maps the UGEP of one parsed listing into documents. The
// external id is C_ID_UNIDAD verbatim; the state comes from the split
// fused cell (ugep.go), the denomination from its own never-fused column.
func ugepsToDocs(units []dir3.ManagementUnit) ([]store.Document, error) {
	docs := make([]store.Document, 0, len(units))
	for _, u := range units {
		if err := rejectIDless(KindDir3UGEP, u.ID); err != nil {
			return nil, err
		}
		docs = append(docs, store.Document{
			Kind:       KindDir3UGEP,
			ExternalID: u.ID,
			Title:      u.Denomination,
			Body: dir3Body([]dir3Field{
				{"C_ID_NIVEL_ADMINISTRACION", u.AdministrationLevelID},
				{"C_ID_UNIDAD_RESPONSABLE", u.ResponsibleUnitID},
				{"C_ID_ESTADO", u.StateID},
				{"D_VIG_CREACION", u.CreationDate},
				{"NIF_CIF", u.TaxID},
			}),
		})
	}
	return docs, nil
}

// servicesToDocs maps the service-code catalog into documents: the code
// is both the external id and the identity of the row, the name the
// title. There are no other columns to store.
func servicesToDocs(services []dir3.OfficeService) ([]store.Document, error) {
	docs := make([]store.Document, 0, len(services))
	for _, s := range services {
		if err := rejectIDless(KindDir3Service, s.Code); err != nil {
			return nil, err
		}
		docs = append(docs, store.Document{
			Kind:       KindDir3Service,
			ExternalID: s.Code,
			Title:      s.Name,
			Body:       "",
		})
	}
	return docs, nil
}

// writeDir3 installs one run's parsed content in the store: the upserts
// of every document, the deletions of the ids no longer present in the
// run and, when the caller stamps the run, the snapshot stamp — all inside
// one transaction. A write failure anywhere discards the whole run and
// leaves the store exactly as it was, stamp included (REF-03).
func writeDir3(st *store.Store, list []dir3Source, stamp string, declared int) (Dir3ImportStats, error) {
	var stats Dir3ImportStats

	// The ids present in this run, per kind — the deletion set is the
	// difference they define against the stored content they replace.
	present := map[string]map[string]bool{}
	for _, src := range list {
		for _, doc := range src.docs {
			set, ok := present[doc.Kind]
			if !ok {
				set = map[string]bool{}
				present[doc.Kind] = set
			}
			set[doc.ExternalID] = true
		}
	}

	// The run owns only the kinds it produced documents for. The present
	// sets are read BEFORE the transaction (single-process CLI: the kinds
	// of DIR3 are not written by anything else mid-run) and the writes
	// themselves land in one atomic block.
	kinds := make([]string, 0, len(present))
	for kind := range present {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	stale := map[string][]string{}
	for _, kind := range kinds {
		stored, err := st.ExternalIDs(kind)
		if err != nil {
			return Dir3ImportStats{}, err
		}
		for _, id := range stored {
			if !present[kind][id] {
				stale[kind] = append(stale[kind], id)
			}
		}
	}

	// The stamp is composed here, from the counts of this very run, and written
	// inside the transaction: no caller can stamp a run with counts it does not
	// own, and the database cannot end up with data newer than its stamp
	// (REF-03).
	var snapshot *store.Snapshot
	if stamp != "" {
		deleted := 0
		for _, kind := range kinds {
			deleted += len(stale[kind])
		}
		snapshot = &store.Snapshot{
			UpdatedAt:        stamp,
			Files:            len(list),
			Deleted:          deleted,
			DeclaredUnparsed: declared,
		}
	}

	err := st.Update(func(w store.Writable) error {
		for _, src := range list {
			for _, doc := range src.docs {
				if err := w.Put(doc); err != nil {
					return err
				}
			}
		}
		for _, kind := range kinds {
			for _, id := range stale[kind] {
				if err := w.Delete(kind, id); err != nil {
					return err
				}
			}
		}
		if snapshot != nil {
			if err := w.PutSnapshot(*snapshot); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Dir3ImportStats{}, err
	}

	// The counts come from the same document lists the transaction just
	// wrote; no second look into the database is needed.
	for _, src := range list {
		stats.Files++
		for _, doc := range src.docs {
			switch doc.Kind {
			case KindDir3Unit:
				stats.Units++
			case KindDir3UGEP:
				stats.UGEPCount++
			case KindDir3Service:
				stats.Services++
			}
		}
	}
	for _, kind := range kinds {
		stats.Deleted += len(stale[kind])
	}
	return stats, nil
}
