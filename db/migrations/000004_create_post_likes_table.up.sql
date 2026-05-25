CREATE TABLE post_likes (
    id         uuid      PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id    uuid      NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    created_at timestamp NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX ON post_likes(user_id, post_id);
CREATE INDEX ON post_likes(post_id);