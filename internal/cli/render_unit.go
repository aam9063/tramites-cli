package cli

import (
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/model"
	"github.com/aam9063/tramites-cli/internal/output"
)

// renderUnit assembles the readable page both unit commands serve (UNIT-01
// T4) from the CORE-01 pieces, like the calendar and data pages: the heading
// with the unit's identity, the block of transcribed fields, the hierarchy
// table only when the tree was asked for, and the provenance footer. It
// renders what the use case produced and computes nothing (T2 rule).
func renderUnit(res app.UnitResult, m output.Mode) string {
	heading := output.RenderHeading(
		"Unidad · "+res.Payload.Name, "Dir3 "+res.Payload.Dir3, m)

	body := m
	body.Indent = 2

	var blocks []string
	blocks = append(blocks, heading, output.RenderFields(unitFields(res.Payload), body))
	if len(res.Payload.Tree) > 0 {
		blocks = append(blocks,
			output.RenderSection("Jerarquía · de la raíz a la unidad:", body),
			output.RenderTable(unitTreeTable(res.Payload.Tree), narrowIndent(body, 2)))
	}
	blocks = append(blocks, output.RenderFooter(unitFooter(res), m))
	return joinBlocks(blocks...)
}

// unitFields is the record block: the identity and the columns the DIR3
// listing transcribes, verbatim, and the related units the record names. A
// column the listing does not carry is absent from the page, never a guess
// (P-04: the texts of the source are kept literal, the absent is null).
func unitFields(p model.UnitPayload) []output.Field {
	fields := []output.Field{
		{Key: "Dir3:", Value: p.Dir3},
		{Key: "Nombre:", Value: p.Name},
	}
	optional := []output.Field{
		{Key: "Nivel:", Value: p.Level},
		{Key: "Administración:", Value: p.Administration},
		{Key: "Tipo de entidad:", Value: p.EntityType},
		{Key: "Estado:", Value: p.State},
		{Key: "Alta oficial:", Value: p.OfficialSince},
		{Key: "NIF/CIF:", Value: p.TaxID},
		{Key: "Superior:", Value: unitRefPhrase(p.Parent)},
		{Key: "Principal:", Value: unitRefPhrase(p.Root)},
		{Key: "EDP:", Value: unitRefPhrase(p.EDP)},
	}
	for _, f := range optional {
		if f.Value != "" {
			fields = append(fields, f)
		}
	}
	return fields
}

// unitRefPhrase names a related unit as the record carries it: the
// denomination with the identifier beside it, never a lookup (UNIT-01: the
// engine reads by identifier, the page renders the declared names).
func unitRefPhrase(ref *model.UnitRef) string {
	if ref == nil {
		return ""
	}
	if ref.Name == "" {
		return ref.Dir3
	}
	return ref.Name + " (" + ref.Dir3 + ")"
}

// unitTreeTable renders the hierarchy from the root down to the unit, one
// row per step. A step this snapshot does not hold is named as absent, never
// hidden: the tree states the gap instead of filling it (UNIT-01).
func unitTreeTable(tree []model.UnitNode) output.Table {
	tb := output.Table{Headers: []string{"Dir3", "Unidad", "En la instantánea"}}
	for _, node := range tree {
		tb.Rows = append(tb.Rows, []string{
			node.Dir3,
			node.Name,
			unitSnapshotPhrase(node.InSnapshot),
		})
	}
	return tb
}

// unitSnapshotPhrase says whether this snapshot holds the step's record.
func unitSnapshotPhrase(in bool) string {
	if in {
		return "sí"
	}
	return "no · fuera de la instantánea"
}

// unitFooter closes the page: the citation the DIR3 source demands (the PAe
// formula of docs/fuentes.md#dir3), the snapshot day, and the fixed
// unaffiliation notice every data page carries.
func unitFooter(res app.UnitResult) output.Footer {
	citation := ""
	if len(res.Sources) > 0 {
		citation = res.Sources[0].Citation
	}
	stamp := ""
	if res.DataAsOf != "" {
		if day, err := time.Parse("2006-01-02", res.DataAsOf); err == nil {
			stamp = " · datos del " + output.FormatStampES(day)
		}
	}
	return output.Footer{
		Source: strings.TrimSpace(citation + stamp),
		Notice: "Proyecto independiente, sin vinculación con ninguna Administración.",
	}
}
