//go:build integration

package auth

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"lumbi-go/internal/infrastructure/database"
	"lumbi-go/internal/infrastructure/database/sqlc"
)

// 真库冒烟：需要先复用旧实例建 lumbi_go 库并跑 goose up
// （docker exec ai-workflow-postgres psql -U workflow -d postgres -c "CREATE DATABASE lumbi_go"）。
// 默认 go test ./... 不会编译本文件，CI 无库时不会挂。
func TestPgRepoIntegration(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL 未设置，跳过真库测试")
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer pool.Close()

	svc := NewService(NewPgRepo(sqlc.New(pool)), ServiceConfig{
		Secret: "integration-secret-at-least-32-bytes", BcryptCost: 4, TTL: time.Hour,
	})
	email := fmt.Sprintf("it-%d@example.com", time.Now().UnixNano())
	username := fmt.Sprintf("it_%d", time.Now().UnixNano())

	out, err := svc.Register(ctx, RegisterReq{Username: username, Email: email, Password: "secret123"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if out.AccessToken == "" || out.User.Status != "OFFLINE" {
		t.Fatalf("unexpected result: %+v", out)
	}
	if _, err := svc.Login(ctx, LoginReq{Email: email, Password: "secret123"}); err != nil {
		t.Fatalf("login: %v", err)
	}
	if _, err := svc.GetMe(ctx, out.User.ID); err != nil {
		t.Fatalf("get me: %v", err)
	}
}
