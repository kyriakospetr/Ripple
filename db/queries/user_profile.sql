-- name: CreateActiveUserProfile :one
INSERT INTO user_profiles (
    user_id,
    avatar_key,
    bio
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
RETURNING *;

-- name: GetActiveUserProfileByUserID :one
SELECT *
FROM user_profiles up
WHERE up.user_id = $1
  AND EXISTS (
      SELECT 1
      FROM users u
      WHERE u.id = up.user_id
        AND u.status = 'active'
  );

-- name: UpdateActiveUserProfile :one
UPDATE user_profiles up
SET
    avatar_key = COALESCE($2, up.avatar_key),
    bio = COALESCE($3, up.bio),
    updated_at = now()
WHERE up.user_id = $1
  AND EXISTS (
      SELECT 1
      FROM users u
      WHERE u.id = up.user_id
        AND u.status = 'active'
  )
RETURNING *;
