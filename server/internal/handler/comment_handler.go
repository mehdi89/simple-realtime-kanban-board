package handler

import (
	"log/slog"
	"net/http"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type CommentHandler struct {
	comments *service.CommentService
	log      *slog.Logger
}

func NewCommentHandler(comments *service.CommentService, log *slog.Logger) *CommentHandler {
	return &CommentHandler{comments: comments, log: log}
}

type createCommentRequest struct {
	Content string `json:"content"`
}

// Create POST /issues/{issueId}/comments
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	member := middleware.MemberID(r.Context())
	issueID, ok := uuidParam(w, r, "issueId")
	if !ok {
		return
	}
	var req createCommentRequest
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	c, err := h.comments.Create(r.Context(), ws, issueID, member, req.Content)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"comment": c})
}

// Delete DELETE /comments/{commentId}
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	id, ok := uuidParam(w, r, "commentId")
	if !ok {
		return
	}
	if err := h.comments.Delete(r.Context(), ws, id); err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
