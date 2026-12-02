package output

import (
	"encoding/json"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// calendarMissingExample rebuilds the §6.3 example error with the message and
// hint the binary itself produces (captured 2026-12-02; AGENTS.md §6.4 keeps
// program messages in English).
func calendarMissingExample() errs.Error {
	return errs.CalendarMissing(
		"no non-working-day calendar is transcribed for 2028 in region:AN, so the engine cannot say whether 2028-01-11 is working",
		"The result is never guessed: no deadline is computed without the official calendar. Query a scope and a period the transcribed calendars cover, or wait for the calendar to be published and transcribed.")
}

// populatedEnvelope builds an envelope with every optional frame filled,
// so the schema paths for sources[] and warnings[] are really exercised.
func populatedEnvelope() model.Envelope {
	return model.Envelope{
		Meta: model.Meta{DataAsOf: "2027-01-15"},
		Sources: []model.Source{{
			Name:        "SIA",
			URL:         "https://www.administracionelectronica.gob.es/pae_Home",
			Citation:    "SIA (PAe), descarga en bloque",
			RetrievedAt: "2027-01-15T06:00:00+01:00",
			UpdatedAt:   "2027-01-14T00:00:00+01:00",
		}},
		Warnings: []model.Warning{{
			Code:    "stale_snapshot",
			Message: "the local snapshot is older than 30 days",
			Hint:    "tramites data update",
		}},
	}
}

// TestGoldenValidatesAgainstSchemas is the accept-side check: the golden
// files are only green when every schema in schemas/ validates the very
// bytes the renderer produced, not a hand-written summary of them.
func TestGoldenValidatesAgainstSchemas(t *testing.T) {
	success := loadSchema(t, "envelope.schema.json")
	failure := loadSchema(t, "error-envelope.schema.json")

	if err := validateAgainst(parseJSONValue(t, mustRenderEnvelope(t, model.Envelope{})), success); err != nil {
		t.Errorf("empty envelope violates envelope.schema.json: %v", err)
	}
	if err := validateAgainst(parseJSONValue(t, mustGolden(t, "envelope-empty.json")), success); err != nil {
		t.Errorf("envelope golden violates envelope.schema.json: %v", err)
	}

	e := calendarMissingExample()
	if err := validateAgainst(parseJSONValue(t, mustRenderError(t, e)), failure); err != nil {
		t.Errorf("calendar_missing envelope violates error-envelope.schema.json: %v", err)
	}
	if err := validateAgainst(parseJSONValue(t, mustGolden(t, "error-calendar-missing.json")), failure); err != nil {
		t.Errorf("error golden violates error-envelope.schema.json: %v", err)
	}

	// REF-01 (T4): the deadline golden is the real --json bytes of a real
	// case, regenerated from the binary path, so the §4.3 payload travels
	// validated against the schema, not a hand-written fixture.
	if err := validateAgainst(parseJSONValue(t, mustGolden(t, "cmd-deadline-envelope.json")), success); err != nil {
		t.Errorf("deadline envelope golden violates envelope.schema.json: %v", err)
	}
	// REF-08 (PR B): the provisional envelope is the real --json bytes of the
	// §3.6 emergency exit, so the status the contract gained travels
	// schema-checked beside the computed one it shares the object with.
	if err := validateAgainst(parseJSONValue(t, mustGolden(t, "cmd-deadline-assume-no-holidays-envelope.json")), success); err != nil {
		t.Errorf("provisional deadline envelope golden violates envelope.schema.json: %v", err)
	}
	// CMD-01b (T4): the calendar golden is the real --json bytes of the
	// whole AGE year 2026, regenerated from the binary path, so the
	// calendar payload travels validated against the schema beside the
	// deadline one it shares the object contract with.
	if err := validateAgainst(parseJSONValue(t, mustGolden(t, "cmd-calendar-envelope.json")), success); err != nil {
		t.Errorf("calendar envelope golden violates envelope.schema.json: %v", err)
	}
	// The populated calendar paths: an envelope with every calendar field
	// filled (a dual-scope year with conflict days and the weekly rule)
	// must validate too.
	if err := validateAgainst(parseJSONValue(t, mustRenderEnvelope(t, populatedCalendarEnvelope())), success); err != nil {
		t.Errorf("populated calendar envelope violates envelope.schema.json: %v", err)
	}
	// CMD-02a (T4): the data commands' goldens are the real --json bytes
	// of a fresh update and of a stale status, regenerated from the code
	// path, so the data payload travels validated against the schema
	// beside the other two payloads it shares the object contract with.
	for _, name := range []string{"cmd-data-update-envelope.json", "cmd-data-status-envelope.json"} {
		if err := validateAgainst(parseJSONValue(t, mustGolden(t, name)), success); err != nil {
			t.Errorf("%s violates envelope.schema.json: %v", name, err)
		}
	}
	// The populated data paths: an envelope with every data field filled
	// (the echo of --force beside the stamp and the counts) must too.
	if err := validateAgainst(parseJSONValue(t, mustRenderEnvelope(t, populatedDataEnvelope())), success); err != nil {
		t.Errorf("populated data envelope violates envelope.schema.json: %v", err)
	}
	// UNIT-01: the unit goldens are the real --json bytes of a show and of a
	// tree, so the unit payload travels validated against the schema beside
	// the three it shares the object contract with — including a tree whose
	// first step is declared by its child but absent from the snapshot.
	for _, name := range []string{"cmd-unit-show-envelope.json", "cmd-unit-tree-envelope.json"} {
		if err := validateAgainst(parseJSONValue(t, mustGolden(t, name)), success); err != nil {
			t.Errorf("%s violates envelope.schema.json: %v", name, err)
		}
	}
}

// populatedCalendarEnvelope is the calendar twin of populatedEnvelope:
// a dual-scope year with a conflict day and the weekly rule filled.
func populatedCalendarEnvelope() model.Envelope {
	env := model.Envelope{Meta: model.Meta{DataAsOf: "2026-11-30"}}
	env.CalendarPayload = &model.CalendarPayload{
		Year:   2026,
		Scopes: []string{"state", "region:AN"},
		Days: []model.CalendarDay{
			{Date: "2026-01-01", Motive: "holiday", Reason: "Día 1: Inhábil en todo el territorio nacional.", Source: "BOE-A-2025-23702"},
			{Date: "2026-01-03", Motive: "weekend", Reason: "Fin de semana", Source: "BOE-A-2025-23702 + BOJA-2025-187-26"},
			{Date: "2026-04-02", Motive: "scope_conflict", Reason: "Inhábil por conflicto de ámbitos (art. 30.6)", Source: "BOJA-2025-187-26"},
		},
		WeeklyNonWorking: []string{"saturday", "sunday"},
	}
	env.Sources = []model.Source{{
		Name:     "Resolución de 18 de noviembre de 2025, de la Secretaría de Estado de Función Pública",
		URL:      "https://www.boe.es/diario_boe/txt.php?id=BOE-A-2025-23702",
		Citation: "Fuente de los datos: Agencia Estatal Boletín Oficial del Estado (https://www.boe.es)",
	}}
	return env
}

// populatedDataEnvelope is the data twin of populatedCalendarEnvelope:
// a stamped snapshot with every CMD-02a field filled, the --force echo
// beside it, and the P-06 staleness warning travelling with it.
func populatedDataEnvelope() model.Envelope {
	env := model.Envelope{Meta: model.Meta{DataAsOf: "2026-10-16"}}
	trueVal := true
	env.DataPayload = &model.DataPayload{
		UpdatedAt:        "2026-10-16T09:41:00+02:00",
		AgeDays:          45,
		Files:            11,
		Units:            19900,
		UGEPs:            2400,
		Services:         15,
		Deleted:          3,
		DeclaredUnparsed: 6,
		Force:            &trueVal,
	}
	env.Sources = []model.Source{{
		Name:        "Directorio Común de Unidades Orgánicas y Oficinas (DIR3)",
		URL:         "https://administracionelectronica.gob.es/ctt/dir3",
		Citation:    "Origen de los datos: Agencia Estatal de Administración Digital del Ministerio para la Transformación Digital y de la Función Pública",
		RetrievedAt: "2026-10-16T09:41:00+02:00",
	}}
	env.Warnings = []model.Warning{{
		Code:    "stale_snapshot",
		Message: "La instantánea tiene más de 31 días (hace 45). Mira su frescura antes de usarla.",
		Hint:    "tramites data update",
	}}
	return env
}

// TestPopulatedEnvelopeValidatesAgainstSchema proves the array paths in
// the schema really fire: the golden only exercises empty arrays, so an
// envelope with every optional stamp filled must validate too.
func TestPopulatedEnvelopeValidatesAgainstSchema(t *testing.T) {
	success := loadSchema(t, "envelope.schema.json")
	if err := validateAgainst(parseJSONValue(t, mustRenderEnvelope(t, populatedEnvelope())), success); err != nil {
		t.Errorf("populated envelope violates envelope.schema.json: %v", err)
	}
}

// TestValidatorCatchesSchemaViolations keeps the hand-rolled validator
// honest: it must refuse at least one violation per keyword it implements,
// plus the exit-code set — including the code 3 that must never exist.
func TestValidatorCatchesSchemaViolations(t *testing.T) {
	success := loadSchema(t, "envelope.schema.json")
	failure := loadSchema(t, "error-envelope.schema.json")

	// deadlineEnvelope is a minimal valid v2 envelope with the §4.3
	// payload, addressed one field at a time by the violation cases.
	deadlineEnvelope := func(mutate func(map[string]any)) map[string]any {
		doc := map[string]any{
			"schema_version": json.Number("2"),
			"meta":           map[string]any{"not_affiliated": true},
			"input": map[string]any{
				"from": "2026-12-18", "amount": json.Number("10"), "unit": "business_days",
				"scopes": []any{"state"}, "extra_non_working": []any{},
			},
			"rule":      "Ley 39/2015, art. 30.2 y 30.4",
			"starts_on": "2026-12-21",
			"deadline":  "2027-01-05",
			"skipped":   []any{map[string]any{"date": "2026-12-25", "reason": "Inhábil en todo el territorio nacional.", "source": "BOE-A-2025-23702"}},
			"status":    "computed",
			"sources":   []any{},
			"warnings":  []any{},
		}
		mutate(doc)
		return doc
	}

	// calendarEnvelope is a minimal valid v2 envelope with the CMD-01b
	// payload, addressed one field at a time by its violation cases.
	calendarEnvelope := func(mutate func(map[string]any)) map[string]any {
		doc := map[string]any{
			"schema_version": json.Number("2"),
			"meta":           map[string]any{"not_affiliated": true},
			"year":           json.Number("2026"),
			"scopes":         []any{"state"},
			"days": []any{map[string]any{
				"date": "2026-01-01", "motive": "holiday",
				"reason": "Día 1: Inhábil en todo el territorio nacional.", "source": "BOE-A-2025-23702",
			}},
			"weekly_non_working": []any{"saturday", "sunday"},
			"sources":            []any{},
			"warnings":           []any{},
		}
		mutate(doc)
		return doc
	}

	// dataEnvelope is a minimal valid v2 envelope with the CMD-02a data
	// payload, addressed one field at a time by its violation cases.
	dataEnvelope := func(mutate func(map[string]any)) map[string]any {
		doc := map[string]any{
			"schema_version":    json.Number("2"),
			"meta":              map[string]any{"data_as_of": "2026-11-30", "not_affiliated": true},
			"updated_at":        "2026-11-30T09:41:00+01:00",
			"age_days":          json.Number("0"),
			"files":             json.Number("11"),
			"units":             json.Number("7"),
			"ugeps":             json.Number("5"),
			"services":          json.Number("2"),
			"deleted":           json.Number("0"),
			"declared_unparsed": json.Number("6"),
			"force":             false,
			"sources":           []any{},
			"warnings":          []any{},
		}
		mutate(doc)
		return doc
	}

	violations := []struct {
		name   string
		schema map[string]any
		doc    map[string]any
	}{
		{"schema_version wrong const", success, map[string]any{
			"schema_version": json.Number("1"),
			"meta":           map[string]any{"not_affiliated": true},
			"sources":        []any{},
			"warnings":       []any{}}},
		{"schema_version 3 does not exist", success, map[string]any{
			"schema_version": json.Number("3"),
			"meta":           map[string]any{"not_affiliated": true},
			"sources":        []any{},
			"warnings":       []any{}}},
		{"meta missing not_affiliated", success, deadlineEnvelope(func(d map[string]any) {
			d["meta"] = map[string]any{}
		})},
		{"not_affiliated false", success, deadlineEnvelope(func(d map[string]any) {
			d["meta"] = map[string]any{"not_affiliated": false}
		})},
		{"amount below the declared minimum", success, deadlineEnvelope(func(d map[string]any) {
			in := d["input"].(map[string]any)
			in["amount"] = json.Number("-5") // schema says minimum 1
		})},
		{"unknown top-level property", success, deadlineEnvelope(func(d map[string]any) {
			d["data"] = d["input"] // §4.3: the payload never nests
			delete(d, "input")
		})},
		{"data_as_of not a date", success, deadlineEnvelope(func(d map[string]any) {
			d["meta"] = map[string]any{"not_affiliated": true, "data_as_of": "15/01/2027"}
		})},
		{"source missing name", success, deadlineEnvelope(func(d map[string]any) {
			d["sources"] = []any{map[string]any{"url": "https://example.com"}}
		})},
		{"warning without code", success, deadlineEnvelope(func(d map[string]any) {
			d["warnings"] = []any{map[string]any{"message": "m"}}
		})},
		{"input missing from", success, deadlineEnvelope(func(d map[string]any) {
			input := d["input"].(map[string]any)
			delete(input, "from")
		})},
		{"input unknown property scope", success, deadlineEnvelope(func(d map[string]any) {
			input := d["input"].(map[string]any)
			input["scope"] = "state"
		})},
		{"input amount not an integer", success, deadlineEnvelope(func(d map[string]any) {
			input := d["input"].(map[string]any)
			input["amount"] = "ten"
		})},
		{"input unit outside the accepted spellings", success, deadlineEnvelope(func(d map[string]any) {
			input := d["input"].(map[string]any)
			input["unit"] = "weeks"
		})},
		{"starts_on not a date", success, deadlineEnvelope(func(d map[string]any) {
			d["starts_on"] = "21-12-2026"
		})},
		{"deadline with the wrong type", success, deadlineEnvelope(func(d map[string]any) {
			d["deadline"] = json.Number("5")
		})},
		{"skipped day missing source", success, deadlineEnvelope(func(d map[string]any) {
			d["skipped"] = []any{map[string]any{"date": "2026-12-25", "reason": "Inhábil en todo el territorio nacional."}}
		})},
		{"skipped day unknown property", success, deadlineEnvelope(func(d map[string]any) {
			d["skipped"] = []any{map[string]any{"date": "2026-12-25", "reason": "r", "source": "BOE-A-2025-23702", "scope": "Estado"}}
		})},
		{"status outside the statuses this command produces", success, deadlineEnvelope(func(d map[string]any) {
			d["status"] = "guessed"
		})},
		// The CMD-01b calendar payload's own violations.
		{"calendar year not a number", success, calendarEnvelope(func(d map[string]any) {
			d["year"] = "2026"
		})},
		{"calendar year below one", success, calendarEnvelope(func(d map[string]any) {
			d["year"] = json.Number("0")
		})},
		// The missing-key cases ("scopes missing", "days missing",
		// "weekly rule missing") are deliberately NOT violations: the
		// contract's granularity is per key, exactly as the deadline
		// payload's own `status` or `rule` are individual candidates —
		// frame-only envelopes are valid, so one absent payload key alone
		// cannot make a doc illegal. The full-payload shape is enforced by
		// the sender (the encoder), not by this subset validator.
		{"calendar scope list empty", success, calendarEnvelope(func(d map[string]any) {
			d["scopes"] = []any{}
		})},
		{"calendar day missing motive", success, calendarEnvelope(func(d map[string]any) {
			day := d["days"].([]any)[0].(map[string]any)
			delete(day, "motive")
		})},
		{"calendar day motive outside the engine's token set", success, calendarEnvelope(func(d map[string]any) {
			day := d["days"].([]any)[0].(map[string]any)
			day["motive"] = "guessed"
		})},
		{"calendar day date not a date", success, calendarEnvelope(func(d map[string]any) {
			day := d["days"].([]any)[0].(map[string]any)
			day["date"] = "1 de enero de 2026"
		})},
		{"calendar day unknown property", success, calendarEnvelope(func(d map[string]any) {
			day := d["days"].([]any)[0].(map[string]any)
			day["scope"] = "Estado"
		})},
		{"weekly token outside the transcribed set", success, calendarEnvelope(func(d map[string]any) {
			d["weekly_non_working"] = []any{"wednesday"}
		})},
		// The CMD-02a data payload's own violations.
		{"data updated_at without zone offset", success, dataEnvelope(func(d map[string]any) {
			d["updated_at"] = "2026-11-30"
		})},
		{"data updated_at not a date-time", success, dataEnvelope(func(d map[string]any) {
			d["updated_at"] = "ahora"
		})},
		{"data age_days below zero", success, dataEnvelope(func(d map[string]any) {
			d["age_days"] = json.Number("-1")
		})},
		{"data unknown property held", success, dataEnvelope(func(d map[string]any) {
			d["held"] = json.Number("3")
		})},
		{"data force with the wrong type", success, dataEnvelope(func(d map[string]any) {
			d["force"] = "yes"
		})},
		{"error envelope without error", failure, map[string]any{}},
		{"untyped error", failure, map[string]any{
			"error": map[string]any{"message": "m", "exit_code": json.Number("4")}}},
		{"exit_code 3 does not exist", failure, map[string]any{
			"error": map[string]any{"type": "usage", "message": "m", "exit_code": json.Number("3")}}},
		{"exit_code 0 in an error envelope", failure, map[string]any{
			"error": map[string]any{"type": "usage", "message": "m", "exit_code": json.Number("0")}}},
		{"unmapped error type", failure, map[string]any{
			"error": map[string]any{"type": "whatever", "message": "m", "exit_code": json.Number("1")}}},
		{"hint with the wrong JSON type", failure, map[string]any{
			"error": map[string]any{"type": "usage", "message": "m", "exit_code": json.Number("2"), "hint": json.Number("7")}}},
	}
	for _, tt := range violations {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateAgainst(tt.doc, tt.schema); err == nil {
				t.Error("validator accepted a document that violates the schema")
			}
		})
	}
}
