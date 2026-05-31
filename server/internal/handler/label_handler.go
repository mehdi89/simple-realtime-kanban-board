package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type LabelHandler struct {
	labels *service.LabelService
	log    *slog.Logger
}

func NewLabelHandler(labels *service.LabelService, log *slog.Logger) *LabelHandler {
	return &LabelHandler{labels: labels, log: log}
}

func (h *LabelHandler) List(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	labels, err := h.labels.List(r.Context(), ws)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"labels": labels})
}

type labelWriteRequest struct {
	Name  *string `json:"name"`
	Color *string `json:"color"`
}

func (h *LabelHandler) Create(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	var req labelWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	name, color := "", ""
	if req.Name != nil {
		name = *req.Name
	}
	if req.Color != nil {
		color = *req.Color
	}
	l, err := h.labels.Create(r.Context(), ws, name, color)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"label": l})
}

func (h *LabelHandler) Update(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "labelId")
	if !ok {
		return
	}
	var req labelWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	l, err := h.labels.Update(r.Context(), ws, id, req.Name, req.Color)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"label": l})
}

func (h *LabelHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "labelId")
	if !ok {
		return
	}
	if err := h.labels.Delete(r.Context(), ws, id); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
