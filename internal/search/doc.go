// Package search will own the query the user types against the local store:
// parsing it, and turning store hits into results in the order the product
// wants. It does NOT own accent and case folding: that lives in
// internal/store (CORE-03), which folds both the indexed text and the query,
// so index and query can never drift apart by using two tables.
//
// Nothing implemented yet (OPS-01 skeleton); the query semantics arrive with
// SRCH-01.
package search
