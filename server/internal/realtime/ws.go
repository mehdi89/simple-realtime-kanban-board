package realtime

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/kanban/server/internal/auth"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/pkg/db/generated"
)

// ServeWS handles GET /ws?access_token=<jwt>&workspace=<wsId>. It verifies the
// token, checks the Origin against the allowlist, confirms the user is a member
// of the workspace, then upgrades and registers the connection (AGENTS.md §4).
// The browser cannot set Authorization on a WS upgrade, so the token rides in
// the query string.
func (h *Hub) ServeWS(
	tokens *auth.TokenService, q *generated.Queries, allowedOrigins []string,
) http.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "" || middleware.OriginAllowed(allowedOrigins, origin)
		},
	}

	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := tokens.Verify(r.URL.Query().Get("access_token"))
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		workspaceID, err := uuid.Parse(r.URL.Query().Get("workspace"))
		if err != nil {
			http.Error(w, "invalid workspace", http.StatusBadRequest)
			return
		}
		if _, err := q.GetMembership(r.Context(), generated.GetMembershipParams{
			WorkspaceID: workspaceID,
			UserID:      userID,
		}); err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return // Upgrade already wrote an error response.
		}
		client := &Client{
			hub:         h,
			conn:        conn,
			workspaceID: workspaceID,
			userID:      userID,
			send:        make(chan []byte, sendBufferSize),
		}
		h.add(client)
		go client.writePump()
		go client.readPump()
	}
}
