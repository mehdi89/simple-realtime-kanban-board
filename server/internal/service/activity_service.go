package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/internal/events"
	"github.com/kanban/server/pkg/db/generated"
)

// ActivityService writes derived audit rows from bus events and lists them.
type ActivityService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
	log  *slog.Logger
}

func NewActivityService(q *generated.Queries, pool *pgxpool.Pool, log *slog.Logger) *ActivityService {
	return &ActivityService{q: q, pool: pool, log: log}
}

// RegisterListener subscribes the activity writer to the bus. It MUST be
// registered before the realtime broadcaster (AGENTS.md §3) so a row exists by
// the time clients are notified.
func (s *ActivityService) RegisterListener(bus *events.Bus) {
	bus.Subscribe(func(e events.Event) {
		if e.ActorMemberID == uuid.Nil {
			return // no actor (shouldn't happen on workspace routes) — skip
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := s.q.CreateActivity(ctx, generated.CreateActivityParams{
			WorkspaceID: e.WorkspaceID,
			ActorType:   ActorMember,
			ActorID:     e.ActorMemberID,
			Resource:    e.Resource,
			Action:      e.Action,
			BoardID:     e.BoardID,
			IssueID:     e.IssueID,
		}); err != nil {
			s.log.Warn("activity write failed", "err", err, "ws", e.WorkspaceID)
		}
	})
}

func (s *ActivityService) List(
	ctx context.Context, wsID uuid.UUID, limit int32,
) ([]generated.ListActivityByWorkspaceRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.q.ListActivityByWorkspace(ctx, generated.ListActivityByWorkspaceParams{
		WorkspaceID: wsID,
		Limit:       limit,
	})
}
