-- name: CreatePost :one
INSERT INTO posts (
    content,
    image_key,
    creator_id
)
SELECT
    sqlc.narg('content'),
    sqlc.narg('image_key'),
    sqlc.arg('creator_id')
WHERE EXISTS (
    SELECT 1
    FROM users u
    WHERE u.id = sqlc.arg('creator_id')
      AND u.status = 'active'
)
RETURNING *;

-- name: GetPublishedPosts :many
SELECT *
FROM posts p
WHERE p.status = 'published'
  AND (
    sqlc.narg('cursor_created_at')::timestamp IS NULL
    OR p.created_at < sqlc.narg('cursor_created_at')::timestamp
    OR (
      p.created_at = sqlc.narg('cursor_created_at')::timestamp
      AND p.id < sqlc.narg('cursor_id')::uuid
    )
  )
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg('limit');
