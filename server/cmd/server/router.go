package main

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/kanban/server/internal/handler"
	"github.com/kanban/server/internal/middleware"
)

type routerDeps struct {
	log            *slog.Logger
	allowedOrigins []string
	authn          func(http.Handler) http.Handler
	requireMember  func(http.Handler) http.Handler
	publish        func(http.Handler) http.Handler
	ws             http.HandlerFunc
	health         *handler.HealthHandler
	auth           *handler.AuthHandler
	workspace      *handler.WorkspaceHandler
	board          *handler.BoardHandler
	column         *handler.ColumnHandler
	issue          *handler.IssueHandler
	label          *handler.LabelHandler
	comment        *handler.CommentHandler
	activity       *handler.ActivityHandler
}

func newRouter(d routerDeps) http.Handler {
	r := chi.NewRouter()

	// Order matters: RequestID -> logging -> Recoverer (panics become logged 500s,
	// AGENTS.md §7) -> CORS.
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.RequestLogger(d.log))
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS(d.allowedOrigins))

	r.Get("/healthz", d.health.Healthz)
	r.Get("/readyz", d.health.Readyz)

	// WebSocket: authed by query-string JWT + Origin check inside the handler,
	// so it sits outside the Authorization-header auth group (AGENTS.md §4).
	r.Get("/ws", d.ws)

	r.Route("/api", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", d.auth.Signup)
			r.Post("/login", d.auth.Login)
			r.With(d.authn).Get("/me", d.auth.Me)
		})

		// Authenticated routes.
		r.Group(func(r chi.Router) {
			r.Use(d.authn)

			// Cross-workspace: list/create the user's own workspaces.
			r.Get("/workspaces", d.workspace.List)
			r.Post("/workspaces", d.workspace.Create)

			// Workspace-scoped (membership-gated). Every query inside filters by
			// workspace_id; RequireMember puts wsId + memberId + role in context.
			r.Route("/workspaces/{wsId}", func(r chi.Router) {
				r.Use(d.requireMember)
				// Emit a bus event after each successful mutation -> realtime fan-out.
				r.Use(d.publish)

				r.Get("/members", d.workspace.Members)
				r.Get("/activity", d.activity.List)

				r.Get("/boards", d.board.List)
				r.Post("/boards", d.board.Create)
				r.Get("/boards/{boardId}", d.board.Get)
				r.Patch("/boards/{boardId}", d.board.Update)
				r.Delete("/boards/{boardId}", d.board.Delete)
				r.Get("/boards/{boardId}/view", d.board.View)
				r.Post("/boards/{boardId}/columns", d.column.Create)

				r.Patch("/columns/{columnId}", d.column.Update)
				r.Delete("/columns/{columnId}", d.column.Delete)
				r.Post("/columns/{columnId}/issues", d.issue.Create)

				r.Get("/issues/{issueId}", d.issue.Detail)
				r.Patch("/issues/{issueId}", d.issue.Update)
				r.Delete("/issues/{issueId}", d.issue.Delete)
				r.Post("/issues/{issueId}/move", d.issue.Move)
				r.Post("/issues/{issueId}/assign", d.issue.Assign)
				r.Post("/issues/{issueId}/comments", d.comment.Create)
				r.Post("/issues/{issueId}/labels", d.issue.AddLabel)
				r.Delete("/issues/{issueId}/labels/{labelId}", d.issue.RemoveLabel)

				r.Get("/labels", d.label.List)
				r.Post("/labels", d.label.Create)
				r.Patch("/labels/{labelId}", d.label.Update)
				r.Delete("/labels/{labelId}", d.label.Delete)

				r.Delete("/comments/{commentId}", d.comment.Delete)
			})
		})
	})

	return r
}
