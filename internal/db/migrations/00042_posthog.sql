-- +goose Up
-- A workspace's PostHog project; the personal API key is sealed.
CREATE TABLE posthog_connections (
    workspace_id   TEXT    PRIMARY KEY REFERENCES workspaces (id) ON DELETE CASCADE,
    region         TEXT    NOT NULL CHECK (region IN ('eu', 'us')),
    project_id     TEXT    NOT NULL,
    sealed_key     TEXT    NOT NULL,
    goals          TEXT    NOT NULL,
    connected_by   TEXT,
    connected_at   INTEGER NOT NULL,
    synced_through INTEGER,
    last_sync_at   INTEGER,
    last_error     TEXT    NOT NULL,
    updated_at     INTEGER NOT NULL
) STRICT;

CREATE INDEX posthog_connections_sync ON posthog_connections (last_sync_at);

-- Daily counts of page views and goal events per page and traffic channel:
-- aggregates only, never visitor-level events.
CREATE TABLE web_daily (
    workspace_id TEXT    NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    day          INTEGER NOT NULL,
    path         TEXT    NOT NULL,
    channel      TEXT    NOT NULL,
    event        TEXT    NOT NULL,
    n            INTEGER NOT NULL,
    PRIMARY KEY (workspace_id, day, path, channel, event)
) STRICT;

CREATE INDEX web_daily_path ON web_daily (workspace_id, path, day);

-- +goose Down
DROP TABLE web_daily;
DROP TABLE posthog_connections;
