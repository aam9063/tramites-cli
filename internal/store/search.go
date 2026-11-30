package store

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// The field constants name the indexed parts of a Document. A Search hit
// reports them as the field of its Match values, so callers never see
// bare column names.
const (
	FieldTitle    = "title"
	FieldBody     = "body"
	FieldKeywords = "keywords"
)

// fieldWeights turn a raw FTS5 bm25 score into the relevance the product
// shows: a match in the heading text of a document matters more than one
// buried in body filler, and a keyword row is in between. The magnitude of
// bm25 is a relative quantity (higher -bm25 is a stronger match), so only
// the RATIO between these numbers is meaningful.
const (
	weightTitle    = 2.0
	weightBody     = 1.0
	weightKeywords = 1.5
)

// fieldWeight returns the weight of an indexed field; an unknown field
// name stored in the index keeps the plain body weight, so an index row
// written by this package can never panic the search.
func fieldWeight(field string) float64 {
	switch field {
	case FieldTitle:
		return weightTitle
	case FieldKeywords:
		return weightKeywords
	default:
		return weightBody
	}
}

// fieldRank orders the reasons a hit reports, title first, then body, then
// keywords, so the same search always lists the same reasons in the same
// order whatever order the index scan visits the rows in.
func fieldRank(field string) int {
	switch field {
	case FieldTitle:
		return 0
	case FieldBody:
		return 1
	default:
		return 2
	}
}

// accentFold is the normalization table (odd/tasks/CORE-03-store.md, T3):
// every accented character the Spanish alphabet needs, folded onto its
// plain form, so the indexed text and queries agree on one token per
// word. Uppercase forms never need rows of their own because Normalize
// lowercases first (Á→á→a; Ñ→ñ→n; Ü→ü→u).
var accentFold = map[rune]rune{
	// The Spanish vowels with acute accent and diaeresis, and ñ.
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	// The grave and circumflex neighbours that turn up in quoted foreign
	// words; folding them the same way cannot hurt a Spanish search.
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'ç': 'c',
}

// Normalize folds text into the single form both sides of the search use
// (odd/tasks/CORE-03-store.md, T2/S2): lowercase, accents folded through
// accentFold, and runs of whitespace collapsed to one plain space. It is
// applied to every indexed field (indexableFields) and to every query
// (NormalizeTerms); the original text of a Document is never replaced.
func Normalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastWasSpace := true // drops leading whitespace without a second pass
	for _, r := range strings.ToLower(s) {
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
		if unicode.IsSpace(r) {
			if !lastWasSpace {
				b.WriteByte(' ')
			}
			lastWasSpace = true
			continue
		}
		b.WriteRune(r)
		lastWasSpace = false
	}
	return strings.TrimSuffix(b.String(), " ")
}

// NormalizeTerms cuts a query into the lowercase, accent-free terms the
// search matches (Normalize, then one run of ASCII letters and digits per
// term, duplicates removed in first-seen order). A query with no such run
// — empty, or made only of spaces and punctuation — yields no terms, and
// Search treats that as "no query", not as a failure. Runs longer than a
// word are impossible free text; every non-ASCII letter is dropped here,
// because the table above covers exactly the characters Spanish needs and
// nothing a query could actually match survives elsewhere in the index.
func NormalizeTerms(query string) []string {
	normalized := Normalize(query)
	terms := strings.FieldsFunc(normalized, func(r rune) bool {
		isASCII := r < 128
		isLetterOrDigit := ('a' <= r && r <= 'z') || ('0' <= r && r <= '9')
		return !isASCII || !isLetterOrDigit
	})
	seen := make(map[string]bool, len(terms))
	kept := make([]string, 0, len(terms))
	for _, term := range terms {
		if seen[term] {
			continue
		}
		seen[term] = true
		kept = append(kept, term)
	}
	return kept
}

// Match is one reason a document matched: the indexed field that carried a
// query term, and the term in its normalized form — the product explains
// its matches instead of asserting them (docs/ARRANQUE.md §5.1).
type Match struct {
	// Field is one of the Field* constants.
	Field string
	// Term is the normalized query term that matched in that field.
	Term string
}

