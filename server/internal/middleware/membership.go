package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/pkg/db/generated"
)

const (
	workspaceIDKey ctxKey = iota + 1
	memberIDKey
	memberRoleKey
)

// RequireMember verifies the authenticated user is a member of the workspace in
// the {wsId} path param, and stores the workspace id, the caller's member id,
// and role in the context. Must run after Authenticator. Non-members get 403.
func RequireMember(q *generated.Queries) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := RequireUserID(r.Context())

			wsID, ok := httpx.ParseUUIDOrBadRequest(w, chi.URLParam(r, "wsId"))
			if !ok {
				return
			}

			m, err := q.GetMembership(r.Context(), generated.GetMembershipParams{
				WorkspaceID: wsID,
				UserID:      userID,
			})
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					httpx.WriteErrorCode(w, http.StatusForbidden, "not a member of this workspace", "not_a_member")
					return
				}
				httpx.WriteError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			ctx := context.WithValue(r.Context(), workspaceIDKey, wsID)
			ctx = context.WithValue(ctx, memberIDKey, m.ID)
			ctx = context.WithValue(ctx, memberRoleKey, m.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WorkspaceID returns the workspace id set by RequireMember.
func WorkspaceID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(workspaceIDKey).(uuid.UUID)
	return id
}

// MemberID returns the caller's member id (the membership row id) for this
// workspace — the value used for polymorphic creator/author/assignee fields.
func MemberID(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(memberIDKey).(uuid.UUID)
	return id
}

// MemberRole returns the caller's role in the workspace (owner|admin|member).
func MemberRole(ctx context.Context) string {
	role, _ := ctx.Value(memberRoleKey).(string)
	return role
}
