package service

import (
	"errors"

	"github.com/jackc/pgx/v5"
)

// PositionStep is the gap left between fractional positions on append, so that
// inserting/reordering between two items is a single midpoint update, never a
// full reindex (AGENTS.md §5).
const PositionStep = 1024.0

// ActorMember is the polymorphic actor type for a workspace member. The 'agent'
// type is reserved (AGENTS.md §5) and unused in v1.
const ActorMember = "member"

// notFound maps pgx's no-rows sentinel to the domain ErrNotFound; other errors
// pass through. Used by every scoped :one read.
func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// rowsAffectedError turns a 0-rows :execrows result into ErrNotFound (the row
// either does not exist or is not in this workspace — both are 404 to caller).
func rowsAffectedError(n int64, err error) error {
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
