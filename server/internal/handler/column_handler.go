package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type ColumnHandler struct {
	columns *service.ColumnService
	log     *slog.Logger
}

func NewColumnHandler(columns *service.ColumnService, log *slog.Logger) *ColumnHandler {
	return &ColumnHandler{columns: columns, log: log}
}

type columnWriteRequest struct {
	Name     *string  `json:"name"`
	Position *float64 `json:"position"`
}

// Create POST /boards/{boardId}/columns
func (h *ColumnHandler) Create(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	boardID, ok := uuidParam(w, r, "boardId")
	if !ok {
		return
	}
	var req columnWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	name := ""
	if req.Name != nil {
		name = *req.Name
	}
	c, err := h.columns.Create(r.Context(), ws, boardID, name)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"column": c})
}

// Update PATCH /columns/{columnId}
func (h *ColumnHandler) Update(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "columnId")
	if !ok {
		return
	}
	var req columnWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	c, err := h.columns.Update(r.Context(), ws, id, req.Name, req.Position)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"column": c})
}

// Delete DELETE /columns/{columnId}
func (h *ColumnHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "columnId")
	if !ok {
		return
	}
	if err := h.columns.Delete(r.Context(), ws, id); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
