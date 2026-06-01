-- name: CreatePostLike :one
INSERT INTO post_likes (
    user_id,
    post_id,
    created_at
)
SELECT
    $1,
    $2,
    $3
WHERE EXISTS (
    SELECT 1
    FROM users u
    WHERE u.id = $1
      AND u.status = 'active'
)
ON CONFLICT (user_id, post_id) DO NOTHING
RETURNING *;

-- name: CountPostLikes :one
SELECT COUNT(*)
FROM post_likes
WHERE post_id = $1;

-- name: DeletePostLike :exec
DELETE FROM post_likes
WHERE user_id = $1 AND post_id = $2;
