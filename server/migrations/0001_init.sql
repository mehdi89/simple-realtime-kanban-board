-- 0001_init.sql — Phase 1: identity, workspaces, membership.
-- APPEND-ONLY. Never edit this file once applied; add a new numbered migration.

-- pgvector: installed but UNUSED in v1 (reserved for future embedding search).
-- The dev/self-host image (pgvector/pgvector:pg17) ships this extension.
CREATE EXTENSION IF NOT EXISTS vector;

-- gen_random_uuid() is built into Postgres core (>=13); no extension needed.

-- Global identity. NOT workspace-scoped (see AGENTS.md §5 exemption).
CREATE TABLE "user" (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email           TEXT        NOT NULL,
    -- NULL allowed for magic-link-only users (no password set).
    hashed_password TEXT,
    name            TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Case-insensitive unique email.
CREATE UNIQUE INDEX user_email_lower_key ON "user" (lower(email));

CREATE TABLE workspace (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT        NOT NULL,
    slug       TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Joins a user to a workspace with a role. The membership/lookup table is itself
-- exempt from the workspace_id-predicate rule (it IS the scoping mechanism).
CREATE TABLE member (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspace (id) ON DELETE CASCADE,
    user_id      UUID        NOT NULL REFERENCES "user" (id) ON DELETE CASCADE,
    role         TEXT        NOT NULL DEFAULT 'member'
                     CHECK (role IN ('owner', 'admin', 'member')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, user_id)
);

CREATE INDEX member_user_id_idx ON member (user_id);
CREATE INDEX member_workspace_id_idx ON member (workspace_id);
