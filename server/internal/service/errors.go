// Package service holds business logic. Services own transactions, call
// multiple queries, and (from Phase 2) emit events. Handlers call services;
// services never touch HTTP (AGENTS.md §2).
package service

import "errors"

var (
	// Validation (-> 422).
	ErrInvalidEmail   = errors.New("a valid email is required")
	ErrWeakPassword   = errors.New("password must be at least 8 characters")
	ErrInvalidName    = errors.New("name is required")
	ErrInvalidTitle   = errors.New("title is required")
	ErrInvalidContent = errors.New("content is required")
	ErrCrossBoardMove = errors.New("cannot move an issue to a column on a different board")

	// Auth (-> 401 / 403 / 409).
	ErrEmailTaken         = errors.New("email is already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrSignupDisabled     = errors.New("signups are disabled")
	ErrEmailNotAllowed    = errors.New("this email is not permitted to sign up")

	// Generic (-> 404).
	ErrNotFound = errors.New("not found")
)
