package cli

import (
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
)

// renderDeadline assembles the readable page of the §5.2 example from the
// CORE-01 pieces: the heading, the drawn two-month calendar with its
// legend, the Vence block, the table of skipped days with the resolution
// that declares each one, and the provenance footer. It renders what the
// engine computed and nothing else.
func renderDeadline(res app.DeadlineResult, m output.Mode) string {
	heading := output.RenderHeading(
		"Plazo · "+unitPhrase(res)+" desde el "+output.FormatDateShortES(res.From)+
			" · "+scopesTitle(res.Input.Scopes), "", m)

	body := m
	body.Indent = 2

	var blocks []string
	blocks = append(blocks, heading)
	blocks = append(blocks, output.RenderCalendar(deadlineCalendar(res), body))
	blocks = append(blocks, output.RenderFields(deadlineFields(res, body), body))
	if len(res.Skipped) > 0 {
		blocks = append(blocks,
			output.RenderSection("Inhábiles saltados dentro del plazo:", body),
			output.RenderTable(skippedRows(res), narrowIndent(body, 2)))
	} else {
		blocks = append(blocks,
			output.RenderSection("Inhábiles saltados dentro del plazo:", body),
			output.RenderFields([]output.Field{{Key: "", Value: "Ninguno dentro del plazo."}},
				narrowIndent(body, 2)))
	}
	if len(res.Warnings) > 0 {
		blocks = append(blocks, engineWarningBlocks(res, body)...)
	}
	blocks = append(blocks, output.RenderFooter(deadlineFooter(res), m))
	return joinBlocks(blocks...)
}

// engineWarningBlocks carries the engine's own notices verbatim (REF-08:
// a computation under --assume-no-holidays is never silent), below the
// Vence block, wrapped to the width. The command owns neither the text
// nor its code: it prints what internal/app returned.
func engineWarningBlocks(res app.DeadlineResult, m output.Mode) []string {
	fields := make([]output.Field, 0, len(res.Warnings))
	for _, w := range res.Warnings {
		fields = append(fields, output.Field{Value: w})
	}
	return []string{
		output.RenderSection("Avisos:", m),
		output.RenderFields(fields, narrowIndent(m, 2)),
	}
}

// unitPhrase renders the deadline into the heading's Spanish grammar:
// "10 días hábiles", "1 mes". The CLI's unit vocabulary stays on the
// flags (S2); this is the phrase of the readable output only.
func unitPhrase(res app.DeadlineResult) string {
	number := trimInt(res.Input.Amount)
	switch res.Input.Unit {
	case "business_days":
		return number + esUnit(res.Input.Amount, "día hábil", "días hábiles")
	case "calendar_days":
		return number + esUnit(res.Input.Amount, "día natural", "días naturales")
	case "months":
		return number + esUnit(res.Input.Amount, "mes", "meses")
	case "years":
		return number + esUnit(res.Input.Amount, "año", "años")
	}
	return number + " " + res.Input.Unit // unreachable through Deadline's own validation
}

