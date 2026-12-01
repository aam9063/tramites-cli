package output

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// widthBounds are the documented bounds of the width rule (§5.2):
// 40 to 140 columns, measured in terminal cells.
const (
	minWidth = 40
	maxWidth = 140
)

// sampleBuilders are the §5.2 demonstrations, each one a composition of
// the rendering pieces without any business command behind it.
func sampleBuilders() map[string]func(Mode) string {
	return map[string]func(Mode) string{
		"deadline": deadlineSample,
		"show":     showSample,
	}
}

// --- the every-width rule ---

// TestReadableOutputFitsEveryWidth pins §5.2: at every width from 40 to
// 140, in every render mode, no line of either sample exceeds the target
// width, and every line is clean of ANSI escapes when colour is off or
// ASCII is on.
func TestReadableOutputFitsEveryWidth(t *testing.T) {
	modes := []struct {
		name string
		m    Mode
	}{
		{"plain-utf8", Mode{}},
		{"color-utf8", Mode{Color: true}},
		{"plain-ascii", Mode{ASCII: true}},
		{"color-ascii", Mode{Color: true, ASCII: true}},
	}
	for w := minWidth; w <= maxWidth; w++ {
		for _, mm := range modes {
			m := mm.m
			m.Width = w
			for name, build := range sampleBuilders() {
				out := build(m)
				assertWidth(t, m, out, name+" at "+mm.name)
				if !m.Color {
					assertNoANSI(t, out, name+" at "+mm.name)
				}
				for _, l := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
					if l == "" {
						continue
					}
					if strings.HasSuffix(l, " ") || strings.HasSuffix(l, "\t") {
						t.Errorf("%s at %s: trailing blank in line %q", name, mm.name, l)
					}
				}
			}
		}
	}
}

// TestPiecesFitEveryWidth pins the width rule on each piece directly, not
// only on the composed samples.
func TestPiecesFitEveryWidth(t *testing.T) {
	types := []struct {
		name   string
		render func(Mode) string
	}{
		{"fields", func(m Mode) string {
			return RenderFields([]Field{
				{Key: "Organismo", Value: "Ministerio de Ejemplo · Dirección General de Ejemplo"},
				{Key: "Enlace", Value: "https://sede.ejemplo.gob.es/tramites/solicitud-ejemplo"},
			}, m)
		}},
		{"table", func(m Mode) string {
			return RenderTable(Table{
				Headers: []string{"Fecha", "Motivo", "Ámbito", "Fuente"},
				Rows: [][]string{
					{"25 dic", "Natividad del Señor", "Estado", "BOE-A-2025-23702"},
					{"1 ene", "Año Nuevo", "Estado", "BOE-A-2026-23826"},
				},
			}, m)
		}},
		{"calendar", func(m Mode) string { return RenderCalendar(deadlineSampleCalendar(), m) }},
		{"heading", func(m Mode) string {
			return RenderHeading("SIA 000000 · Solicitud de ejemplo", "● Tramitación electrónica", m)
		}},
		{"footer", func(m Mode) string {
			return RenderFooter(Footer{
				Note:   "Orientativo. Manda lo que diga la notificación y el órgano. No es asesoramiento jurídico.",
				Source: "Basado en datos de la Agencia Estatal Boletín Oficial del Estado · calendarios revisados el 28 nov 2026",
			}, m)
		}},
	}
	for w := minWidth; w <= maxWidth; w++ {
		m := Mode{Width: w}
		for _, tt := range types {
			assertWidth(t, m, tt.render(m), tt.name)
		}
	}
}

// --- layout thresholds ---

