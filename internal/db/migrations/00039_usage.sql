-- +goose Up
-- A NULL billed amount keeps the whole ceiling reserved, including after a restart.
CREATE TABLE usage_reservations (
    workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    request_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    ceiling INTEGER NOT NULL CHECK (ceiling > 0),
    billed INTEGER CHECK (billed BETWEEN 0 AND ceiling),
    PRIMARY KEY (workspace_id, request_id)
) STRICT;
CREATE INDEX usage_month ON usage_reservations(workspace_id, created_at);

-- +goose Down
DROP TABLE usage_reservations;
