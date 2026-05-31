// Package handler holds HTTP adapters (Chi). Handlers decode requests, call a
// service, and encode the response. They NEVER touch the database (AGENTS.md §2).
package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/service"
	"github.com/kanban/server/pkg/db/generated"
)

// uuidParam parses a UUID path param from untrusted input; writes 400 and
// returns ok=false on failure (caller must return immediately).
func uuidParam(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	return httpx.ParseUUIDOrBadRequest(w, chi.URLParam(r, name))
}

type userDTO struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
}

type workspaceDTO struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
	Role string    `json:"role"`
}

type authResponse struct {
	Token      string         `json:"token"`
	User       userDTO        `json:"user"`
	Workspaces []workspaceDTO `json:"workspaces"`
}

func toUserDTO(u generated.User) userDTO {
	return userDTO{ID: u.ID, Email: u.Email, Name: u.Name}
}

func toWorkspaceDTOs(rows []generated.ListWorkspacesForUserRow) []workspaceDTO {
	out := make([]workspaceDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, workspaceDTO{ID: r.ID, Name: r.Name, Slug: r.Slug, Role: r.Role})
	}
	return out
}

func toAuthResponse(r *service.AuthResult) authResponse {
	return authResponse{
		Token:      r.Token,
		User:       toUserDTO(r.User),
		Workspaces: toWorkspaceDTOs(r.Workspaces),
	}
}

// writeServiceError maps domain errors to HTTP status codes. Unknown errors are
// logged and returned as a generic 500 (never leak internals to the client).
func writeServiceError(w http.ResponseWriter, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidEmail),
		errors.Is(err, service.ErrWeakPassword),
		errors.Is(err, service.ErrInvalidName),
		errors.Is(err, service.ErrInvalidTitle),
		errors.Is(err, service.ErrInvalidContent),
		errors.Is(err, service.ErrCrossBoardMove):
		httpx.WriteErrorCode(w, http.StatusUnprocessableEntity, err.Error(), "validation")
	case errors.Is(err, service.ErrEmailTaken):
		httpx.WriteErrorCode(w, http.StatusConflict, err.Error(), "email_taken")
	case errors.Is(err, service.ErrInvalidCredentials):
		httpx.WriteErrorCode(w, http.StatusUnauthorized, err.Error(), "invalid_credentials")
	case errors.Is(err, service.ErrSignupDisabled):
		httpx.WriteErrorCode(w, http.StatusForbidden, err.Error(), "signup_disabled")
	case errors.Is(err, service.ErrEmailNotAllowed):
		httpx.WriteErrorCode(w, http.StatusForbidden, err.Error(), "email_not_allowed")
	case errors.Is(err, service.ErrNotFound):
		httpx.WriteErrorCode(w, http.StatusNotFound, err.Error(), "not_found")
	default:
		log.Error("unhandled service error", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
