-- name: CreateComment :one
INSERT INTO comments (content, author_id, post_id, parent_id)
SELECT $1, $2, $3, $4
WHERE EXISTS (
    SELECT 1 FROM users u WHERE u.id = $2 AND u.status = 'active'
) AND (
    $4 IS NULL OR EXISTS (
        SELECT 1 FROM comments c WHERE c.id = $4 AND c.status != 'deleted'
    )
)
RETURNING *;

-- name: UpdateComment :one
UPDATE comments
SET content = $1,
    status = 'edited',
    updated_at = NOW()
WHERE id = $2 AND author_id = $3 AND status != 'deleted'
RETURNING *;

-- name: DeleteComment :one
UPDATE comments
SET content = '',
    status = 'deleted',
    updated_at = NOW()
WHERE id = $1 AND author_id = $2
RETURNING *;

-- name: GetCommentsByPostId :many
SELECT
    c.id,
    c.content,
    c.author_id,
    c.post_id,
    c.parent_id,
    c.status,
    c.created_at,
    c.updated_at,
    COALESCE(cl.likes_count, 0)::bigint AS likes_count,
    COALESCE(cr.replies_count, 0)::bigint AS replies_count
FROM comments c
    LEFT JOIN LATERAL (
        SELECT COUNT(*) AS likes_count
        FROM comment_likes cl
        WHERE cl.comment_id = c.id ) cl ON true
    LEFT JOIN LATERAL (
        SELECT COUNT(*) AS replies_count
        FROM comments r
        WHERE r.parent_id = c.id
        AND r.status != 'deleted' ) cr ON true
WHERE c.post_id = $1
  AND c.parent_id IS NULL
  AND c.status != 'deleted'
  AND (
    sqlc.narg('cursor_time')::timestamp IS NULL
        OR c.created_at < sqlc.narg('cursor_time')::timestamp
        OR (
        c.created_at = sqlc.narg('cursor_time')::timestamp
            AND c.id < sqlc.arg('cursor_id')::uuid
        )
    )
ORDER BY c.created_at DESC, c.id DESC
LIMIT sqlc.arg('limit');

-- name: GetRepliesByCommentId :many
SELECT
    r.id,
    r.content,
    r.author_id,
    r.post_id,
    r.parent_id,
    r.status,
    r.created_at,
    r.updated_at,
    COALESCE(cl.likes_count, 0)::bigint AS likes_count
FROM comments r
         LEFT JOIN LATERAL (
    SELECT COUNT(*) AS likes_count
    FROM comment_likes cl
    WHERE cl.comment_id = r.id
    ) cl ON true
WHERE r.parent_id = $1
  AND r.status != 'deleted'
  AND (
    sqlc.narg('cursor_time')::timestamp IS NULL
        OR r.created_at > sqlc.narg('cursor_time')::timestamp
        OR (
        r.created_at = sqlc.narg('cursor_time')::timestamp
            AND r.id > sqlc.arg('cursor_id')::uuid
        )
    )
ORDER BY r.created_at, r.id
LIMIT sqlc.arg('limit');
