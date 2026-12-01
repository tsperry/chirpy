-- name: CreateToken :one
INSERT INTO refresh_tokens (token, created_at, updated_at, user_id, expires_at, revoked_at)
VALUES (
  $1,
  NOW(),
  NOW(),
  $2,
  (NOW() + INTERVAL '60 days'),
  NULL
)
RETURNING *;


-- name: GetRefreshToken :one
select * from refresh_tokens
where token = $1;

-- name: GetUserFromRefreshToken :one
SELECT u.id, u.email, u.created_at, u.updated_at
FROM refresh_tokens AS rt
INNER JOIN users AS u
ON u.id = rt.user_id
WHERE rt.token = $1;

-- name: RevokeToken :exec
update refresh_tokens
set revoked_at = NOW(), updated_at = NOW()
where token = $1;
