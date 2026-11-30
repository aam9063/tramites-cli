package output

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// schemasDir is where the JSON Schemas of the wire contract live, at the
// repository root.
const schemasDir = "../../schemas"

// loadSchema reads and parses one schema file. Failing here is a setup
// failure, not a contract failure, and the test must stop loudly.
func loadSchema(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(schemasDir, name))
	if err != nil {
		t.Fatalf("read schema %s: %v", name, err)
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	schema := map[string]any{}
	if err := dec.Decode(&schema); err != nil {
		t.Fatalf("parse schema %s: %v", name, err)
	}
	return schema
}

// parseJSONValue decodes bytes with numbers preserved, so integer checks
// can tell 1 from 1.0 without re-parsing.
func parseJSONValue(t *testing.T, raw string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("parse JSON: %v (raw %q)", err, raw)
	}
	return v
}

// validateAgainst checks value against the draft-07 keyword subset the
// schemas in schemas/ use: type, const, enum, required,
// additionalProperties, properties, items, $ref, minLength, minItems,
// format (date, date-time, uri). The standard library has no JSON Schema
// validator; this small strict subset is the dependency-free substitute,
// so any keyword later added to the schemas needs a matching branch here —
// which keeps the trust boundary explicit instead of silent.
func validateAgainst(value any, schema map[string]any) error {
	return check(value, schema, schema, "")
}

func check(value any, schema, root map[string]any, path string) error {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s: %v", pathLabel(path), fmt.Sprintf(format, args...))
	}
	if ref, ok := schema["$ref"].(string); ok {
		resolved, err := resolveRef(root, ref)
		if err != nil {
			return fail("%v", err)
		}
		return check(value, resolved, root, path)
	}
	if want, ok := schema["const"]; ok && !reflect.DeepEqual(value, want) {
		return fail("const %v, got %v", want, value)
	}
	if enum, ok := schema["enum"].([]any); ok {
		okEnum := false
		for _, member := range enum {
			if reflect.DeepEqual(value, member) {
				okEnum = true
				break
			}
		}
		if !okEnum {
			return fail("not in enum %v: got %v", enum, value)
		}
	}
	// Numeric bounds. The validator only implements what the schemas use, and
	// its own comment commits to adding a branch whenever a keyword appears:
	// `minimum` arrived with the REF-01 payload and, until this branch existed,
	// `input.amount: -5` validated happily while the schema forbade it.
	if min, ok := schema["minimum"]; ok {
		want, okWant := min.(json.Number)
		if !okWant {
			return fail("minimum is not a number in the schema: %v", min)
		}
		num, okNum := value.(json.Number)
		if !okNum {
			return fail("minimum %s applies to a number, got %v", want, reflect.TypeOf(value))
		}
		got, err := num.Float64()
		if err != nil {
			return fail("minimum: unparsable number %s", num)
		}
		floor, err := want.Float64()
		if err != nil {
			return fail("minimum: unparsable bound %s", want)
		}
		if got < floor {
			return fail("minimum %s, got %s", want, num)
		}
	}
	switch want := schema["type"]; want {
	case "object":
		obj, ok := value.(map[string]any)
		if !ok {
			return fail("want object, got %v", reflect.TypeOf(value))
		}
		for _, req := range schema["required"].([]any) {
			key, _ := req.(string)
			if _, present := obj[key]; !present {
				return fail("missing required %q", key)
			}
		}
		props, _ := schema["properties"].(map[string]any)
		if addl, ok := schema["additionalProperties"]; ok && addl == false {
			for key := range obj {
				if _, known := props[key]; !known {
					return fail("unknown property %q", key)
				}
			}
		}
		for key, sub := range props {
			subSchema, _ := sub.(map[string]any)
			if v, present := obj[key]; present {
				if err := check(v, subSchema, root, key); err != nil {
					return err
				}
			}
		}
	case "array":
		arr, ok := value.([]any)
		if !ok {
			return fail("want array, got %v", reflect.TypeOf(value))
		}
		if min, ok := schema["minItems"]; ok {
			if wantInt, _ := min.(json.Number); numberToInt(wantInt) > len(arr) {
				return fail("want at least %s items, got %d", wantInt, len(arr))
			}
		}
		if items, ok := schema["items"].(map[string]any); ok {
			for i, v := range arr {
				if err := check(v, items, root, fmt.Sprintf("%s[%d]", path, i)); err != nil {
					return err
				}
			}
		}
	case "string":
		str, ok := value.(string)
		if !ok {
			return fail("want string, got %v", reflect.TypeOf(value))
		}
		if min := schema["minLength"]; min != nil {
			if wantInt, _ := min.(json.Number); numberToInt(wantInt) > len(str) {
				return fail("want at least %s characters, got %d", wantInt, len(str))
			}
		}
		if format, ok := schema["format"].(string); ok {
			if err := checkFormat(str, format); err != nil {
				return fail("%v", err)
			}
		}
	case "integer":
		num, ok := value.(json.Number)
		if !ok {
			return fail("want integer, got %v", reflect.TypeOf(value))
		}
		if strings.Contains(num.String(), ".") {
			return fail("want integer, got %s", num)
		}
	case "boolean":
		// Arrived with the CMD-02a data payload's `force` echo; until this
		// branch existed, a non-boolean validated happily.
		if _, ok := value.(bool); !ok {
			return fail("want boolean, got %v", reflect.TypeOf(value))
		}
	}
	return nil
}

// resolveRef resolves the one ref form the schemas use, an internal
// "#/definitions/name"; anything else is unsupported and must stay so.
func resolveRef(root map[string]any, ref string) (map[string]any, error) {
	const prefix = "#/definitions/"
	if !strings.HasPrefix(ref, prefix) {
		return nil, fmt.Errorf("$ref %q unsupported by the subset validator", ref)
	}
	defs, _ := root["definitions"].(map[string]any)
	resolved, ok := defs[strings.TrimPrefix(ref, prefix)].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("$ref %q not found", ref)
	}
	return resolved, nil
}

// pathLabel prefixes ".../<field>" to a constraint failure, or nothing at
// the document root.
func pathLabel(path string) string {
	if path == "" {
		return "schema"
	}
	return "schema at " + path
}

func numberToInt(num json.Number) int {
	var v int
	fmt.Sscanf(num.String(), "%d", &v)
	return v
}

// checkFormat validates the three ISO-ish formats the schemas annotate.
func checkFormat(str, format string) error {
	switch format {
	case "date":
		if _, err := time.Parse("2006-01-02", str); err != nil {
			return fmt.Errorf("not an ISO date: %q", str)
		}
	case "date-time":
		if _, err := time.Parse(time.RFC3339, str); err != nil {
			return fmt.Errorf("not an ISO 8601 date-time with zone: %q", str)
		}
	case "uri":
		u, err := url.Parse(str)
		if err != nil || u.Scheme == "" {
			return fmt.Errorf("not a URI: %q", str)
		}
	}
	return nil
}
