CREATE TYPE notification_type AS ENUM (
    'post_like',
    'post_comment',
    'comment_like',
    'follow',
    'message'
    );

CREATE TABLE notifications (
    id         uuid              PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_id   uuid              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       notification_type NOT NULL,
    entity_id  uuid              NOT NULL,
    is_read    boolean           NOT NULL DEFAULT false,
    created_at timestamp         NOT NULL DEFAULT now()
);
CREATE INDEX ON notifications(user_id, is_read);
CREATE INDEX ON notifications(created_at DESC);