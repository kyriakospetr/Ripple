CREATE TYPE message_status AS ENUM (
    'sent',
    'edited',
    'deleted'
    );

CREATE TABLE messages (
    id              uuid           PRIMARY KEY DEFAULT uuidv7(),
    sender_id       uuid           NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    conversation_id uuid           NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    content         varchar(10000) NOT NULL,
    status          message_status NOT NULL DEFAULT 'sent',
    created_at      timestamp      NOT NULL DEFAULT now()
);

CREATE INDEX ON messages(conversation_id, created_at DESC);