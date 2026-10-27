-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3);

-- name: GetUser :one
SELECT id, email FROM users WHERE id = $1;

-- name: FindUserByEmail :one
SELECT id, email, password_hash FROM users WHERE email = $1;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, last_used_at) VALUES ($1, $2, $3, $4);

-- name: FindSession :one
SELECT id, user_id, token_hash, last_used_at FROM sessions WHERE token_hash = $1;

-- name: TouchSession :exec
UPDATE sessions SET last_used_at = $2 WHERE id = $1;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE id = $1;

-- name: RecentFailures :many
SELECT attempted_at FROM login_attempts
WHERE email = $1 AND attempted_at > $2
ORDER BY attempted_at DESC
LIMIT $3;

-- name: RecordFailure :exec
INSERT INTO login_attempts (email, attempted_at) VALUES ($1, $2);

-- name: ClearFailures :exec
DELETE FROM login_attempts WHERE email = $1;
