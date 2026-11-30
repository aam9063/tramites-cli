package store_test

// Behavior tests for normalization and full-text search (odd/tasks/
// CORE-03-store.md, T3, T4, T5): case- and accent-insensitive matching,
// relevance ordering and the reported reason of every match.

import (
	"testing"

	"github.com/aam9063/tramites-cli/internal/store"
)

// seedSearchStore fills a fresh temporary database with small invented
// documents. Nothing here is real data and nothing needs the network.
func seedSearchStore(t *testing.T) *store.Store {
	t.Helper()
	s, _ := openStore(t)
	docs := []store.Document{
		testDoc("sia_procedure", "paro-01", "Reconocimiento del Paro",
			"Solicita la prestación y la subvención por desempleo.", "paro", "subsidio"),
		testDoc("sia_procedure", "padron-01", "Empadronamiento municipal",
			"Solicita el empadronamiento en el ayuntamiento.", "padrón"),
		testDoc("dir3_office", "registro-01", "Oficina del Registro Civil",
			"Atiende la inscripción del nacimiento del niño."),
	}
	for _, d := range docs {
		if err := s.Put(d); err != nil {
			t.Fatalf("Put %q: %v", d.ExternalID, err)
		}
	}
	return s
}

func mustSearch(t *testing.T, s *store.Store, query string) []store.Hit {
	t.Helper()
	hits, err := s.Search(query, 10)
	if err != nil {
		t.Fatalf("Search(%q): %v", query, err)
	}
	return hits
}

func externalIDs(hits []store.Hit) []string {
	ids := make([]string, 0, len(hits))
	for _, h := range hits {
		ids = append(ids, h.Document.ExternalID)
	}
	return ids
}

func hasMatch(hits []store.Hit, docID, field, term string) bool {
	for _, h := range hits {
		if h.Document.ExternalID != docID {
			continue
		}
		for _, m := range h.Matches {
			if m.Field == field && m.Term == term {
				return true
			}
		}
	}
	return false
}

func requireOneHit(t *testing.T, s *store.Store, query, wantID string) []store.Hit {
	t.Helper()
	hits := mustSearch(t, s, query)
	if len(hits) != 1 {
		t.Fatalf("Search(%q) = %v, want exactly %q", query, externalIDs(hits), wantID)
	}
	if hits[0].Document.ExternalID != wantID {
		t.Fatalf("Search(%q) returned %q, want %q", query, hits[0].Document.ExternalID, wantID)
	}
	return hits
}

// T5: the three required searches. `paro` finds `Paro`, `empadronamiento`
// finds `Empadronamiento`, and `nino` finds `niño`; uppercase queries of
// both sides behave the same.
func TestSearchFindsAcrossCaseAndAccents(t *testing.T) {
	s := seedSearchStore(t)

	requireOneHit(t, s, "paro", "paro-01")
	requireOneHit(t, s, "PARO", "paro-01")
	requireOneHit(t, s, "empadronamiento", "padron-01")
	requireOneHit(t, s, "EMPADRONAMIENTO", "padron-01")
	requireOneHit(t, s, "nino", "registro-01")
	requireOneHit(t, s, "NINO", "registro-01")
	requireOneHit(t, s, "subvención", "paro-01") // accented query, upper- and lower-case document mix
	requireOneHit(t, s, "PADRÓN", "padron-01")   // accented all-caps query
}

// The reason of the match names the field and the term that matched, in
// the normalized form the query was cut into.
func TestSearchExplainsMatchesWithFieldAndTerm(t *testing.T) {
	s := seedSearchStore(t)

	hits := requireOneHit(t, s, "paro", "paro-01")
	if len(hits[0].Matches) == 0 {
		t.Fatal("hit carries no matches, want at least one reason")
	}
	if !hasMatch(hits, "paro-01", store.FieldTitle, "paro") {
		t.Fatalf("expected a title reason for 'paro', matches = %+v", hits[0].Matches)
	}
	if !hasMatch(hits, "paro-01", store.FieldKeywords, "paro") {
		t.Fatalf("expected a keywords reason for 'paro', matches = %+v", hits[0].Matches)
	}
	hits = mustSearch(t, s, "paro prestacion")
	if len(hits) != 1 {
		t.Fatalf("Search('paro prestacion') = %v, want exactly paro-01", externalIDs(hits))
	}
	if !hasMatch(hits, "paro-01", store.FieldBody, "prestacion") {
		t.Fatalf("expected a body reason for 'prestacion', matches = %+v", hits[0].Matches)
	}

	hits = requireOneHit(t, s, "empadronamiento", "padron-01")
	if len(hits[0].Matches) == 0 {
		t.Fatal("hit carries no matches, want at least one reason")
	}
	if !hasMatch(hits, "padron-01", store.FieldTitle, "empadronamiento") {
		t.Fatalf("expected a title reason for 'empadronamiento', matches = %+v", hits[0].Matches)
	}
	for _, m := range hits[0].Matches {
		if m.Term != "empadronamiento" {
			t.Fatalf("unexpected matched term %+v for query 'empadronamiento'", m)
		}
	}

	hits = requireOneHit(t, s, "nino", "registro-01")
	if !hasMatch(hits, "registro-01", store.FieldBody, "nino") {
		t.Fatalf("expected a body reason for 'nino', matches = %+v", hits[0].Matches)
	}
}

