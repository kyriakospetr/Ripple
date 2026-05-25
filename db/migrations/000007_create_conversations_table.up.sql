CREATE TABLE conversations (
    id              uuid         PRIMARY KEY DEFAULT uuidv7(),
    name            varchar(100),
    is_group        boolean      NOT NULL DEFAULT false,
    creator_id      uuid         NOT NULL REFERENCES users(id),
    last_message_id uuid,
    created_at      timestamp    NOT NULL DEFAULT now(),
    updated_at      timestamp    NOT NULL DEFAULT now()
);

CREATE INDEX ON conversations(updated_at DESC);