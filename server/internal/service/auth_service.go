package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kanban/server/internal/auth"
	"github.com/kanban/server/pkg/db/generated"
)

// SignupPolicy gates who may create an account (Phase 6).
type SignupPolicy struct {
	AllowSignup         bool
	AllowedEmails       []string
	AllowedEmailDomains []string
}

type AuthService struct {
	q      *generated.Queries
	pool   *pgxpool.Pool
	tokens *auth.TokenService
	policy SignupPolicy
}

func NewAuthService(
	q *generated.Queries, pool *pgxpool.Pool, tokens *auth.TokenService, policy SignupPolicy,
) *AuthService {
	return &AuthService{q: q, pool: pool, tokens: tokens, policy: policy}
}

// AuthResult is the common payload for signup/login/me.
type AuthResult struct {
	Token      string
	User       generated.User
	Workspaces []generated.ListWorkspacesForUserRow
}

// Signup creates a user, a default workspace, and an owner membership in one
// transaction, then returns a fresh token.
func (s *AuthService) Signup(ctx context.Context, email, password, name, workspaceName string) (*AuthResult, error) {
	email = strings.TrimSpace(email)
	if !validEmail(email) {
		return nil, ErrInvalidEmail
	}
	if len(password) < 8 {
		return nil, ErrWeakPassword
	}
	if !s.policy.AllowSignup {
		return nil, ErrSignupDisabled
	}
	if !emailAllowed(s.policy, email) {
		return nil, ErrEmailNotAllowed
	}

	name = strings.TrimSpace(name)
	if name == "" {
		name = localPart(email)
	}
	workspaceName = strings.TrimSpace(workspaceName)
	if workspaceName == "" {
		workspaceName = fmt.Sprintf("%s's Workspace", name)
	}

	hashed, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	qtx := s.q.WithTx(tx)

	user, err := qtx.CreateUser(ctx, generated.CreateUserParams{
		Email:          email,
		HashedPassword: &hashed,
		Name:           name,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	if _, err := createWorkspaceWithOwner(ctx, qtx, user.ID, workspaceName); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	return s.resultFor(ctx, user)
}

// Login verifies credentials and returns a token.
func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	user, err := s.q.GetUserByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if user.HashedPassword == nil || !auth.CheckPassword(*user.HashedPassword, password) {
		return nil, ErrInvalidCredentials
	}
	return s.resultFor(ctx, user)
}

// Me returns the user and their workspaces (no new token).
func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (generated.User, []generated.ListWorkspacesForUserRow, error) {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return generated.User{}, nil, ErrNotFound
		}
		return generated.User{}, nil, err
	}
	workspaces, err := s.q.ListWorkspacesForUser(ctx, userID)
	if err != nil {
		return generated.User{}, nil, err
	}
	return user, workspaces, nil
}

func (s *AuthService) resultFor(ctx context.Context, user generated.User) (*AuthResult, error) {
	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return nil, err
	}
	workspaces, err := s.q.ListWorkspacesForUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Token: token, User: user, Workspaces: workspaces}, nil
}

// --- helpers ---

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func validEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.Contains(domain, " ")
}

func localPart(email string) string {
	if at := strings.IndexByte(email, '@'); at > 0 {
		return email[:at]
	}
	return email
}

func emailAllowed(p SignupPolicy, email string) bool {
	if len(p.AllowedEmails) == 0 && len(p.AllowedEmailDomains) == 0 {
		return true
	}
	for _, e := range p.AllowedEmails {
		if strings.EqualFold(e, email) {
			return true
		}
	}
	domain := email[strings.IndexByte(email, '@')+1:]
	for _, d := range p.AllowedEmailDomains {
		if strings.EqualFold(d, domain) {
			return true
		}
	}
	return false
}
