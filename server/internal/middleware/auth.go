// Package middleware holds the Chi middleware chain: authentication, request
// logging, and CORS. Middleware is constructed (not global) so each depends only
// on what it is given (AGENTS.md §2).
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/kanban/server/internal/auth"
	"github.com/kanban/server/internal/httpx"
)

type ctxKey int

const userIDKey ctxKey = iota

// Authenticator verifies the JWT and stores the user id in the request context.
// Requests without a valid token get 401. Mount only on protected routes.
func Authenticator(tokens *auth.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := bearerToken(r)
			if raw == "" {
				httpx.WriteErrorCode(w, http.StatusUnauthorized, "authentication required", "unauthenticated")
				return
			}
			userID, err := tokens.Verify(raw)
			if err != nil {
				httpx.WriteErrorCode(w, http.StatusUnauthorized, "invalid or expired token", "unauthenticated")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// bearerToken extracts the JWT from the Authorization header, or (for the
// WebSocket upgrade, which cannot set headers from the browser) the
// `access_token` query parameter.
func bearerToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); h != "" {
		if after, ok := strings.CutPrefix(h, "Bearer "); ok {
			return strings.TrimSpace(after)
		}
	}
	return r.URL.Query().Get("access_token")
}

// UserID returns the authenticated user id, if the Authenticator ran.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}

// RequireUserID returns the user id or panics if absent — a programmer error
// meaning the route was not wrapped in Authenticator. chi.Recoverer -> 500.
func RequireUserID(ctx context.Context) uuid.UUID {
	id, ok := UserID(ctx)
	if !ok {
		panic("RequireUserID called on a route without the Authenticator middleware")
	}
	return id
}
