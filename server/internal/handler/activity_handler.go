package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/kanban/server/internal/httpx"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/service"
)

type ActivityHandler struct {
	activity *service.ActivityService
	log      *slog.Logger
}

func NewActivityHandler(activity *service.ActivityService, log *slog.Logger) *ActivityHandler {
	return &ActivityHandler{activity: activity, log: log}
}

// List GET /api/workspaces/{wsId}/activity?limit=N
func (h *ActivityHandler) List(w http.ResponseWriter, r *http.Request) {
	ws := middleware.WorkspaceID(r.Context())
	limit := int32(50)
	if q := r.URL.Query().Get("limit"); q != "" {
		if n, err := strconv.Atoi(q); err == nil {
			limit = int32(n)
		}
	}
	rows, err := h.activity.List(r.Context(), ws, limit)
	if err != nil {
		writeServiceError(w, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"activity": rows})
}
