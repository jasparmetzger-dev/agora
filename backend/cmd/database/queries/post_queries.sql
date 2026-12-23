-- name: CreatePost :one
INSERT INTO posts (id, url, user_id, title, content, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
RETURNING *;


-- name: GetPostById :one
SELECT *
FROM posts
WHERE id = $1;

-- name: GetPostByUrl :one
SELECT *
FROM posts
WHERE url = $1;

-- name: GetPostsByUserId :many
SELECT *
FROM posts
WHERE user_id = $1
ORDER BY created_at DESC;

-- Leaves out the url, which is a server path.
-- name: ListPublicPostsByUserId :many
SELECT id, user_id, title, content, created_at
FROM posts
WHERE user_id = $1
ORDER BY created_at DESC, id;

-- name: GetPostsByTitle :many
SELECT *
FROM posts
WHERE title ILIKE '%' || $1 || '%'
ORDER BY created_at DESC;


-- name: UpdatePostById :one
UPDATE posts
SET title = $3, content = $4, updated_at = NOW()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeletePostById :one
DELETE FROM posts
WHERE id = $1 AND user_id = $2
RETURNING *;


-- name: DeletePostsByUserId :many
DELETE FROM posts
WHERE user_id = $1
RETURNING url;


-- name: ListPosts :many
SELECT *
FROM posts
ORDER BY created_at DESC;

-- name: ListNPosts :many
SELECT *
FROM posts
ORDER BY created_at DESC
LIMIT $1;

-- name: GetUserIdByPostId :one
SELECT user_id
FROM posts
WHERE id = $1;


-- name: CountPosts :one
SELECT COUNT(*) AS count
FROM posts;

-- name: CountPostsByUserId :one
SELECT COUNT(*) AS count
FROM posts
WHERE user_id = $1;

-- name: ListFeed :many
SELECT posts.id, posts.user_id, posts.title, posts.content, posts.created_at, users.username
FROM posts
JOIN users ON users.id = posts.user_id
ORDER BY posts.created_at DESC, posts.id
LIMIT $1;
