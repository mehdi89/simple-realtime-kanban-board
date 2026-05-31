package httpx

import (
	"net/http"

	"github.com/google/uuid"
)

// ParseUUIDOrBadRequest parses an untrusted UUID (path/query/body). On failure
// it writes a 400 and returns ok=false — the caller MUST return immediately.
// AGENTS.md §7: never a generic helper that hides a parse error behind a zero
// value, because a zero UUID can silently match or leak across tenants.
func ParseUUIDOrBadRequest(w http.ResponseWriter, raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid id: not a UUID")
		return uuid.Nil, false
	}
	return id, true
}

// MustParseTrustedUUID parses a value already known to be a valid UUID (e.g. one
// just read from the database). It panics on failure, which chi.Recoverer turns
// into a 500. NEVER call this on user input — use ParseUUIDOrBadRequest there.
func MustParseTrustedUUID(raw string) uuid.UUID {
	id, err := uuid.Parse(raw)
	if err != nil {
		panic("trusted UUID failed to parse: " + raw)
	}
	return id
}
