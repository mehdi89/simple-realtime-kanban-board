package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type ColumnService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewColumnService(q *generated.Queries, pool *pgxpool.Pool) *ColumnService {
	return &ColumnService{q: q, pool: pool}
}

func (s *ColumnService) Create(ctx context.Context, wsID, boardID uuid.UUID, name string) (generated.Column, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return generated.Column{}, ErrInvalidName
	}
	// Verify the board is in this workspace before adding a column to it.
	if _, err := s.q.GetBoard(ctx, generated.GetBoardParams{ID: boardID, WorkspaceID: wsID}); err != nil {
		return generated.Column{}, notFound(err)
	}
	max, err := s.q.MaxColumnPosition(ctx, boardID)
	if err != nil {
		return generated.Column{}, err
	}
	return s.q.CreateColumn(ctx, generated.CreateColumnParams{
		BoardID: boardID, Name: name, Position: max + PositionStep,
	})
}

func (s *ColumnService) Get(ctx context.Context, wsID, id uuid.UUID) (generated.Column, error) {
	c, err := s.q.GetColumn(ctx, generated.GetColumnParams{ID: id, WorkspaceID: wsID})
	return c, notFound(err)
}

func (s *ColumnService) Update(
	ctx context.Context, wsID, id uuid.UUID, name *string, position *float64,
) (generated.Column, error) {
	cur, err := s.Get(ctx, wsID, id)
	if err != nil {
		return generated.Column{}, err
	}
	newName, newPos := cur.Name, cur.Position
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return generated.Column{}, ErrInvalidName
		}
		newName = trimmed
	}
	if position != nil {
		newPos = *position
	}
	return s.q.UpdateColumn(ctx, generated.UpdateColumnParams{
		ID: id, WorkspaceID: wsID, Name: newName, Position: newPos,
	})
}

func (s *ColumnService) Delete(ctx context.Context, wsID, id uuid.UUID) error {
	n, err := s.q.DeleteColumn(ctx, generated.DeleteColumnParams{ID: id, WorkspaceID: wsID})
	return rowsAffectedError(n, err)
}
