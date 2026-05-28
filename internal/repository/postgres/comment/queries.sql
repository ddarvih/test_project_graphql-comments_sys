-- name: CreateComment :one
INSERT INTO comments (id, post_id, parent_id, author_id, content, path, depth)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, post_id, parent_id, author_id, content, path, depth, created_at;

-- name: GetCommentByID :one
SELECT * FROM comments
WHERE id = $1;

-- name: ListTopLevelComments :many
SELECT * FROM comments
WHERE post_id = $1 AND parent_id IS NULL
  AND (created_at, id) > ($2::timestamptz, $3::uuid)
ORDER BY created_at, id
LIMIT $4;

-- name: ListTopLevelCommentsFromStart :many
SELECT * FROM comments
WHERE post_id = $1 AND parent_id IS NULL
ORDER BY created_at, id
LIMIT $2;

-- name: ListReplies :many
SELECT * FROM comments
WHERE parent_id = $1
  AND (created_at, id) > ($2::timestamptz, $3::uuid)
ORDER BY created_at, id
LIMIT $4;

-- name: ListRepliesFromStart :many
SELECT * FROM comments
WHERE parent_id = $1
ORDER BY created_at, id
LIMIT $2;

-- name: ListRepliesBatch :many
SELECT id, post_id, parent_id, author_id, content, path, depth, created_at
FROM (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY parent_id ORDER BY created_at, id) AS rn
    FROM comments
    WHERE parent_id = ANY($1::uuid[])
) t
WHERE rn <= $2 + 1
ORDER BY parent_id, created_at, id;