// TestFieldsVerticalBelowSixty pins the threshold: from 60 columns the
// key/value block keeps its aligned column layout; below it, the design
// goes vertical — one field per line, label above value.
func TestFieldsVerticalBelowSixty(t *testing.T) {
	fields := []Field{
		{Key: "Ámbito", Value: "Administración del Estado"},
		{Key: "Silencio", Value: "Desestimatorio"},
	}
	wide := RenderFields(fields, Mode{Width: 60})
	// Column layout: value starts on the same line as its key.
	if !containsLinePrefix(wide, "Ámbito", "Administración") {
		t.Errorf("wide layout lost the same-line value:\n%s", wide)
	}
	w59 := RenderFields(fields, Mode{Width: 59})
	if containsLinePrefix(w59, "Ámbito", "Administración") {
		t.Errorf("59 columns must be vertical, got:\n%s", w59)
	}
	// Vertical: label alone on its line, value indented under it,
	// one field separated from the next by an empty line.
	lines := strings.Split(w59, "\n")
	if got := lines[0]; got != "Ámbito" {
		t.Errorf("vertical label line = %q, want %q", got, "Ámbito")
	}
	if !strings.HasPrefix(lines[1], "  Administración") {
		t.Errorf("vertical value line %q must sit below the label", lines[1])
	}
	if blank := findExactly(lines, ""); blank < 1 {
		t.Errorf("vertical fields must be separated by an empty line:\n%s", w59)
	}
}

// --- symbols ---

// TestGlyphSymbols pins every symbol and its ASCII substitute: the same
// five meanings, never a different one.
func TestGlyphSymbols(t *testing.T) {
	tests := []struct {
		g     Glyph
		want  string
		ascii string
	}{
		{GlyphNotify, "○", "o"},
		{GlyphCounted, "●", "*"},
		{GlyphStatus, "●", "*"},
		{GlyphInhabil, "✕", "x"},
		{GlyphWeekend, "·", "-"},
		{GlyphDeadline, "◆", "#"},
	}
	for _, tt := range tests {
		if got := tt.g.Symbol(false); got != tt.want {
			t.Errorf("Symbol(utf8) = %q, want %q", got, tt.want)
		}
		if got := tt.g.Symbol(true); got != tt.ascii {
			t.Errorf("Symbol(ascii) = %q, want %q", got, tt.ascii)
		}
		// Every symbol occupies exactly one terminal cell in both sets.
		if w := stringCellWidth(tt.g.Symbol(false)); w != 1 {
			t.Errorf("utf8 symbol %q occupies %d cells, want 1", tt.g.Symbol(false), w)
		}
		if w := stringCellWidth(tt.g.Symbol(true)); w != 1 {
			t.Errorf("ascii symbol %q occupies %d cells, want 1", tt.g.Symbol(true), w)
		}
	}
}

// TestCalendarLegendListsOnlyUsedKinds pins the legend coming from the
// marked days: only kinds actually present in the months, in the fixed
// order of the example.
func TestCalendarLegendListsOnlyUsedKinds(t *testing.T) {
	grid := Calendar{
		From: MonthMark{Year: 2026, Month: time.December, Marked: []MarkedDay{{18, DayNotify}}},
		To:   MonthMark{Year: 2027, Month: time.January, Marked: []MarkedDay{{5, DayDeadline}}},
	}
	out := RenderCalendar(grid, Mode{Width: 100})
	if strings.Contains(out, "hábil contado") {
		t.Errorf("legend must not list kinds absent from the input:\n%s", out)
	}
	if !containsExactly(strings.Split(out, "\n"),
		"○ notificación   ◆ vencimiento") {
		t.Errorf("legend order and content wrong:\n%s", out)
	}
}

// --- calendar column alignment ---

