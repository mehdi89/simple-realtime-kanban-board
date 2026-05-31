package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type WorkspaceService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewWorkspaceService(q *generated.Queries, pool *pgxpool.Pool) *WorkspaceService {
	return &WorkspaceService{q: q, pool: pool}
}

// ListForUser returns the workspaces the user belongs to, with their role.
func (s *WorkspaceService) ListForUser(ctx context.Context, userID uuid.UUID) ([]generated.ListWorkspacesForUserRow, error) {
	return s.q.ListWorkspacesForUser(ctx, userID)
}

// ListMembers returns the members of a workspace (for assignee selection and
// resolving actor names).
func (s *WorkspaceService) ListMembers(ctx context.Context, wsID uuid.UUID) ([]generated.ListWorkspaceMembersRow, error) {
	return s.q.ListWorkspaceMembers(ctx, wsID)
}

// CreatedWorkspace is a workspace plus the caller's role in it (always owner).
type CreatedWorkspace struct {
	Workspace generated.Workspace
	Role      string
}

// Create makes a new workspace owned by the user (workspace + owner membership
// in one transaction).
func (s *WorkspaceService) Create(ctx context.Context, userID uuid.UUID, name string) (*CreatedWorkspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidName
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	qtx := s.q.WithTx(tx)

	ws, err := createWorkspaceWithOwner(ctx, qtx, userID, name)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &CreatedWorkspace{Workspace: ws, Role: RoleOwner}, nil
}