// trimInt is the small formatter of the heading.
func trimInt(n int) string {
	if n < 0 {
		return "-" + trimInt(-n)
	}
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func esUnit(n int, one, many string) string {
	if n == 1 {
		return " " + one
	}
	return " " + many
}

// scopesTitle joins the Spanish display names of the requested
// territories, "Estado + Comunitat" style, for the heading.
func scopesTitle(tokens []string) string {
	names := make([]string, 0, len(tokens))
	for _, t := range tokens {
		names = append(names, app.TerritoryName(t))
	}
	return strings.Join(names, " + ")
}

// deadlineCalendar turns the engine's walk into the drawn calendar: the
// month of the notification plus the month of the deadline, every marked
// day carrying the meaning the §5.2 legend shows.
func deadlineCalendar(res app.DeadlineResult) output.Calendar {
	from := monthOf(res.From)
	to := from
	if res.HasDeadline {
		to = monthOf(res.Deadline)
	}
	return output.Calendar{From: markedMonth(from, res), To: markedMonth(to, res)}
}

func monthOf(t time.Time) output.MonthMark {
	return output.MonthMark{Year: t.Year(), Month: t.Month()}
}

// markedMonth marks the days of one month: the notification day, the
// skipped days with their motive's symbol and the deadline highlighted;
// inside the day units' span every counted day is marked too.
func markedMonth(mm output.MonthMark, res app.DeadlineResult) output.MonthMark {
	skipped := make(map[time.Time]string, len(res.Skipped))
	for _, row := range res.Skipped {
		skipped[row.Date] = row.Motive
	}
	days := time.Date(mm.Year, mm.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	for d := 1; d <= days; d++ {
		t := time.Date(mm.Year, mm.Month, d, 0, 0, 0, 0, time.UTC)
		var kind output.DayKind
		switch {
		case sameDay(t, res.From):
			kind = output.DayNotify
		case res.HasDeadline && sameDay(t, res.Deadline):
			kind = output.DayDeadline
		default:
			if motive, ok := skipped[t]; ok {
				kind = output.DayInhabil
				if motive == "weekend" {
					kind = output.DayWeekend
				}
			} else if res.CountedUnit && withinCountedSpan(t, res) {
				kind = output.DayCounted
			}
		}
		if kind != output.DayPlain {
			mm.Marked = append(mm.Marked, output.MarkedDay{Day: d, Kind: kind})
		}
	}
	return mm
}

func sameDay(a, b time.Time) bool {
	return a.Equal(b)
}

// withinCountedSpan returns true when t lies between StartsOn and Deadline:
// every civil day in that span was counted by one of the day units.
func withinCountedSpan(t time.Time, res app.DeadlineResult) bool {
	if !res.HasDeadline {
		return false
	}
	return !t.Before(res.StartsOn) && !t.After(res.Deadline)
}

// deadlineFields builds the Vence block of the example: the deadline and
// the count explanation of the unit. The "(hasta las 23:59 en
// presentación electrónica)" clause of the invented §5.2 sample is
// deliberately not printed: no transcribed rule fixes a cut-off hour for
// a day deadline, and printing one would invent a rule.
func deadlineFields(res app.DeadlineResult, m output.Mode) []output.Field {
	value := output.FormatDateLongES(res.Deadline)
	if mark := provisionalMark(res); mark != "" {
		value += " " + mark
	}
	return []output.Field{
		{Key: "Vence:", Value: value},
		{Key: "", Value: countExplanation(res, m)},
	}
}

// provisionalMark is the reader-facing mark of a status that is not a
// plain computation (REF-08: the --assume-no-holidays exit). It prints
// the engine's own token — never a paraphrase — on the Vence line, where
// a reader cannot miss it; a computed result carries nothing, so every
// page of today keeps its bytes.
func provisionalMark(res app.DeadlineResult) string {
	switch res.Status {
	case "computed", "computed_with_external_rule", "":
		return ""
	default:
		return "(" + res.Status + ")"
	}
}

// countExplanation explains the count in one sentence per unit: the rule
// and, for business days, where the first counted day actually began
// (art. 30.3 starts the count on the day after the event, but that day
// can be non-working itself, as the §5.2 walk shows: the count proper
// runs from the first working day).
func countExplanation(res app.DeadlineResult, m output.Mode) string {
	switch res.Input.Unit {
	case "business_days":
		return "Se cuenta desde el día siguiente a la notificación (art. 30.3); " +
			"el primer día hábil es el " + output.FormatDateShortES(firstCountedDay(res)) + "."
	case "calendar_days":
		return "Se cuenta desde el día siguiente a la notificación (art. 30.3); " +
			"cuentan todos los días naturales, también sábados y domingos (art. 30.2)."
	case "months":
		return "El plazo vence el mismo día del mes de la notificación (art. 30.4); " +
			"si ese día no existe en el mes de vencimiento, vence el último día del mes" +
			" (art. 30.4). El cómputo arranca el día siguiente (art. 30.3) y un vencimiento" +
			" que cae en día inhábil pasa al siguiente hábil (art. 30.5)."
	case "years":
		return "El plazo vence el mismo día del año de la notificación (art. 30.4); " +
			"si ese día no existe en el año de vencimiento, vence el último día del mes" +
			" (art. 30.4). El cómputo arranca el día siguiente (art. 30.3) y un vencimiento" +
			" que cae en día inhábil pasa al siguiente hábil (art. 30.5)."
	}
	return ""
}

// firstCountedDay is where a business-day count really starts running:
// StartsOn, advanced past the skipped days until the first working day.
func firstCountedDay(res app.DeadlineResult) time.Time {
	skipped := make(map[time.Time]bool, len(res.Skipped))
	for _, row := range res.Skipped {
		skipped[row.Date] = true
	}
	day := res.StartsOn
	for skipped[day] {
		day = day.AddDate(0, 0, 1)
	}
	return day
}

// skippedRows is the table of the example: date, motive, territory and
// the provenance each day's citation needs.
func skippedRows(res app.DeadlineResult) output.Table {
	tb := output.Table{Headers: []string{"Fecha", "Motivo", "Ámbito", "Fuente"}}
	for _, row := range res.Skipped {
		tb.Rows = append(tb.Rows, []string{
			output.FormatDayMonthES(row.Date),
			row.Reason,
			row.Scope,
			row.Source,
		})
	}
	return tb
}

// deadlineFooter is the provenance ending: the orientative notice, the
// attribution the sources demand, verbatim, and the transcription stamp.
func deadlineFooter(res app.DeadlineResult) output.Footer {
	source := strings.Join(res.AttributionLines, " · ")
	if !res.DataAsOfTime.IsZero() {
		source += " · calendarios revisados el " + output.FormatStampES(res.DataAsOfTime)
	}
	return output.Footer{
		Note: "Orientativo. Manda lo que diga la notificación y el órgano." +
			" No es asesoramiento jurídico.",
		Source: source,
	}
}

// narrowIndent returns the mode with extra leading indent, within the
// width the line can carry (the CORE-01 helper of the samples).
func narrowIndent(m output.Mode, indent int) output.Mode {
	m.Indent = m.Indent + indent
	if m.Indent > m.Width-1 {
		m.Indent = m.Width - 1
	}
	return m
}

// joinBlocks pieces blocks together with one empty line between them.
func joinBlocks(blocks ...string) string {
	nonEmpty := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if strings.TrimSpace(b) != "" {
			nonEmpty = append(nonEmpty, b)
		}
	}
	return strings.Join(nonEmpty, "\n\n")
}
