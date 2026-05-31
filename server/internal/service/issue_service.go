package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/pkg/db/generated"
)

type IssueService struct {
	q    *generated.Queries
	pool *pgxpool.Pool
}

func NewIssueService(q *generated.Queries, pool *pgxpool.Pool) *IssueService {
	return &IssueService{q: q, pool: pool}
}

func (s *IssueService) Get(ctx context.Context, wsID, id uuid.UUID) (generated.Issue, error) {
	i, err := s.q.GetIssue(ctx, generated.GetIssueParams{ID: id, WorkspaceID: wsID})
	return i, notFound(err)
}

// Create adds an issue at the end of the given column. creator is the calling
// member (polymorphic actor 'member').
func (s *IssueService) Create(
	ctx context.Context, wsID, columnID, creatorMemberID uuid.UUID, title, content string,
) (generated.Issue, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return generated.Issue{}, ErrInvalidTitle
	}
	col, err := s.q.GetColumn(ctx, generated.GetColumnParams{ID: columnID, WorkspaceID: wsID})
	if err != nil {
		return generated.Issue{}, notFound(err)
	}
	max, err := s.q.MaxIssuePosition(ctx, columnID)
	if err != nil {
		return generated.Issue{}, err
	}
	return s.q.CreateIssue(ctx, generated.CreateIssueParams{
		WorkspaceID: wsID,
		BoardID:     col.BoardID,
		ColumnID:    columnID,
		Title:       title,
		Content:     content,
		Position:    max + PositionStep,
		CreatorType: ActorMember,
		CreatorID:   creatorMemberID,
	})
}

func (s *IssueService) UpdateContent(
	ctx context.Context, wsID, id uuid.UUID, title, content *string,
) (generated.Issue, error) {
	cur, err := s.Get(ctx, wsID, id)
	if err != nil {
		return generated.Issue{}, err
	}
	newTitle, newContent := cur.Title, cur.Content
	if title != nil {
		trimmed := strings.TrimSpace(*title)
		if trimmed == "" {
			return generated.Issue{}, ErrInvalidTitle
		}
		newTitle = trimmed
	}
	if content != nil {
		newContent = *content
	}
	return s.q.UpdateIssue(ctx, generated.UpdateIssueParams{
		ID: id, WorkspaceID: wsID, Title: newTitle, Content: newContent,
	})
}

// Move places an issue at a position within a column on the SAME board.
func (s *IssueService) Move(
	ctx context.Context, wsID, id, columnID uuid.UUID, position float64,
) (generated.Issue, error) {
	cur, err := s.Get(ctx, wsID, id)
	if err != nil {
		return generated.Issue{}, err
	}
	col, err := s.q.GetColumn(ctx, generated.GetColumnParams{ID: columnID, WorkspaceID: wsID})
	if err != nil {
		return generated.Issue{}, notFound(err)
	}
	if col.BoardID != cur.BoardID {
		return generated.Issue{}, ErrCrossBoardMove
	}
	return s.q.MoveIssue(ctx, generated.MoveIssueParams{
		ID: id, WorkspaceID: wsID, ColumnID: columnID, Position: position,
	})
}

// Assign sets (or clears, when memberID is nil) the assignee. A non-nil member
// must belong to the workspace.
func (s *IssueService) Assign(
	ctx context.Context, wsID, id uuid.UUID, memberID *uuid.UUID,
) (generated.Issue, error) {
	if _, err := s.Get(ctx, wsID, id); err != nil {
		return generated.Issue{}, err
	}
	var atype *string
	if memberID != nil {
		ok, err := s.q.MemberExistsInWorkspace(ctx, generated.MemberExistsInWorkspaceParams{
			ID: *memberID, WorkspaceID: wsID,
		})
		if err != nil {
			return generated.Issue{}, err
		}
		if !ok {
			return generated.Issue{}, ErrNotFound
		}
		t := ActorMember
		atype = &t
	}
	return s.q.AssignIssue(ctx, generated.AssignIssueParams{
		ID: id, WorkspaceID: wsID, AssigneeType: atype, AssigneeID: memberID,
	})
}

func (s *IssueService) Delete(ctx context.Context, wsID, id uuid.UUID) error {
	n, err := s.q.DeleteIssue(ctx, generated.DeleteIssueParams{ID: id, WorkspaceID: wsID})
	return rowsAffectedError(n, err)
}

// AddLabel attaches a label to an issue (both must be in the workspace).
func (s *IssueService) AddLabel(ctx context.Context, wsID, issueID, labelID uuid.UUID) error {
	if _, err := s.Get(ctx, wsID, issueID); err != nil {
		return err
	}
	if _, err := s.q.GetLabel(ctx, generated.GetLabelParams{ID: labelID, WorkspaceID: wsID}); err != nil {
		return notFound(err)
	}
	return s.q.AddIssueLabel(ctx, generated.AddIssueLabelParams{IssueID: issueID, LabelID: labelID})
}

func (s *IssueService) RemoveLabel(ctx context.Context, wsID, issueID, labelID uuid.UUID) error {
	if _, err := s.Get(ctx, wsID, issueID); err != nil {
		return err
	}
	n, err := s.q.RemoveIssueLabel(ctx, generated.RemoveIssueLabelParams{IssueID: issueID, LabelID: labelID})
	return rowsAffectedError(n, err)
}

// IssueDetail is an issue plus its labels and comments.
type IssueDetail struct {
	Issue    generated.Issue
	Labels   []generated.Label
	Comments []generated.Comment
}

func (s *IssueService) Detail(ctx context.Context, wsID, id uuid.UUID) (*IssueDetail, error) {
	issue, err := s.Get(ctx, wsID, id)
	if err != nil {
		return nil, err
	}
	labels, err := s.q.ListLabelsForIssue(ctx, id)
	if err != nil {
		return nil, err
	}
	comments, err := s.q.ListCommentsByIssue(ctx, id)
	if err != nil {
		return nil, err
	}
	return &IssueDetail{Issue: issue, Labels: labels, Comments: comments}, nil
}