// Results are ordered by relevance: a title match outranks a body match of
// the same term, and a document matching more query terms outranks one
// matching fewer. All scores come from one deterministic local index.
func TestSearchOrdersByRelevance(t *testing.T) {
	s, _ := openStore(t)
	docs := []store.Document{
		// Two documents containing the searched term: one holds "paro" only
		// in its title, the other only among body filler words.
		testDoc("sia_procedure", "title-paro", "Paro agrario",
			"Registro de ayudas del sector", "agro"),
		testDoc("sia_procedure", "body-paro", "Censo agrario",
			"Cómo consultar el estado y los importes y el paro mensual.", "censo"),
		// Six unrelated filler documents so "paro" stays a rare term and its
		// idf keeps a strictly positive magnitude.
		testDoc("sia_procedure", "filler-a", "Censo de viviendas", "Enumeración por domicilio."),
		testDoc("sia_procedure", "filler-b", "Capacidad de vivienda", "Matrícula de inmuebles."),
		testDoc("sia_procedure", "filler-c", "Censo electoral", "Listas de electores."),
		testDoc("sia_procedure", "filler-d", "Vivienda turística", "Registro de apartamentos."),
		testDoc("sia_procedure", "filler-e", "Capacidad turística", "Aforo de instalaciones."),
		testDoc("sia_procedure", "filler-f", "Estadística electoral", "Cómputo de listas."),
	}
	for _, d := range docs {
		if err := s.Put(d); err != nil {
			t.Fatalf("Put %q: %v", d.ExternalID, err)
		}
	}

	derived := externalIDs(mustSearch(t, s, "paro"))
	if len(derived) != 2 {
		t.Fatalf("Search('paro') = %v, want exactly the two matching documents", derived)
	}
	if derived[0] != "title-paro" || derived[1] != "body-paro" {
		t.Fatalf("Search('paro') order = %v, want [title-paro body-paro]", derived)
	}

	// A document answering two query terms outranks a document answering
	// one, however wordy its body is.
	derived = externalIDs(mustSearch(t, s, "paro agrario"))
	if len(derived) != 2 {
		t.Fatalf("Search('paro agrario') = %v, want exactly the two matching documents", derived)
	}
	if derived[0] != "title-paro" {
		t.Fatalf("Search('paro agrario') order = %v, want title-paro first", derived)
	}
}

func TestSearchLimitCapsResults(t *testing.T) {
	s := seedSearchStore(t)
	// "la" appears in two bodies ("del" is a separate token and never
	// matches "la").
	if got := len(mustSearch(t, s, "la")); got != 2 {
		t.Fatalf("Search('la') returned %d hits, want 2", got)
	}

	// Limit semantics: a positive limit caps, zero and negative mean all.
	limited, err := s.Search("la", 1)
	if err != nil || len(limited) != 1 {
		t.Fatalf("Search('la', 1): %d hits, err=%v, want 1", len(limited), err)
	}
	unlimited, err := s.Search("la", 0)
	if err != nil || len(unlimited) != 2 {
		t.Fatalf("Search('la', 0): %d hits, err=%v, want 2", len(unlimited), err)
	}
	trimmed, err := s.Search("la", -1)
	if err != nil || len(trimmed) != 2 {
		t.Fatalf("Search('la', -1): %d hits, err=%v, want 2", len(trimmed), err)
	}
}

func TestSearchWithoutTermsOrWithoutHitsReturnsNothingSilently(t *testing.T) {
	s := seedSearchStore(t)
	for _, query := range []string{"", "   ", "!!!", "¿¿¿"} {
		hits, err := s.Search(query, 10)
		if err != nil {
			t.Fatalf("Search(%q): unexpected error %v", query, err)
		}
		if len(hits) != 0 {
			t.Fatalf("Search(%q) returned %d hits, want none", query, len(hits))
		}
	}
	if hits, err := s.Search("gasolinera", 10); err != nil || len(hits) != 0 {
		t.Fatalf("Search('gasolinera'): %d hits, err=%v, want none", len(hits), err)
	}
}

// T3: the normalization table itself — lowercase plus the folded
// characters — applied identically on both sides, indexed text and query.
func TestNormalizeFoldsCaseAndAccents(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Paro", "paro"},
		{"EMPADRONAMIENTO", "empadronamiento"},
		{"niño", "nino"},
		{"NIÑO", "nino"},
		{"áéíóúüñ", "aeiouun"},
		{"ÁÉÍÓÚÜÑ", "aeiouun"},
		{"subvención", "subvencion"},
		{"  Prestación \t Por ", "prestacion por"}, // runs of whitespace collapse to one space
	}
	for _, tc := range cases {
		if got := store.Normalize(tc.in); got != tc.want {
			t.Fatalf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeTermsKeepsAsciiAlphanumericRuns(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"Paro", []string{"paro"}},
		{"El PARO, ¿y la niña?", []string{"el", "paro", "y", "la", "nina"}},
		{"paro y no paro", []string{"paro", "y", "no"}}, // duplicates removed, order kept
		{"", nil},
		{"!!! ,,, ¿?", nil},
	}
	for _, tc := range cases {
		got := store.NormalizeTerms(tc.in)
		if len(tc.want) == 0 && len(got) == 0 {
			continue
		}
		if len(got) != len(tc.want) {
			t.Fatalf("NormalizeTerms(%q) = %q, want %q", tc.in, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("NormalizeTerms(%q) = %q, want %q", tc.in, got, tc.want)
			}
		}
	}
}
