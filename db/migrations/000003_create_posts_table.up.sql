CREATE TYPE post_status AS ENUM (
    'published',
    'archived',
    'deleted'
    );

CREATE TABLE posts (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    content    varchar(280),
    image_key    text,
    status     post_status  NOT NULL DEFAULT 'published',
    creator_id uuid         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamp    NOT NULL DEFAULT now(),
    updated_at timestamp    NOT NULL DEFAULT now()
);

CREATE INDEX ON posts(creator_id);
CREATE INDEX ON posts(created_at DESC);
CREATE INDEX ON posts(created_at DESC, id DESC)
WHERE status = 'published';
