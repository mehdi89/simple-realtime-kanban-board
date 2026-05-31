package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
	log  *slog.Logger
}

func NewAuthHandler(auth *service.AuthService, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, log: log}
}

type signupRequest struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	Name          string `json:"name"`
	WorkspaceName string `json:"workspaceName"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Signup POST /api/auth/signup
func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	res, err := h.auth.Signup(r.Context(), req.Email, req.Password, req.Name, req.WorkspaceName)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, toAuthResponse(res))
}

// Login POST /api/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	res, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, toAuthResponse(res))
}

type meResponse struct {
	User       userDTO        `json:"user"`
	Workspaces []workspaceDTO `json:"workspaces"`
}

// Me GET /api/auth/me (authenticated)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.RequireUserID(r.Context())
	user, workspaces, err := h.auth.Me(r.Context(), userID)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, meResponse{
		User:       toUserDTO(user),
		Workspaces: toWorkspaceDTOs(workspaces),
	})
}
