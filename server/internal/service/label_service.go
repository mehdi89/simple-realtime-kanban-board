package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type LabelService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewLabelService(q *generated.Queries, pool *pgxpool.Pool) *LabelService {
	return &LabelService{q: q, pool: pool}
}

const defaultLabelColor = "#6b7280"

func (s *LabelService) List(ctx context.Context, wsID uuid.UUID) ([]generated.Label, error) {
	return s.q.ListLabels(ctx, wsID)
}

func (s *LabelService) Create(ctx context.Context, wsID uuid.UUID, name, color string) (generated.Label, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return generated.Label{}, ErrInvalidName
	}
	if strings.TrimSpace(color) == "" {
		color = defaultLabelColor
	}
	return s.q.CreateLabel(ctx, generated.CreateLabelParams{WorkspaceID: wsID, Name: name, Color: color})
}

func (s *LabelService) Update(
	ctx context.Context, wsID, id uuid.UUID, name, color *string,
) (generated.Label, error) {
	cur, err := s.q.GetLabel(ctx, generated.GetLabelParams{ID: id, WorkspaceID: wsID})
	if err != nil {
		return generated.Label{}, notFound(err)
	}
	newName, newColor := cur.Name, cur.Color
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return generated.Label{}, ErrInvalidName
		}
		newName = trimmed
	}
	if color != nil && strings.TrimSpace(*color) != "" {
		newColor = *color
	}
	return s.q.UpdateLabel(ctx, generated.UpdateLabelParams{
		ID: id, WorkspaceID: wsID, Name: newName, Color: newColor,
	})
}

func (s *LabelService) Delete(ctx context.Context, wsID, id uuid.UUID) error {
	n, err := s.q.DeleteLabel(ctx, generated.DeleteLabelParams{ID: id, WorkspaceID: wsID})
	return rowsAffectedError(n, err)
}
