package calendar

import (
	"fmt"
	"strings"
	"time"

	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/plazos"

	"gopkg.in/yaml.v3"
)

// Parse decodes one state.yaml document into a Calendar and validates it.
// The package stays pure (S3): bytes in, parsed type out — reading the
// files from disk is the serving layer's job, not this package's.
//
// Serialization errors are typed internal failures: a calendar the
// transcription wrote must fit the S5 shape, and if it does not, the file
// is wrong (never the validator looser). Messages carry the YAML line
// numbers yaml.v3 reports, so a broken file is fixable without guessing.
func Parse(data []byte) (Calendar, error) {
	var raw rawState
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Calendar{}, errs.Internal(
			"calendar YAML does not match the state.yaml shape: "+err.Error(),
			errHintTranscribedData)
	}
	cal, err := raw.toCalendar()
	if err != nil {
		return Calendar{}, err
	}
	if err := Validate(cal); err != nil {
		return Calendar{}, err
	}
	return cal, nil
}

type rawState struct {
	Scope            string     `yaml:"scope"`
	Year             int        `yaml:"year"`
	Source           rawSource  `yaml:"source"`
	WeeklyNonWorking []string   `yaml:"weekly_non_working"`
	Days             []yamlNode `yaml:"days"`
}

// yamlNode is yaml.Node under a local name: keeping each day as its raw
// node lets Parse decode it separately, so a broken day is reported with
// its position instead of being lost in one aggregate decode error.
type yamlNode = yaml.Node

type rawSource Source

// UnmarshalYAML decodes the provenance block: everything is a literal or
// quoted string in Go, while three YAML fields are unquoted dates and so
// decode through the date scalar instead.
func (s *rawSource) UnmarshalYAML(value *yaml.Node) error {
	var fields struct {
		Resolution        string     `yaml:"resolution"`
		Identifier        string     `yaml:"identifier"`
		PublicationDate   dateScalar `yaml:"publication_date"`
		URL               string     `yaml:"url"`
		Attribution       string     `yaml:"attribution"`
		TranscriptionDate dateScalar `yaml:"transcription_date"`
		DocumentUpdatedAt dateScalar `yaml:"document_updated_at"`
	}
	if err := value.Decode(&fields); err != nil {
		return err
	}
	*s = rawSource{
		Resolution:        fields.Resolution,
		Identifier:        fields.Identifier,
		PublicationDate:   plazos.Date(fields.PublicationDate).String(),
		URL:               fields.URL,
		Attribution:       fields.Attribution,
		TranscriptionDate: plazos.Date(fields.TranscriptionDate).String(),
		DocumentUpdatedAt: plazos.Date(fields.DocumentUpdatedAt).String(),
	}
	return nil
}

type rawDay struct {
	Date   dateScalar `yaml:"date"`
	Reason string     `yaml:"reason"`
	URL    string     `yaml:"url"`
}

// dateScalar is a YAML scalar that must name a real civil date in the
// canonical YYYY-MM-DD form, either an unquoted YAML timestamp or a
// quoted string. It exists so a date like 31 February never reaches the
// domain type as a fake date — yaml.v3 would otherwise either refuse the
// field silently as a string or trust the timestamp blind.
type dateScalar plazos.Date

func (d *dateScalar) UnmarshalYAML(value *yaml.Node) error {
	const layout = "2006-01-02"
	if value.Tag != "!!str" && value.Tag != "!!timestamp" {
		return fmt.Errorf("date %q is not a calendar date", value.Value)
	}
	t, err := time.Parse(layout, value.Value)
	if err != nil {
		return fmt.Errorf("date %q is not a valid calendar date: %w", value.Value, err)
	}
	parsed := plazos.Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
	if parsed.String() != value.Value {
		return fmt.Errorf("date %q is not in the canonical YYYY-MM-DD form", value.Value)
	}
	*d = dateScalar(parsed)
	return nil
}

// toCalendar converts the raw projection into the domain type, decoding
// each day node separately for exact diagnostics and converting weekly
// tokens to Weekday values.
func (raw rawState) toCalendar() (Calendar, error) {
	cal := Calendar{
		Scope:  Scope(raw.Scope),
		Year:   raw.Year,
		Source: Source(raw.Source),
	}
	for _, token := range raw.WeeklyNonWorking {
		w, ok := weeklyTokens[strings.ToLower(strings.TrimSpace(token))]
		if !ok {
			return Calendar{}, errs.Internal(
				fmt.Sprintf("calendar scope %s, year %d: weekly_non_working token %q is not saturday or sunday", cal.Scope, cal.Year, token),
				errHintTranscribedData)
		}
		cal.WeeklyNonWorking = append(cal.WeeklyNonWorking, w)
	}
	for i, node := range raw.Days {
		var rd rawDay
		if err := node.Decode(&rd); err != nil {
			return Calendar{}, errs.Internal(
				fmt.Sprintf("calendar scope %s, year %d: day %d (YAML line %d): %s", cal.Scope, cal.Year, i+1, node.Line, err),
				errHintTranscribedData)
		}
		cal.Days = append(cal.Days, Day{
			Date:   plazos.Date(rd.Date),
			Reason: rd.Reason,
			URL:    rd.URL,
		})
	}
	return cal, nil
}
