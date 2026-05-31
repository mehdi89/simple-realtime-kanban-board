package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type BoardService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewBoardService(q *generated.Queries, pool *pgxpool.Pool) *BoardService {
	return &BoardService{q: q, pool: pool}
}

func (s *BoardService) List(ctx context.Context, wsID uuid.UUID) ([]generated.Board, error) {
	return s.q.ListBoards(ctx, wsID)
}

func (s *BoardService) Get(ctx context.Context, wsID, id uuid.UUID) (generated.Board, error) {
	b, err := s.q.GetBoard(ctx, generated.GetBoardParams{ID: id, WorkspaceID: wsID})
	return b, notFound(err)
}

func (s *BoardService) Create(ctx context.Context, wsID uuid.UUID, name string) (generated.Board, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return generated.Board{}, ErrInvalidName
	}
	max, err := s.q.MaxBoardPosition(ctx, wsID)
	if err != nil {
		return generated.Board{}, err
	}
	return s.q.CreateBoard(ctx, generated.CreateBoardParams{
		WorkspaceID: wsID,
		Name:        name,
		Position:    max + PositionStep,
	})
}

func (s *BoardService) Update(
	ctx context.Context, wsID, id uuid.UUID, name *string, position *float64,
) (generated.Board, error) {
	cur, err := s.Get(ctx, wsID, id)
	if err != nil {
		return generated.Board{}, err
	}
	newName, newPos := cur.Name, cur.Position
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return generated.Board{}, ErrInvalidName
		}
		newName = trimmed
	}
	if position != nil {
		newPos = *position
	}
	return s.q.UpdateBoard(ctx, generated.UpdateBoardParams{
		ID: id, WorkspaceID: wsID, Name: newName, Position: newPos,
	})
}

func (s *BoardService) Delete(ctx context.Context, wsID, id uuid.UUID) error {
	n, err := s.q.DeleteBoard(ctx, generated.DeleteBoardParams{ID: id, WorkspaceID: wsID})
	return rowsAffectedError(n, err)
}

// BoardView is the full payload to render a board: the board, its columns, all
// its issues, and the issue<->label pairs. The frontend resolves assignee names
// from the separately-fetched member list.
type BoardView struct {
	Board       generated.Board
	Columns     []generated.Column
	Issues      []generated.Issue
	IssueLabels []generated.IssueLabel
}

func (s *BoardService) View(ctx context.Context, wsID, boardID uuid.UUID) (*BoardView, error) {
	board, err := s.Get(ctx, wsID, boardID)
	if err != nil {
		return nil, err
	}
	columns, err := s.q.ListColumnsByBoard(ctx, boardID)
	if err != nil {
		return nil, err
	}
	issues, err := s.q.ListIssuesByBoard(ctx, generated.ListIssuesByBoardParams{
		BoardID: boardID, WorkspaceID: wsID,
	})
	if err != nil {
		return nil, err
	}
	issueLabels, err := s.q.ListIssueLabelsByBoard(ctx, generated.ListIssueLabelsByBoardParams{
		BoardID: boardID, WorkspaceID: wsID,
	})
	if err != nil {
		return nil, err
	}
	return &BoardView{Board: board, Columns: columns, Issues: issues, IssueLabels: issueLabels}, nil
}
