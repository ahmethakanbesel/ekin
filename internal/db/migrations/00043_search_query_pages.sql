-- +goose Up
-- Which pages Google shows for which queries over the connection's window, as
-- one aggregate row per pair; each sync replaces them all. key is the query
-- folded, so a keyword finds its rows however it is cased.
CREATE TABLE search_query_pages (
    workspace_id TEXT    NOT NULL REFERENCES workspaces (id) ON DELETE CASCADE,
    key          TEXT    NOT NULL,
    query        TEXT    NOT NULL,
    page         TEXT    NOT NULL,
    clicks       INTEGER NOT NULL,
    impressions  INTEGER NOT NULL,
    position     REAL    NOT NULL,
    PRIMARY KEY (workspace_id, key, page)
) STRICT;

-- +goose Down
DROP TABLE search_query_pages;