// Hit is one search result: the full verbatim document, the summed
// relevance of all its matches (higher is better) and the list of reasons.
type Hit struct {
	// Document is the stored original, not the normalized index text.
	Document Document
	// Score orders the hits: the weighted sum of the bm25 scores of every
	// (field, term) match. Its magnitude is relative, only the order is a
	// product promise.
	Score float64
	// Matches lists the (field, term) reasons, title matches first.
	Matches []Match
}

// docAggregate collects what one document scored during a search: the
// summed relevance and every (field, term) reason, keyed by documents.id.
type docAggregate struct {
	docID   int
	score   float64
	matches []Match
}

// Search answers a full-text query: documents whose TITLE, BODY or
// KEYWORDS contain any of the terms of the query, case- and
// accent-insensitively because both sides were folded the same way. Each
// term is read from its own FTS5 query so the reasons are exact, and per
// field so the report names the field; scores accumulate per document and
// hits sort by (score desc, kind, external_id) for a stable order, then a
// positive limit caps the list (no cap at limit <= 0). An empty term set
// matches nothing and returns no error.
func (s *Store) Search(query string, limit int) ([]Hit, error) {
	terms := NormalizeTerms(query)
	if len(terms) == 0 {
		return nil, nil
	}
	byDocID := make(map[int]*docAggregate)
	for _, term := range terms {
		// The term is an ASCII run, so quoting is enough to keep it a
		// token, and a per-field, per-term query makes the reason exact
		// instead of inferred from a combined query's score.
		rows, err := s.db.Query(
			`SELECT doc_id, field, bm25(search_index) FROM search_index
			 WHERE search_index MATCH ?`, `text : "`+term+`"`,
		)
		if err != nil {
			return nil, fmt.Errorf("store: cannot run the search: %w", err)
		}
		for rows.Next() {
			var (
				docID    int
				field    string
				negScore float64
			)
			if err := rows.Scan(&docID, &field, &negScore); err != nil {
				rows.Close()
				return nil, fmt.Errorf("store: cannot read a search row: %w", err)
			}
			agg := byDocID[docID]
			if agg == nil {
				agg = &docAggregate{docID: docID}
				byDocID[docID] = agg
			}
			agg.score += fieldWeight(field) * -negScore
			agg.matches = append(agg.matches, Match{Field: field, Term: term})
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: cannot finish a search query: %w", err)
		}
		rows.Close()
	}
	if len(byDocID) == 0 {
		return nil, nil
	}

	hits, err := s.documentsByID(byDocID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		if hits[i].Document.Kind != hits[j].Document.Kind {
			return hits[i].Document.Kind < hits[j].Document.Kind
		}
		return hits[i].Document.ExternalID < hits[j].Document.ExternalID
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

// documentsByID loads the verbatim documents behind the matched ids and
// joins them with their accumulated score and reasons. Iterating the
// aggregates in id order keeps the pre-sort hit list deterministic.
func (s *Store) documentsByID(byDocID map[int]*docAggregate) ([]Hit, error) {
	ids := make([]int, 0, len(byDocID))
	for id := range byDocID {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT id, kind, external_id, title, body, keywords
		FROM documents WHERE id IN (`+placeholders+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: cannot load the matched documents: %w", err)
	}
	defer rows.Close()
	hits := make([]Hit, 0, len(ids))
	for rows.Next() {
		var (
			id       int
			doc      Document
			keywords string
		)
		if err := rows.Scan(&id, &doc.Kind, &doc.ExternalID, &doc.Title, &doc.Body, &keywords); err != nil {
			return nil, fmt.Errorf("store: cannot read a matched document: %w", err)
		}
		doc.Keywords = decodeKeywords(keywords)
		agg := byDocID[id]
		if agg == nil {
			// Unreachable: the aggregates were built from the same index the
			// document load queries now. Guard anyway against a drifted index.
			continue
		}
		sortMatches(agg.matches)
		hits = append(hits, Hit{Document: doc, Score: agg.score, Matches: agg.matches})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: cannot finish loading the matched documents: %w", err)
	}
	return hits, nil
}

// sortMatches orders the reasons the way fieldRank defines it, so the
// report of a hit never depends on index-scan order.
func sortMatches(matches []Match) {
	sort.SliceStable(matches, func(i, j int) bool {
		ri, rj := fieldRank(matches[i].Field), fieldRank(matches[j].Field)
		if ri != rj {
			return ri < rj
		}
		return matches[i].Term < matches[j].Term
	})
}