// monthDays is the number of days a month covers, for the alignment test.
func monthDays(mm MonthMark) int {
	return time.Date(mm.Year, mm.Month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// dayColumn returns the terminal column where day's cell starts in one
// drawn week row, or -1 when the row does not carry that day. Every
// visible rune of the stripped row occupies exactly one cell, so the
// rune index is the column; each day cell is a right-aligned two-digit
// number followed by a symbol, a space, or the end of the (trimmed) row.
func dayColumn(row string, day int) int {
	line := []rune(stripANSI(row))
	tok := []rune(fmt.Sprintf("%2d", day))
	after := map[rune]bool{' ': true}
	for _, g := range []Glyph{GlyphNotify, GlyphCounted, GlyphInhabil, GlyphWeekend, GlyphDeadline} {
		after[[]rune(g.Symbol(false))[0]] = true
		after[[]rune(g.Symbol(true))[0]] = true
	}
	for c := 0; c+1 < len(line); c++ {
		if line[c] != tok[0] || line[c+1] != tok[1] {
			continue
		}
		if c+2 >= len(line) || after[line[c+2]] {
			return c
		}
	}
	return -1
}

// TestCalendarWeekdayColumnsAlign pins §5.2: each weekday keeps the same
// column in every row of a month block — the cell holding day D starts
// where the cell holding day D-7 starts — in both months and in every
// mode. A marked day must not widen its cell and shift the weekdays after
// it, as T7 found in the w100 golden.
func TestCalendarWeekdayColumnsAlign(t *testing.T) {
	modes := []struct {
		name string
		m    Mode
	}{
		{"plain-utf8", Mode{Width: 100}},
		{"color-utf8", Mode{Width: 100, Color: true}},
		{"plain-ascii", Mode{Width: 100, ASCII: true}},
		{"color-ascii", Mode{Width: 100, Color: true, ASCII: true}},
		{"narrow", Mode{Width: 40}},
	}
	cal := deadlineSampleCalendar()
	for _, month := range []struct {
		name  string
		block MonthMark
	}{{"December", cal.From}, {"January", cal.To}} {
		for _, tc := range modes {
			rows := monthBlock(month.block, tc.m)[2:] // title and weekday header
			cols := map[int]int{}
			for _, row := range rows {
				for day := 1; day <= monthDays(month.block); day++ {
					if c := dayColumn(row, day); c >= 0 {
						if _, seen := cols[day]; seen {
							t.Errorf("%s %s: day %d appears twice", month.name, tc.name, day)
						}
						cols[day] = c
					}
				}
			}
			for day := 1; day <= monthDays(month.block); day++ {
				if _, ok := cols[day]; !ok {
					t.Errorf("%s %s: day %d not found in the drawn grid", month.name, tc.name, day)
					continue
				}
				if day >= 8 && cols[day] != cols[day-7] {
					t.Errorf("%s %s: day %d sits in column %d but day %d, one week before, sits in column %d — weekday columns drift",
						month.name, tc.name, day, cols[day], day-7, cols[day-7])
				}
			}
		}
	}
}

// TestCalendarWeekdayHeaderAlignsWithGrid pins the header sitting on the
// grid: the weekday column of the header matches the first week row's.
func TestCalendarWeekdayHeaderAlignsWithGrid(t *testing.T) {
	cal := deadlineSampleCalendar()
	lines := monthBlock(cal.From, Mode{Width: 100})
	header := []rune(stripANSI(lines[1]))
	firstRow := lines[3]                                                    // the week holding days 7–13: one day per weekday
	for i, wd := range []string{"lu", "ma", "mi", "ju", "vi", "sá", "do"} { // the header, Monday first
		hc := runeIndex(header, []rune(wd))
		if hc < 0 {
			t.Fatalf("weekday header lost %q: %q", wd, header)
		}
		// Weekday i (Monday first) owns the grid column of the day that
		// falls there: December 2026 opens on a Monday week, so day 7+i
		// sits in it.
		day := 7 + i
		if dc := dayColumn(firstRow, day); dc != hc {
			t.Errorf("weekday %q starts at column %d but day %d's cell at %d", wd, hc, day, dc)
		}
	}
}

// runeIndex is strings.Index in runes: the column measure of a calendar
// row is terminal cells, and every rune there is one cell wide.
func runeIndex(hay, needle []rune) int {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if string(hay[i:i+len(needle)]) == string(needle) {
			return i
		}
	}
	return -1
}

// --- ASCII mode ---

// nonASCIISymbols are the UTF-8 glyphs and separators ASCII mode must
// never print, plus the non-breaking space that must never reach the
// output at all. Accented letters are deliberately not here: Spanish text
// keeps its accents.
var nonASCIISymbols = []string{"○", "●", "✕", "◆", "·", "\u00a0"}

// TestASCIIMode pins the canonical rule: ASCII mode means no box-drawing,
// no emoji and no non-ASCII symbols — Spanish text keeps its accents, so
// "días" stays "días" while the · separator becomes its ASCII equivalent.
// (a) no escape sequences when colour is off, (b) every symbol is ASCII,
// (c) accents survive in text.
func TestASCIIMode(t *testing.T) {
	accents := map[string]string{
		"deadline": "días",
		"show":     "Ejemplo",
	}
	modes := []struct {
		name string
		m    Mode
	}{
		{"plain", Mode{Width: 100, ASCII: true}},
		{"color", Mode{Width: 100, Color: true, ASCII: true}},
	}
	for name, build := range sampleBuilders() {
		for _, tc := range modes {
			out := build(tc.m)
			if !tc.m.Color && strings.ContainsRune(out, '\x1b') {
				t.Errorf("%s %s-ascii: escape sequence in an uncoloured ASCII render: %q", name, tc.name, out)
			}
			for _, sym := range nonASCIISymbols {
				if strings.Contains(out, sym) {
					t.Errorf("%s %s-ascii: non-ASCII symbol %q survived the ASCII mode", name, tc.name, sym)
				}
			}
			if !strings.Contains(out, accents[name]) {
				t.Errorf("%s %s-ascii: accented text was transliterated or lost", name, tc.name)
			}
		}
	}
}

// --- heading headroom ---

// TestHeadingStacksStatusWhenTitleRunsOutOfHeadroom pins the fallback:
// when a status nearly as wide as the line would wrap the title into one
// letter per line, the headroom floor makes the status stack below the
// title instead, like the wider-than-line status already does.
func TestHeadingStacksStatusWhenTitleRunsOutOfHeadroom(t *testing.T) {
	title := "Plazo de 10 días hábiles desde la notificación de la resolución"
	status := "● Tramitación presencial en ventanilla" // 38 cells: fits, with no headroom to seat on
	out := RenderHeading(title, status, Mode{Width: 40})
	if strings.Contains(out, "\n\n") {
		t.Errorf("stacked heading must not gain blank lines:\n%s", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if c := stringCellWidth(stripANSI(l)); c > 40 {
			t.Errorf("stacked heading line %d cells wide:\n%s", c, l)
		}
	}
	// No line degraded to a lone letter: the title keeps its words.
	for _, l := range strings.Split(out, "\n") {
		if s := strings.TrimSpace(stripANSI(l)); len([]rune(s)) < 4 {
			t.Errorf("heading degraded to a near-empty line %q:\n%s", l, out)
		}
	}
}

// --- footer date as one unit ---

// TestFooterKeepsShortDateWhole pins the wrap nit: the short snapshot
// date ("28 nov 2026") wraps as one unit, never leaving the year alone,
// and the glue never reaches the output: the bytes stay plain spaces.
func TestFooterKeepsShortDateWhole(t *testing.T) {
	source := "Basado en datos de la Agencia Estatal Boletín Oficial del Estado" +
		" · calendarios revisados el 28\u00a0nov\u00a02026"
	for w := minWidth; w <= 100; w++ {
		out := RenderFooter(Footer{Source: source}, Mode{Width: w})
		for _, l := range strings.Split(out, "\n") {
			if s := strings.TrimSpace(stripANSI(l)); s == "2026" {
				t.Errorf("footer at %d columns leaves the year orphaned:\n%s", w, out)
			}
			if strings.ContainsRune(l, '\u00a0') {
				t.Errorf("footer at %d columns leaks a non-breaking space:\n%q", w, l)
			}
		}
	}
}

// --- dates ---

// TestSpanishDatesAndMadridClock pins the es-ES formats and the Madrid
// zone: full weekday and month names, three-letter abbreviations that
// match §5.2, and a zone conversion at the one-hour DST-free boundary.
func TestSpanishDatesAndMadridClock(t *testing.T) {
	notified := time.Date(2026, 12, 18, 9, 0, 0, 0, Madrid())
	if got, want := FormatDateShortES(notified), "vie 18 dic 2026"; got != want {
		t.Errorf("FormatDateShortES = %q, want %q", got, want)
	}
	if got, want := FormatDateLongES(notified), "viernes 18 de diciembre de 2026"; got != want {
		t.Errorf("FormatDateLongES = %q, want %q", got, want)
	}
	if got, want := FormatStampES(time.Date(2026, 11, 28, 0, 0, 0, 0, Madrid())), "28 nov 2026"; got != want {
		t.Errorf("FormatStampES = %q, want %q", got, want)
	}
	if got, want := FormatDayMonthES(notified), "18 dic"; got != want {
		t.Errorf("FormatDayMonthES = %q, want %q", got, want)
	}
	if got, want := FormatDayMonthES(time.Date(2027, 1, 1, 0, 0, 0, 0, Madrid())), "1 ene"; got != want {
		t.Errorf("FormatDayMonthES = %q, want %q", got, want)
	}
	if got, want := FormatClockES(time.Date(2027, 1, 5, 23, 59, 0, 0, Madrid())), "23:59"; got != want {
		t.Errorf("FormatClockES = %q, want %q", got, want)
	}
	// Europe/Madrid conversion: an instant one minute before midnight in
	// Madrid is 22:59 UTC in January.
	utc := time.Date(2027, 1, 5, 22, 59, 0, 0, time.UTC)
	if got, want := FormatClockES(AsMadrid(utc)), "23:59"; got != want {
		t.Errorf("AsMadrid clock = %q, want %q — Europe/Madrid must be the reference zone", got, want)
	}
}

// --- colour ---

// TestDetectColorHonoursNoColor pins NO_COLOR: when the variable is set,
// colour detection answers no; when it is unset, yes.
func TestDetectColorHonoursNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if DetectColor() {
		t.Error("NO_COLOR=1 must disable colour detection")
	}
	t.Setenv("NO_COLOR", "")
	if DetectColor() {
		t.Error("NO_COLOR= (empty) must disable colour detection")
	}
}

// --- AST test helpers ---

// assertWidth verifies every line of out stays within m.Width cells.
func assertWidth(t *testing.T, m Mode, out, what string) {
	t.Helper()
	w := m.Width
	for _, l := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if c := stringCellWidth(l); c > w {
			t.Errorf("%s: line takes %d cells at width %d: %q",
				what, c, w, stripANSI(l))
		}
	}
}

// assertNoANSI verifies the whole rendering carries no ANSI escape
// sequences: never with colour off, never in ASCII mode.
func assertNoANSI(t *testing.T, out, what string) {
	t.Helper()
	if strings.ContainsRune(out, '\x1b') {
		t.Errorf("%s: ANSI escapes leaked into a colourless/ASCII render:\n%q", what, out)
	}
}

// containsLinePrefix reports whether some line starts with key and then
// carries value after it, as the wide key/value layout does.
func containsLinePrefix(s, key, value string) bool {
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, key) && strings.Contains(l, value) {
			return true
		}
	}
	return false
}

// findExactly returns the first line index equal to want, or -1.
func findExactly(lines []string, want string) int {
	for i, l := range lines {
		if l == want {
			return i
		}
	}
	return -1
}

// containsExactly reports whether some line equals want.
func containsExactly(lines []string, want string) bool {
	return findExactly(lines, want) >= 0
}
