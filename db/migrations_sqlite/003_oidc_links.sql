-- +goose Up

CREATE TABLE IF NOT EXISTS oidc_links (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    issuer     TEXT NOT NULL,
    subject    TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    UNIQUE (issuer, subject)
);

CREATE INDEX IF NOT EXISTS idx_oidc_links_user_id ON oidc_links(user_id);
