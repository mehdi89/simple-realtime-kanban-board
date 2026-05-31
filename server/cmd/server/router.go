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
	health         *handler.HealthHandler
	auth           *handler.AuthHandler
	workspace      *handler.WorkspaceHandler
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

	r.Route("/api", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", d.auth.Signup)
			r.Post("/login", d.auth.Login)
			r.With(d.authn).Get("/me", d.auth.Me)
		})

		// Authenticated workspace routes.
		r.Group(func(r chi.Router) {
			r.Use(d.authn)
			r.Get("/workspaces", d.workspace.List)
			r.Post("/workspaces", d.workspace.Create)
		})
	})

	return r
}
