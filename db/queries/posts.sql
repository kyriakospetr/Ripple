-- name: CreatePost :one
INSERT INTO posts (
    content,
    image_key,
    creator_id
)
SELECT
    $1,
    $2,
    $3
WHERE EXISTS (
    SELECT 1
    FROM users u
    WHERE u.id = $3
      AND u.status = 'active'
)
RETURNING *;

-- name: GetPublishedPosts :many
SELECT
    p.*,
    (SELECT COUNT(*) FROM post_likes pl WHERE pl.post_id = p.id) AS likes_count,
    (SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id AND c.status != 'deleted') AS comments_count
FROM posts p
WHERE p.status = 'published'
  AND (
    sqlc.narg('cursor_time')::timestamp IS NULL
        OR p.created_at < sqlc.narg('cursor_time')::timestamp
        OR (
        p.created_at = sqlc.narg('cursor_time')::timestamp
            AND p.id < sqlc.arg('cursor_id')::uuid
        )
    )
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg('limit');
