package handler

import (
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type IssueHandler struct {
	issues *service.IssueService
	log    *slog.Logger
}

func NewIssueHandler(issues *service.IssueService, log *slog.Logger) *IssueHandler {
	return &IssueHandler{issues: issues, log: log}
}

type createIssueRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// Create POST /columns/{columnId}/issues
func (h *IssueHandler) Create(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	member := middleware.MemberID(r.Context())
	columnID, ok := uuidParam(w, r, "columnId")
	if !ok {
		return
	}
	var req createIssueRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	i, err := h.issues.Create(r.Context(), ws, columnID, member, req.Title, req.Content)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"issue": i})
}

// Detail GET /issues/{issueId}
func (h *IssueHandler) Detail(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	d, err := h.issues.Detail(r.Context(), ws, id)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"issue":    d.Issue,
		"labels":   d.Labels,
		"comments": d.Comments,
	})
}

type updateIssueRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

// Update PATCH /issues/{issueId}
func (h *IssueHandler) Update(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	var req updateIssueRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	i, err := h.issues.UpdateContent(r.Context(), ws, id, req.Title, req.Content)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"issue": i})
}

type moveIssueRequest struct {
	ColumnID uuid.UUID `json:"columnId"`
	Position float64   `json:"position"`
}

// Move POST /issues/{issueId}/move
func (h *IssueHandler) Move(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	var req moveIssueRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	if req.ColumnID == uuid.Nil {
		httpx.WriteError(w, http.StatusBadRequest, "columnId is required")
		return
	}
	i, err := h.issues.Move(r.Context(), ws, id, req.ColumnID, req.Position)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"issue": i})
}

type assignIssueRequest struct {
	MemberID *uuid.UUID `json:"memberId"`
}

// Assign POST /issues/{issueId}/assign  (memberId null = unassign)
func (h *IssueHandler) Assign(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	var req assignIssueRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	i, err := h.issues.Assign(r.Context(), ws, id, req.MemberID)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"issue": i})
}

// Delete DELETE /issues/{issueId}
func (h *IssueHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	if err := h.issues.Delete(r.Context(), ws, id); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type addLabelRequest struct {
	LabelID uuid.UUID `json:"labelId"`
}

// AddLabel POST /issues/{issueId}/labels
func (h *IssueHandler) AddLabel(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	issueID, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	var req addLabelRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	if req.LabelID == uuid.Nil {
		httpx.WriteError(w, http.StatusBadRequest, "labelId is required")
		return
	}
	if err := h.issues.AddLabel(r.Context(), ws, issueID, req.LabelID); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveLabel DELETE /issues/{issueId}/labels/{labelId}
func (h *IssueHandler) RemoveLabel(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	issueID, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	labelID, ok := uuidParam(w, r, "labelId")
	if !ok {
		return
	}
	if err := h.issues.RemoveLabel(r.Context(), ws, issueID, labelID); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
