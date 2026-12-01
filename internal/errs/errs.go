package errs

// Error is a typed failure carrying its exit code (docs/ARRANQUE.md
// §6.3). It satisfies the error interface, so cobra commands can return it
// and the caller can still recover it. The constructors below are the only
// supported way to build one: they read the single type→exit_code table,
// so a type and its code cannot drift apart.
type Error struct {
	Type     string `json:"type"`
	Message  string `json:"message"`
	ExitCode int    `json:"exit_code"`
	Hint     string `json:"hint,omitempty"`
}

// Error returns "type: message": a short program-facing diagnostic, not
// the JSON wire form.
func (e Error) Error() string { return e.Type + ": " + e.Message }

// Error types. The names are the wire values of the "type" field and the
// keys of the exit-code table; they are never shown untranslated in
// readable output — the envelope or a diagnostic carries them.
const (
	TypeInternal             = "internal"
	TypeUsage                = "usage"
	TypeCancelled            = "cancelled"
	TypeConfirmationRequired = "confirmation_required"
	TypeNotFound             = "not_found"
	TypeDataMissing          = "data_missing"
	TypeCalendarMissing      = "calendar_missing"
	TypeUpstreamUnavailable  = "upstream_unavailable"
	TypeRateLimited          = "rate_limited"
	TypeBlocked              = "blocked"
	TypeNetwork              = "network"
	TypeSourceChanged        = "source_changed"
	TypeSpecOutdated         = "spec_outdated"
	TypeInterrupted          = "interrupted"
)

// Exit codes of §6.3. Each code groups the types named in its comment;
// there is deliberately no code 3 (there is no authentication).
const (
	ExitSuccess       = 0
	ExitInternal      = 1
	ExitUsage         = 2   // usage, cancelled, confirmation_required
	ExitNotFound      = 4   // not_found, data_missing, calendar_missing
	ExitUpstream      = 5   // upstream_unavailable, rate_limited, blocked
	ExitNetwork       = 6   // network
	ExitSourceChanged = 7   // source_changed
	ExitSpecOutdated  = 8   // spec_outdated
	ExitInterrupted   = 130 // interrupted
)

// exitCodeByType is the single §6.3 table: the type→exit_code mapping as
// data, one row per type, so exit codes are applied once for the whole
// program. Nothing else decides a code.
var exitCodeByType = map[string]int{
	TypeInternal:             ExitInternal,
	TypeUsage:                ExitUsage,
	TypeCancelled:            ExitUsage,
	TypeConfirmationRequired: ExitUsage,
	TypeNotFound:             ExitNotFound,
	TypeDataMissing:          ExitNotFound,
	TypeCalendarMissing:      ExitNotFound,
	TypeUpstreamUnavailable:  ExitUpstream,
	TypeRateLimited:          ExitUpstream,
	TypeBlocked:              ExitUpstream,
	TypeNetwork:              ExitNetwork,
	TypeSourceChanged:        ExitSourceChanged,
	TypeSpecOutdated:         ExitSpecOutdated,
	TypeInterrupted:          ExitInterrupted,
}

// ExitCodeFor reports the exit code the table assigns to an error type.
func ExitCodeFor(typ string) (int, bool) {
	code, ok := exitCodeByType[typ]
	return code, ok
}

// newError stamps the table code into the failure. A type missing from
// the table is a programmer error, not a runtime condition, so it panics:
// the suite pins the table, and a panic in tests is the loud outcome for
// a type someone added without a row.
func newError(typ, message, hint string) Error {
	code, ok := exitCodeByType[typ]
	if !ok {
		panic("errs: error type " + typ + " has no row in the exit-code table")
	}
	return Error{Type: typ, Message: message, ExitCode: code, Hint: hint}
}

// Internal reports an unexpected failure inside the tool.
func Internal(message, hint string) Error { return newError(TypeInternal, message, hint) }

// Usage reports invalid arguments, flags or a wrong combination of them.
func Usage(message, hint string) Error { return newError(TypeUsage, message, hint) }

// Cancelled reports that the user backed out of an interactive flow.
func Cancelled(message, hint string) Error { return newError(TypeCancelled, message, hint) }

// ConfirmationRequired reports a local destructive step stopped for lack
// of --yes.
func ConfirmationRequired(message, hint string) Error {
	return newError(TypeConfirmationRequired, message, hint)
}

// NotFound reports an unknown procedure or office identifier.
func NotFound(message, hint string) Error { return newError(TypeNotFound, message, hint) }

// DataMissing reports that no local snapshot backs the query.
func DataMissing(message, hint string) Error { return newError(TypeDataMissing, message, hint) }

// CalendarMissing reports that the non-business-day calendar for a year
// or scope has not been transcribed yet.
func CalendarMissing(message, hint string) Error { return newError(TypeCalendarMissing, message, hint) }

// UpstreamUnavailable reports a public source that failed during an
// update.
func UpstreamUnavailable(message, hint string) Error {
	return newError(TypeUpstreamUnavailable, message, hint)
}

// RateLimited reports the same source answering with HTTP 429.
func RateLimited(message, hint string) Error { return newError(TypeRateLimited, message, hint) }

// Blocked reports a source refusing the client outright (403 or a bot
// challenge).
func Blocked(message, hint string) Error { return newError(TypeBlocked, message, hint) }

// Network reports that there is no usable connection for an update.
func Network(message, hint string) Error { return newError(TypeNetwork, message, hint) }

// SourceChanged reports a download whose shape no longer matches
// docs/fuentes.md. The hint carries the prefilled-issue link.
func SourceChanged(message, hint string) Error { return newError(TypeSourceChanged, message, hint) }

// SpecOutdated reports a generated reference document that no longer matches
// the binary that printed it (docs/cli-spec.md, AGENT-01a). The hint carries
// the command that regenerates it.
func SpecOutdated(message, hint string) Error { return newError(TypeSpecOutdated, message, hint) }

// Interrupted reports the SIGINT path.
func Interrupted(message, hint string) Error { return newError(TypeInterrupted, message, hint) }
