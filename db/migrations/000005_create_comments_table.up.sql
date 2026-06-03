CREATE TYPE comment_status AS ENUM (
    'active',
    'edited',
    'deleted'
    );

CREATE TABLE comments (
    id         uuid           PRIMARY KEY DEFAULT uuidv7(),
    content    varchar(280)   NOT NULL,
    author_id    uuid           NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id    uuid           NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_id  uuid           REFERENCES comments(id) ON DELETE CASCADE,
    status     comment_status NOT NULL DEFAULT 'active',
    created_at timestamp      NOT NULL DEFAULT now(),
    updated_at timestamp      NOT NULL DEFAULT now()
);

CREATE INDEX ON comments(post_id, created_at DESC);
CREATE INDEX ON comments(parent_id, created_at DESC);
CREATE INDEX ON comments(author_id);