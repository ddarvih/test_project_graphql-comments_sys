-- name: CreatePost :one
INSERT INTO posts (title, content, author_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetPostByID :one
SELECT * FROM posts
WHERE id = $1;

-- name: ListPosts :many
SELECT * FROM posts
WHERE (created_at, id) > ($1::timestamptz, $2::uuid)
ORDER BY created_at, id
LIMIT $3;

-- name: ListPostsFromStart :many
SELECT * FROM posts
ORDER BY created_at, id
LIMIT $1;

-- name: SetCommentsDisabled :exec
UPDATE posts
SET comments_disabled = $2
WHERE id = $1;
