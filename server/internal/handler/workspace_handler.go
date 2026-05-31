package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type WorkspaceHandler struct {
	ws  *service.WorkspaceService
	log *slog.Logger
}

func NewWorkspaceHandler(ws *service.WorkspaceService, log *slog.Logger) *WorkspaceHandler {
	return &WorkspaceHandler{ws: ws, log: log}
}

type workspacesResponse struct {
	Workspaces []workspaceDTO `json:"workspaces"`
}

// List GET /api/workspaces (authenticated)
func (h *WorkspaceHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.RequireUserID(r.Context())
	rows, err := h.ws.ListForUser(r.Context(), userID)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, workspacesResponse{Workspaces: toWorkspaceDTOs(rows)})
}

// Members GET /api/workspaces/{wsId}/members (membership-gated)
func (h *WorkspaceHandler) Members(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	members, err := h.ws.ListMembers(r.Context(), ws)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"members": members})
}

type createWorkspaceRequest struct {
	Name string `json:"name"`
}

type workspaceResponse struct {
	Workspace workspaceDTO `json:"workspace"`
}

// Create POST /api/workspaces (authenticated)
func (h *WorkspaceHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.RequireUserID(r.Context())
	var req createWorkspaceRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	created, err := h.ws.Create(r.Context(), userID, req.Name)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, workspaceResponse{
		Workspace: workspaceDTO{
			ID:   created.Workspace.ID,
			Name: created.Workspace.Name,
			Slug: created.Workspace.Slug,
			Role: created.Role,
		},
	})
}
