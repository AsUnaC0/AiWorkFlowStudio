# 工程命令统一入口。目标按“学 Go 也需要会”的顺序排：fmt → vet → test → race → build → run。
.PHONY: fmt vet test race build run api worker tidy sqlc migrate-up migrate-down

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

# 竞态检测需要 CGO + C 编译器（Windows 上需装 gcc / mingw-w64）。
# 当前机器 gcc 不在 PATH，跑之前先装工具链，否则会报 "cgo: C compiler not found"。
race:
	go test ./... -race

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker

run: api

api:
	go run ./cmd/api

worker:
	go run ./cmd/worker

tidy:
	go mod tidy

# 以下三个目标在阶段 4 装好工具后才可用；现在保留占位，提醒“迁移不是 AutoMigrate”。
sqlc:
	sqlc generate

migrate-up:
	goose -dir db/migrations postgres "$$DATABASE_URL" up

migrate-down:
	@echo "警告：生产环境禁止用 down 回滚；正确做法是写一个新的 up 迁移向前修复。"
	goose -dir db/migrations postgres "$$DATABASE_URL" down
