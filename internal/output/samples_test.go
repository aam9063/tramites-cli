package output

import (
	"strings"
	"time"
)

// The readable §5.2 samples used by the golden and width tests. They are
// demonstrations of the pieces with no business command behind them: the
// calendar input is explicit data, the texts are Spanish literals, and the
// dates are fixed times, never the wall clock.

// deadlineSamplePeriod: the notification date, the first working day and
// the deadline of the §5.2 example.
var (
	deadlineSampleNotified = time.Date(2026, time.December, 18, 9, 0, 0, 0, Madrid())
	deadlineSampleStart    = time.Date(2026, time.December, 21, 9, 0, 0, 0, Madrid())
	deadlineSampleDeadline = time.Date(2027, time.January, 5, 23, 59, 0, 0, Madrid())
)

// deadlineSampleCalendar is the example calendar as explicit input: every
// DayKind at least once, nothing computed or imported.
func deadlineSampleCalendar() Calendar {
	return Calendar{
		From: MonthMark{Year: 2026, Month: time.December, Marked: []MarkedDay{
			{18, DayNotify}, {19, DayWeekend}, {20, DayWeekend},
			{21, DayCounted}, {22, DayCounted}, {23, DayCounted}, {24, DayCounted},
			{25, DayInhabil}, {26, DayWeekend}, {27, DayWeekend},
			{28, DayCounted}, {29, DayCounted}, {30, DayCounted}, {31, DayCounted},
		}},
		To: MonthMark{Year: 2027, Month: time.January, Marked: []MarkedDay{
			{1, DayInhabil}, {2, DayWeekend}, {3, DayWeekend},
			{4, DayCounted}, {5, DayDeadline},
		}},
	}
}

// deadlineSample assembles the deadline example: heading, drawn calendar
// with its legend, the closing fields, the skipped-days table and the
// provenance footer. The body carries the two-space indent the §5.2
// example shows; the heading and the footer do not.
func deadlineSample(mode Mode) string {
	heading := RenderHeading(
		"Plazo · 10 días hábiles desde el "+FormatDateShortES(deadlineSampleNotified)+
			" · Estado + Comunitat Valenciana",
		"", mode)

	body := mode
	body.Indent = 2

	fields := RenderFields([]Field{
		{Key: "Vence:",
			Value: FormatDateLongES(deadlineSampleDeadline) +
				" (hasta las " + FormatClockES(deadlineSampleDeadline) + " en presentación electrónica)"},
		{Key: "",
			Value: "Se cuenta desde el día siguiente a la notificación (art. 30.3); " +
				"el primer día hábil es el " + FormatDateShortES(deadlineSampleStart) + "."},
	}, body)

	table := RenderTable(Table{
		Headers: []string{"Fecha", "Motivo", "Ámbito", "Fuente"},
		Rows: [][]string{
			{"25 dic", "Natividad del Señor", "Estado", "BOE-A-2025-23702"},
			{"1 ene", "Año Nuevo", "Estado", "BOE-A-2026-23826"},
		},
	}, narrowIndent(body, 4))

	footer := RenderFooter(Footer{
		Note: "Orientativo. Manda lo que diga la notificación y el órgano." +
			" No es asesoramiento jurídico.",
		Source: "Basado en datos de la Agencia Estatal Boletín Oficial del Estado" +
			" · calendarios revisados el 28\u00a0nov\u00a02026", // glue keeps the short date one unit when the line wraps
	}, mode)

	return joinBlocks(heading, RenderCalendar(deadlineSampleCalendar(), body), fields,
		RenderSection("Inhábiles saltados dentro del plazo:", body), table, footer)
}

// showSample assembles the §5.2 show example: heading with a status on the
// right, the record's key/value block and the provenance footer.
func showSample(mode Mode) string {
	heading := RenderHeading(
		"SIA 000000 · Solicitud de ejemplo",
		GlyphStatus.Symbol(mode.ASCII)+" Tramitación electrónica", mode)

	fields := RenderFields([]Field{
		{Key: "Organismo", Value: "Ministerio de Ejemplo · Dirección General de Ejemplo"},
		{Key: "Ámbito", Value: "Administración del Estado"},
		{Key: "Inicio", Value: "A solicitud del interesado"},
		{Key: "Silencio", Value: "Desestimatorio"},
		{Key: "Identificación", Value: "Cl@ve, certificado electrónico"},
		{Key: "Requisitos", Value: "Presentar el formulario de solicitud y la documentación" +
			" acreditativa del interés legítimo (texto literal de la fuente, con --full si es largo)."},
		{Key: "Normativa", Value: "Real Decreto 000/2026, de 2 de enero"},
		{Key: "Enlace", Value: "https://sede.ejemplo.gob.es/tramites/solicitud-ejemplo"},
	}, mode)

	footer := RenderFooter(Footer{
		Source: "Fuente: Punto de Acceso General (administracion.gob.es), SIA · datos del 27 nov 2026",
		Notice: "Proyecto independiente, sin vinculación con ninguna Administración.",
	}, mode)

	return joinBlocks(heading, fields, footer)
}

// narrowIndent returns a Mode like m but with the given extra indent,
// honouring the max indent the width can carry.
func narrowIndent(m Mode, indent int) Mode {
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
		if strings.TrimSpace(stripANSI(b)) != "" {
			nonEmpty = append(nonEmpty, b)
		}
	}
	return strings.Join(nonEmpty, "\n\n")
}
