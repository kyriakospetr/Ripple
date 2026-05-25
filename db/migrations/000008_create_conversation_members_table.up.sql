CREATE TABLE conversation_members (
    user_id         uuid      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    conversation_id uuid      NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    joined_at       timestamp NOT NULL DEFAULT now(),
    last_read_at    timestamp,
    PRIMARY KEY (conversation_id, user_id)
);

CREATE INDEX ON conversation_members(user_id);