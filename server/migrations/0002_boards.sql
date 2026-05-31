-- 0002_boards.sql — Phase 2: boards, columns, issues (cards), labels, comments.
-- APPEND-ONLY. Polymorphic actor fields use (type,id) with 'agent' reserved (§5).
-- position is DOUBLE PRECISION so a drag-reorder is a single-row midpoint update.

CREATE TABLE board (
    id           UUID             PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID             NOT NULL REFERENCES workspace (id) ON DELETE CASCADE,
    name         TEXT             NOT NULL,
    position     DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ      NOT NULL DEFAULT now()
);
CREATE INDEX board_workspace_idx ON board (workspace_id, position);

-- "column" is a SQL reserved word — must be quoted everywhere (like "user").
CREATE TABLE "column" (
    id         UUID             PRIMARY KEY DEFAULT gen_random_uuid(),
    board_id   UUID             NOT NULL REFERENCES board (id) ON DELETE CASCADE,
    name       TEXT             NOT NULL,
    position   DOUBLE PRECISION NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ      NOT NULL DEFAULT now()
);
CREATE INDEX column_board_idx ON "column" (board_id, position);

CREATE TABLE issue (
    id            UUID             PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id  UUID             NOT NULL REFERENCES workspace (id) ON DELETE CASCADE,
    board_id      UUID             NOT NULL REFERENCES board (id) ON DELETE CASCADE,
    column_id     UUID             NOT NULL REFERENCES "column" (id) ON DELETE CASCADE,
    title         TEXT             NOT NULL,
    content       TEXT             NOT NULL DEFAULT '',
    position      DOUBLE PRECISION NOT NULL DEFAULT 0,
    -- Polymorphic actors. assignee optional; creator required. 'agent' reserved.
    assignee_type TEXT CHECK (assignee_type IN ('member', 'agent')),
    assignee_id   UUID,
    creator_type  TEXT             NOT NULL CHECK (creator_type IN ('member', 'agent')),
    creator_id    UUID             NOT NULL,
    created_at    TIMESTAMPTZ      NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ      NOT NULL DEFAULT now(),
    -- assignee_type and assignee_id are both-or-neither.
    CONSTRAINT issue_assignee_pair CHECK (
        (assignee_type IS NULL) = (assignee_id IS NULL)
    )
);
CREATE INDEX issue_column_idx ON issue (column_id, position);
CREATE INDEX issue_workspace_idx ON issue (workspace_id);
CREATE INDEX issue_board_idx ON issue (board_id);

CREATE TABLE label (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspace (id) ON DELETE CASCADE,
    name         TEXT        NOT NULL,
    color        TEXT        NOT NULL DEFAULT '#6b7280',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, name)
);
CREATE INDEX label_workspace_idx ON label (workspace_id);

CREATE TABLE issue_label (
    issue_id UUID NOT NULL REFERENCES issue (id) ON DELETE CASCADE,
    label_id UUID NOT NULL REFERENCES label (id) ON DELETE CASCADE,
    PRIMARY KEY (issue_id, label_id)
);
CREATE INDEX issue_label_label_idx ON issue_label (label_id);

CREATE TABLE comment (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    issue_id    UUID        NOT NULL REFERENCES issue (id) ON DELETE CASCADE,
    author_type TEXT        NOT NULL CHECK (author_type IN ('member', 'agent')),
    author_id   UUID        NOT NULL,
    content     TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX comment_issue_idx ON comment (issue_id, created_at);
