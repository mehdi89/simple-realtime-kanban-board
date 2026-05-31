package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type BoardHandler struct {
	boards *service.BoardService
	log    *slog.Logger
}

func NewBoardHandler(boards *service.BoardService, log *slog.Logger) *BoardHandler {
	return &BoardHandler{boards: boards, log: log}
}

func (h *BoardHandler) List(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	boards, err := h.boards.List(r.Context(), ws)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"boards": boards})
}

type boardWriteRequest struct {
	Name     *string  `json:"name"`
	Position *float64 `json:"position"`
}

func (h *BoardHandler) Create(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	var req boardWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	name := ""
	if req.Name != nil {
		name = *req.Name
	}
	b, err := h.boards.Create(r.Context(), ws, name)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"board": b})
}

func (h *BoardHandler) Get(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "boardId")
	if !ok {
		return
	}
	b, err := h.boards.Get(r.Context(), ws, id)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"board": b})
}

func (h *BoardHandler) Update(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "boardId")
	if !ok {
		return
	}
	var req boardWriteRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	b, err := h.boards.Update(r.Context(), ws, id, req.Name, req.Position)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"board": b})
}

func (h *BoardHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "boardId")
	if !ok {
		return
	}
	if err := h.boards.Delete(r.Context(), ws, id); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *BoardHandler) View(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "boardId")
	if !ok {
		return
	}
	v, err := h.boards.View(r.Context(), ws, id)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"board":       v.Board,
		"columns":     v.Columns,
		"issues":      v.Issues,
		"issueLabels": v.IssueLabels,
	})
}
