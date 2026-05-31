// Package server holds module-root assets embedded into binaries.
package server

import "embed"

// MigrationsFS embeds the numbered, append-only SQL migrations so the migrate
// binary is self-contained (no files to ship alongside it). Paths are of the
// form "migrations/0001_init.sql". See AGENTS.md §5.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS
