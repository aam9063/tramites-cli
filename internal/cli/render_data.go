package cli

import (
	"fmt"
	"strings"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// renderData assembles the readable page both data commands serve from
// the CORE-01 pieces: the heading with the snapshot's age seated as its
// status, the block of state fields (when the snapshot was taken, what
// it holds, what the last download did), the warnings as plain lines,
// and the provenance footer with the citation the PAe demands. It
// renders what the use case produced and computes nothing (T2 rule).
func renderData(res app.DataResult, m output.Mode) string {
	title, status := dataTitle(res)
	heading := output.RenderHeading(title, status, m)

	body := m
	body.Indent = 2

	var blocks []string
	blocks = append(blocks, heading, output.RenderFields(dataFields(res, body), body))
	blocks = append(blocks, output.RenderFooter(dataFooter(res), m))
	return joinBlocks(blocks...)
}

// dataTitle is the heading pair: the title names the command's page and
// the dimmed status carries the age (P-06: the freshness is seen at a
// glance). A fresh update carries no status: its own "today" is in the
// fields.
func dataTitle(res app.DataResult) (title, status string) {
	switch res.Kind {
	case app.KindUpdate:
		return "Datos · instantánea actualizada", ""
	default:
		return "Datos · instantánea DIR3", ageBadge(res)
	}
}

// ageBadge is the heading status of the status page: "hoy", "ayer" or
// "hace N días".
func ageBadge(res app.DataResult) string {
	return agePhrase(res.AgeDays)
}

// dataFields is the state block: the snapshot stamps, what it holds and
// the last download's report, then every warning as a plain line.
func dataFields(res app.DataResult, m output.Mode) []output.Field {
	fields := []output.Field{
		{Key: "Actualizada:", Value: updatedPhrase(res)},
		{Key: "Contenido:", Value: heldPhrase(res)},
		{Key: "Última descarga:", Value: runPhrase(res)},
	}
	for _, w := range res.Warnings {
		fields = append(fields, output.Field{Key: "", Value: w.Message})
		if w.Hint != "" {
			fields = append(fields, output.Field{Key: "", Value: w.Hint})
		}
	}
	return fields
}

// updatedPhrase says when the snapshot was taken: "hoy a las 09:41 (30 nov 2026)",
// "ayer" the day after, "hace N días" beyond that, measured in Madrid
// civil days.
func updatedPhrase(res app.DataResult) string {
	clock := "a las " + output.FormatClockES(output.AsMadrid(res.Stamp))
	switch res.AgeDays {
	case 0:
		return "hoy " + clock + " (" + output.FormatStampES(res.Stamp) + ")"
	case 1:
		return "ayer " + clock + " (" + output.FormatStampES(res.Stamp) + ")"
	default:
		return agePhrase(res.AgeDays) + " (" + output.FormatDateShortES(res.Stamp) + " " + clock + ")"
	}
}

// agePhrase is the bare age in Madrid civil days.
func agePhrase(days int) string {
	switch days {
	case 0:
		return "hoy"
	case 1:
		return "ayer"
	default:
		return fmt.Sprintf("hace %d días", days)
	}
}

// heldPhrase is what the snapshot holds now: one line per record
// family, with the Spanish number grouping the figures need.
func heldPhrase(res app.DataResult) string {
	return esNumber(res.Units) + " unidades · " +
		esNumber(res.UGEPs) + " UGEP · " +
		esNumber(res.Services) + " servicios"
}

// runPhrase is what the last successful download did: the files it
// read, the records it dropped, and the six reference catalogs of the
// catalogue that no reader can parse (declared, never guessed).
func runPhrase(res app.DataResult) string {
	return fmt.Sprintf("%s distribuciones leídas · %s registros eliminados · %s declaradas sin lector",
		esNumber(res.Files), esNumber(res.Deleted), esNumber(res.DeclaredUnparsed))
}

// esNumber renders a count with the Spanish thousands separator, as the
// ordinary reading of a listing needs ("19.900").
func esNumber(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	return esNumber(n/1000) + "." + fmt.Sprintf("%03d", n%1000)
}

// dataFooter closes the page: the citation the source demands (the PAe
// formula of docs/fuentes.md#dir3), the snapshot day, and the fixed
// unaffiliation notice.
func dataFooter(res app.DataResult) output.Footer {
	source := res.Sources
	citation := ""
	if len(source) > 0 {
		citation = source[0].Citation
	}
	stamp := "datos del " + output.FormatStampES(res.Stamp)
	return output.Footer{
		Source: strings.TrimSpace(citation + " · " + stamp),
		Notice: "Proyecto independiente, sin vinculación con ninguna Administración.",
	}
}
