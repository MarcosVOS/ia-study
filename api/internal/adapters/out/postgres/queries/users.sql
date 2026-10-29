-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3);

-- name: GetUser :one
SELECT id, email FROM users WHERE id = $1;

-- name: FindUserByEmail :one
SELECT id, email, password_hash FROM users WHERE email = $1;

-- name: FindUserByID :one
SELECT id, email, password_hash FROM users WHERE id = $1;

-- Everything of the student goes with it, through the ON DELETE CASCADE of the
-- ownership foreign keys. login_attempts has no foreign key and is deleted by email.
-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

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

-- name: LockUserByEmail :one
SELECT id, email FROM users WHERE email = $1 FOR UPDATE;

-- name: SetPassword :exec
UPDATE users SET password_hash = $2 WHERE id = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: CountPasswordResets :one
SELECT count(*) FROM password_resets WHERE user_id = $1 AND created_at > $2;

-- name: CreatePasswordReset :exec
INSERT INTO password_resets (id, user_id) VALUES ($1, $2);

-- name: PasswordResetEmail :one
SELECT u.email FROM password_resets r JOIN users u ON u.id = r.user_id WHERE r.id = $1;

-- name: SetPasswordResetToken :exec
UPDATE password_resets SET token_hash = $2, expires_at = $3 WHERE id = $1;

-- name: FindPasswordReset :one
SELECT id, user_id, expires_at, used_at FROM password_resets WHERE token_hash = $1;

-- name: LockPasswordReset :one
SELECT id, user_id, expires_at, used_at FROM password_resets WHERE token_hash = $1 FOR UPDATE;

-- name: UsePasswordResets :exec
UPDATE password_resets SET used_at = $2 WHERE user_id = $1 AND used_at IS NULL;
