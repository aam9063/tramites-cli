package output

import (
	"encoding/json"
	"testing"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/model"
)

// calendarMissingExample rebuilds the §6.3 example error, message and hint
// exactly as the manual writes them.
func calendarMissingExample() errs.Error {
	return errs.CalendarMissing(
		"No hay calendario de días inhábiles transcrito para 2028 en region:CV.",
		"Usa --assume-national-only o espera a que se publique y se transcriba.")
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
