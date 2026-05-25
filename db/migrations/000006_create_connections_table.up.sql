CREATE TABLE connections (
    user_id uuid      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_id   uuid      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at   timestamp NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, actor_id)
);

CREATE INDEX ON connections(actor_id);