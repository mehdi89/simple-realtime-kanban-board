-- 0003_activity.sql — Phase 5: derived audit rows written by an event listener.
-- APPEND-ONLY. Polymorphic actor (member|agent); 'agent' reserved (§5).

CREATE TABLE activity (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID        NOT NULL REFERENCES workspace (id) ON DELETE CASCADE,
    actor_type   TEXT        NOT NULL CHECK (actor_type IN ('member', 'agent')),
    actor_id     UUID        NOT NULL,
    resource     TEXT        NOT NULL, -- board | column | issue | label | comment
    action       TEXT        NOT NULL, -- created | updated | deleted | moved | assigned
    board_id     UUID,
    issue_id     UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX activity_workspace_idx ON activity (workspace_id, created_at DESC);
