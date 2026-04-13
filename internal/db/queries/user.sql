-- name: GetUserByUuid :one
SELECT * FROM users
WHERE  deleted_at IS NULL
AND    uuid = $1;


-- name: GetUserByEmail :one
SELECT * FROM users
WHERE  deleted_at IS NULL
  AND    email = $1;

-- name: CreateUser :one
INSERT INTO users(
                  email,
                  password,
                  fullname,
                  age,
                  status,
                  level
) VALUES (
          $1,$2, $3, $4, $5, $6
) RETURNING *;

-- name: ListUsers :many
SELECT * FROM users WHERE deleted_at IS NULL
AND (
    sqlc.narg(search) ::TEXT IS NULL
    OR sqlc.narg(search) ::TEXT = ''
    OR email ILIKE '%' || sqlc.narg(search) || '%'
    OR fullname ILIKE '%' || sqlc.narg(search) || '%'
)
LIMIT $1 OFFSET $2;

-- name: CountUser :one
SELECT count(*) FROM users WHERE
    sqlc.narg(deleted)::bool IS NULL
    OR (sqlc.narg(deleted)::bool = TRUE AND deleted_at IS NOT NULL)
    OR (sqlc.narg(deleted)::bool = FALSE AND deleted_at IS NULL)
AND (
       sqlc.narg(search) ::TEXT IS NULL
    OR sqlc.narg(search) ::TEXT = ''
    OR email ILIKE '%' || sqlc.narg(search) || '%'
    OR fullname ILIKE '%' || sqlc.narg(search) || '%'
);

-- name: UpdateUser :one
UPDATE users
SET password = COALESCE(sqlc.narg(password), password),
    fullname = COALESCE(sqlc.narg(fullname), fullname),
    age = COALESCE(sqlc.narg(age), age),
    status = COALESCE(sqlc.narg(status), status),
    level = COALESCE(sqlc.narg(level), level)
WHERE
    uuid = sqlc.arg(uuid)::uuid
    AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteUser :one
UPDATE users
SET deleted_at = now()
WHERE uuid = sqlc.arg(uuid)::uuid
AND deleted_at IS NULL
RETURNING *;


-- name: RestoreUser :one
UPDATE users
SET deleted_at = NULL
WHERE uuid = sqlc.arg(uuid)::uuid
AND deleted_at IS NOT NULL
RETURNING *;

-- name: TrashUser :one
DELETE from users
WHERE uuid = sqlc.arg(uuid)::uuid
AND deleted_at IS NOT NULL
RETURNING *;

-- name: UpdatePassword :one
UPDATE users
SET password = sqlc.arg(password)
WHERE uuid = sqlc.arg(uuid)::uuid
AND deleted_at IS NULL
RETURNING *;