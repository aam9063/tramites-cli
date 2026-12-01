package model

// The unit payload (UNIT-01): what `unit show --json` and `unit tree --json`
// serve, and what the `ver_unidad` MCP tool answers. Its keys are disjoint from
// the deadline, calendar and data payloads', because every payload travels
// anonymously at the top level of the one envelope (docs/ARRANQUE.md §6.1). The
// state of the unit is `state`, not `status`: the deadline payload owns `status`.

// UnitPayload carries one organic unit as the DIR3 listing transcribes it, plus
// its place in the hierarchy.
type UnitPayload struct {
	// Dir3 is C_ID_UD_ORGANICA verbatim: the unit's identifier.
	Dir3 string `json:"dir3"`
	// Name is C_DNM_UD_ORGANICA verbatim.
	Name string `json:"name"`
	// Level is N_NIVEL_JERARQUICO verbatim.
	Level string `json:"level,omitempty"`
	// Administration is C_ID_NIVEL_ADMON verbatim, never translated (P-04).
	Administration string `json:"administration,omitempty"`
	// EntityType is C_ID_TIPO_ENT_PUBLICA verbatim; its meaning is not verified.
	EntityType string `json:"entity_type,omitempty"`
	// State is C_ID_ESTADO verbatim. Do not normalise it (P-04).
	State string `json:"state,omitempty"`
	// OfficialSince is D_VIG_ALTA_OFICIAL verbatim.
	OfficialSince string `json:"official_since,omitempty"`
	// TaxID is NIF_CIF verbatim.
	TaxID string `json:"tax_id,omitempty"`
	// Parent is the immediately superior unit, as this record names it.
	Parent *UnitRef `json:"parent,omitempty"`
	// Root is the principal unit of the branch, as this record names it.
	Root *UnitRef `json:"root,omitempty"`
	// EDP is the EDP principal unit this record points at, when it declares one.
	EDP *UnitRef `json:"edp,omitempty"`
	// Tree is the hierarchy from the root down to this unit, only when the caller
	// asked for it. A node whose record is not in the snapshot says so instead of
	// being dropped or invented.
	Tree []UnitNode `json:"tree,omitempty"`
}

// UnitRef names a related unit as the record carries it: the identifier and the
// denomination written beside it, never a lookup.
type UnitRef struct {
	Dir3 string `json:"dir3"`
	Name string `json:"name,omitempty"`
}

// UnitNode is one step of the tree. InSnapshot is false when this snapshot does
// not hold the unit's record — the node keeps the name its child declared and the
// tree stops there rather than claiming a hierarchy it cannot show.
type UnitNode struct {
	Dir3       string `json:"dir3"`
	Name       string `json:"name,omitempty"`
	InSnapshot bool   `json:"in_snapshot"`
}
