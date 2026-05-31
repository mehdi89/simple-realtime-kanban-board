package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type CommentService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewCommentService(q *generated.Queries, pool *pgxpool.Pool) *CommentService {
	return &CommentService{q: q, pool: pool}
}

// Create posts a comment authored by the calling member on an issue in the ws.
func (s *CommentService) Create(
	ctx context.Context, wsID, issueID, authorMemberID uuid.UUID, content string,
) (generated.Comment, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return generated.Comment{}, ErrInvalidContent
	}
	if _, err := s.q.GetIssue(ctx, generated.GetIssueParams{ID: issueID, WorkspaceID: wsID}); err != nil {
		return generated.Comment{}, notFound(err)
	}
	return s.q.CreateComment(ctx, generated.CreateCommentParams{
		IssueID:    issueID,
		AuthorType: ActorMember,
		AuthorID:   authorMemberID,
		Content:    content,
	})
}

func (s *CommentService) Delete(ctx context.Context, wsID, id uuid.UUID) error {
	n, err := s.q.DeleteComment(ctx, generated.DeleteCommentParams{ID: id, WorkspaceID: wsID})
	return rowsAffectedError(n, err)
}
