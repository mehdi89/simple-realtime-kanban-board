package middleware

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/kanban/server/internal/events"
)

// PublishMutations emits a workspace-scoped event on the bus after any
// successful (2xx) mutating request. Listeners (the realtime broadcaster and,
// from Phase 5, the activity writer) react. Mounted after RequireMember so the
// workspace id and actor are in context.
//
// Design note (AGENTS.md §3): v1 publishes at this boundary rather than from
// each service method — same bus, same listeners, far less coupling. Events
// carry the resource/action and any board/issue id from the route for finer
// handling; realtime invalidation is workspace-scoped regardless.
func PublishMutations(bus events.Publisher) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isMutation(r.Method) {
				next.ServeHTTP(w, r)
				return
			}
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			if rec.status < 200 || rec.status >= 300 {
				return
			}
			ws := WorkspaceID(r.Context())
			if ws == uuid.Nil {
				return
			}
			bus.Publish(events.Event{
				WorkspaceID:   ws,
				ActorMemberID: MemberID(r.Context()),
				Resource:      resourceFromPath(r.URL.Path),
				Action:        actionFor(r.Method, r.URL.Path),
				BoardID:       optionalParam(r, "boardId"),
				IssueID:       optionalParam(r, "issueId"),
			})
		})
	}
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func resourceFromPath(p string) string {
	switch {
	case strings.Contains(p, "/comments"):
		return "comment"
	case strings.Contains(p, "/issues"):
		return "issue" // includes issues/{id}/labels, /move, /assign
	case strings.Contains(p, "/columns"):
		return "column"
	case strings.Contains(p, "/labels"):
		return "label"
	case strings.Contains(p, "/boards"):
		return "board"
	default:
		return "workspace"
	}
}

func actionFor(method, p string) string {
	switch {
	case strings.HasSuffix(p, "/move"):
		return "moved"
	case strings.HasSuffix(p, "/assign"):
		return "assigned"
	case method == http.MethodPost:
		return "created"
	case method == http.MethodDelete:
		return "deleted"
	default:
		return "updated"
	}
}

func optionalParam(r *http.Request, name string) *uuid.UUID {
	raw := chi.URLParam(r, name)
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil
	}
	return &id
}
