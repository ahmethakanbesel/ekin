-- +goose Up
ALTER TABLE search_metrics RENAME TO previous_search_metrics;
DROP INDEX search_metrics_key;
CREATE TABLE search_metrics (
    workspace_id TEXT    NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    dimension    TEXT    NOT NULL CHECK (dimension IN ('page', 'query', 'ai_daily')),
    day          INTEGER NOT NULL,
    key          TEXT    NOT NULL,
    clicks       INTEGER NOT NULL,
    impressions  INTEGER NOT NULL,
    position     REAL    NOT NULL,
    PRIMARY KEY (workspace_id, dimension, day, key)
) STRICT;

CREATE INDEX search_metrics_key ON search_metrics (workspace_id, dimension, key, day);
INSERT INTO search_metrics SELECT * FROM previous_search_metrics;
DROP TABLE previous_search_metrics;

-- +goose Down
ALTER TABLE search_metrics RENAME TO previous_search_metrics;
DROP INDEX search_metrics_key;
CREATE TABLE search_metrics (
    workspace_id TEXT    NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    dimension    TEXT    NOT NULL CHECK (dimension IN ('page', 'query')),
    day          INTEGER NOT NULL,
    key          TEXT    NOT NULL,
    clicks       INTEGER NOT NULL,
    impressions  INTEGER NOT NULL,
    position     REAL    NOT NULL,
    PRIMARY KEY (workspace_id, dimension, day, key)
) STRICT;

CREATE INDEX search_metrics_key ON search_metrics (workspace_id, dimension, key, day);
INSERT INTO search_metrics SELECT * FROM previous_search_metrics WHERE dimension <> 'ai_daily';
DROP TABLE previous_search_metrics;
