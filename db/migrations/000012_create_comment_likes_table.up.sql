CREATE TABLE comment_likes (
    id         uuid      PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    comment_id uuid      NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    created_at timestamp NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX ON comment_likes(user_id, comment_id);
CREATE INDEX ON comment_likes(comment_id);
