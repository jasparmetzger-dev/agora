-- name: CreateComment :one
WITH created AS (
    INSERT INTO comments (post_id, user_id, content)
    VALUES ($1, $2, $3)
    RETURNING *
)
SELECT created.id, created.post_id, created.user_id, created.content, created.created_at, users.username
FROM created
JOIN users ON users.id = created.user_id;

-- name: ListCommentsByPostId :many
SELECT comments.id, comments.post_id, comments.user_id, comments.content, comments.created_at, users.username
FROM comments
JOIN users ON users.id = comments.user_id
WHERE comments.post_id = $1
ORDER BY comments.created_at, comments.id;

-- Allowed for the author of the comment and the author of the post.
-- name: DeleteComment :execrows
DELETE FROM comments
USING posts
WHERE comments.id = @id
  AND comments.post_id = @post_id
  AND posts.id = comments.post_id
  AND (comments.user_id = @user_id OR posts.user_id = @user_id);
