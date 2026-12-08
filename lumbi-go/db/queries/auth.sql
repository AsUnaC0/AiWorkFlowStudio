-- sqlc 查询源：登录注册模块的全部 SQL。
-- 规则：SELECT 列顺序固定，status::text 把原生 enum 转成 string，避免生成 pgtype 枚举。
-- 阶段 5 只用到前四条；Workspace 相关查询在阶段 5 后半段补充。

-- name: FindUserByEmail :one
SELECT id, username, email, password_hash, avatar, status::text AS status,
       created_at, updated_at
FROM users
WHERE email = $1;

-- name: FindUserByUsername :one
SELECT id, username, email, password_hash, avatar, status::text AS status,
       created_at, updated_at
FROM users
WHERE username = $1;

-- name: GetUserByID :one
SELECT id, username, email, password_hash, avatar, status::text AS status,
       created_at, updated_at
FROM users
WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (username, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, username, email, password_hash, avatar, status::text AS status,
          created_at, updated_at;
