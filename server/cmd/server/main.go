// Command server is the HTTP/WS API entrypoint. All wiring happens here via
// constructors — no globals, no init() (AGENTS.md §2).
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kanban/server/internal/auth"
	"github.com/kanban/server/internal/config"
	"github.com/kanban/server/internal/events"
	"github.com/kanban/server/internal/handler"
	"github.com/kanban/server/internal/logging"
	"github.com/kanban/server/internal/middleware"
	"github.com/kanban/server/internal/realtime"
	"github.com/kanban/server/internal/service"
	"github.com/kanban/server/pkg/db"
	"github.com/kanban/server/pkg/db/generated"
)

func main() {
	cfg, err := config.Load()
	log := logging.New(cfg.LogFormat)
	if err != nil {
		log.Error("configuration error", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := generated.New(pool)
	tokens := auth.NewTokenService(cfg.JWTSecret, cfg.JWTTTL)

	// Realtime: in-process event bus -> listeners -> WebSocket hub.
	bus := events.NewBus()
	hub := realtime.NewHub()

	authSvc := service.NewAuthService(queries, pool, tokens, service.SignupPolicy{
		AllowSignup:         cfg.AllowSignup,
		AllowedEmails:       cfg.AllowedEmails,
		AllowedEmailDomains: cfg.AllowedEmailDomains,
	})
	wsSvc := service.NewWorkspaceService(queries, pool)
	boardSvc := service.NewBoardService(queries, pool)
	columnSvc := service.NewColumnService(queries, pool)
	issueSvc := service.NewIssueService(queries, pool)
	labelSvc := service.NewLabelService(queries, pool)
	commentSvc := service.NewCommentService(queries, pool)
	activitySvc := service.NewActivityService(queries, pool, log)

	// Listener order is load-bearing (AGENTS.md §3): the activity writer
	// (subscriber, persists derived state) registers BEFORE the realtime
	// broadcaster (notification) so the row exists before clients are told.
	activitySvc.RegisterListener(bus)
	realtime.RegisterBroadcaster(bus, hub)

	router := newRouter(routerDeps{
		log:            log,
		allowedOrigins: cfg.AllowedOrigins,
		authn:          middleware.Authenticator(tokens),
		requireMember:  middleware.RequireMember(queries),
		publish:        middleware.PublishMutations(bus),
		ws:             hub.ServeWS(tokens, queries, cfg.AllowedOrigins),
		health:         handler.NewHealthHandler(pool),
		auth:           handler.NewAuthHandler(authSvc, log),
		workspace:      handler.NewWorkspaceHandler(wsSvc, log),
		board:          handler.NewBoardHandler(boardSvc, log),
		column:         handler.NewColumnHandler(columnSvc, log),
		issue:          handler.NewIssueHandler(issueSvc, log),
		label:          handler.NewLabelHandler(labelSvc, log),
		comment:        handler.NewCommentHandler(commentSvc, log),
		activity:       handler.NewActivityHandler(activitySvc, log),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		// No WriteTimeout: /ws connections are long-lived (Phase 4).
	}

	go func() {
		log.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen failed", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down")
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
	}
}
