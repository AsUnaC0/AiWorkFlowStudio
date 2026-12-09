module lumbi-go

go 1.23.0

// 依赖按阶段加入，且必须能说清为什么选它（计划 §7）：
//   阶段 2  github.com/go-chi/chi/v5          HTTP 路由（直接操作 net/http）
//   阶段 4  github.com/jackc/pgx/v5           Postgres 驱动
//           github.com/pressly/goose/v3       纯 SQL 迁移（禁用 AutoMigrate）
//           github.com/sqlc-dev/sqlc           由 SQL 生成类型安全代码
//   阶段 5  github.com/golang-jwt/jwt/v5, golang.org/x/crypto(bcrypt),
//           github.com/go-playground/validator/v10
//   阶段 16 github.com/hibiken/asynq           队列（语义最接近 BullMQ）
// 当前骨架刻意零第三方依赖：保证 clone 下来立刻能 go build/test，
// 也让“多引一个包”这件事变成需要理由的显式动作。

require (
	github.com/go-chi/chi/v5 v5.2.1
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/jackc/pgx/v5 v5.7.2
	github.com/joho/godotenv v1.5.1
	golang.org/x/crypto v0.37.0
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/sync v0.13.0 // indirect
	golang.org/x/text v0.24.0 // indirect
)
