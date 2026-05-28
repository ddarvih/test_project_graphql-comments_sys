-- +goose Up

CREATE TABLE IF NOT EXISTS posts (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title             TEXT        NOT NULL,
    content           TEXT        NOT NULL,
    author_id         TEXT        NOT NULL,
    comments_disabled BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS comments (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id    UUID        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_id  UUID        REFERENCES comments(id) ON DELETE CASCADE,
    author_id  TEXT        NOT NULL,
    content    TEXT        NOT NULL CHECK (LENGTH(content) <= 2000),
    path       TEXT        NOT NULL, -- materialized path: "rootID.childID.grandchildID"
    depth      INT         NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_posts_created_at ON posts (created_at, id);

CREATE INDEX idx_comments_post_root    ON comments (post_id, created_at, id) WHERE parent_id IS NULL;
CREATE INDEX idx_comments_parent       ON comments (parent_id, created_at, id);
-- +goose Down

DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS posts;
