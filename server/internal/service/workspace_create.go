package service

import (
	"context"
	"fmt"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/kanban/server/pkg/db/generated"
)

// slugify turns a workspace name into a URL-safe slug.
func slugify(s string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "workspace"
	}
	return out
}

// ensureUniqueSlug returns base, or base-2, base-3…, falling back to a random
// suffix. q may be a tx-scoped Queries so the check participates in the same tx.
func ensureUniqueSlug(ctx context.Context, q *generated.Queries, base string) (string, error) {
	candidate := base
	for i := 1; i <= 50; i++ {
		exists, err := q.WorkspaceSlugExists(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i+1)
	}
	return fmt.Sprintf("%s-%s", base, uuid.NewString()[:8]), nil
}

// createWorkspaceWithOwner creates a workspace and an owner membership for the
// user, using whatever Queries handle it is given (tx-scoped from signup, or
// pool-backed within WorkspaceService.Create). Caller owns the transaction.
func createWorkspaceWithOwner(
	ctx context.Context, q *generated.Queries, userID uuid.UUID, name string,
) (generated.Workspace, error) {
	slug, err := ensureUniqueSlug(ctx, q, slugify(name))
	if err != nil {
		return generated.Workspace{}, err
	}
	ws, err := q.CreateWorkspace(ctx, generated.CreateWorkspaceParams{Name: name, Slug: slug})
	if err != nil {
		return generated.Workspace{}, err
	}
	if _, err := q.CreateMember(ctx, generated.CreateMemberParams{
		WorkspaceID: ws.ID,
		UserID:      userID,
		Role:        RoleOwner,
	}); err != nil {
		return generated.Workspace{}, err
	}
	return ws, nil
}

// Role constants (the TEXT CHECK values from migration 0001).
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)
