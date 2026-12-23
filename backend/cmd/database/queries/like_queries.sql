-- Liking twice is not an error.
-- name: LikePost :exec
INSERT INTO likes (post_id, user_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: UnlikePost :exec
DELETE FROM likes
WHERE post_id = $1 AND user_id = $2;

-- name: GetLikes :one
SELECT COUNT(*) AS likes, COALESCE(BOOL_OR(user_id = @user_id), FALSE)::bool AS liked
FROM likes
WHERE post_id = @post_id;
