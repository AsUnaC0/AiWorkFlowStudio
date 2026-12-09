// Package main 是 HTTP 服务入口。
//
// main 的职责只有三件事（计划 §3.2 / §3.7）：
//  1. 按顺序装配：config → logger → db → repo → service → handler → router
//  2. 启动 http.Server
//  3. 收到信号后严格反向关闭
//
// 任何业务判断都不要写在这里。
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"lumbi-go/internal/infrastructure/database"
	"lumbi-go/internal/infrastructure/database/sqlc"
	"lumbi-go/internal/modules/auth"
	"lumbi-go/internal/platform"
	"lumbi-go/internal/platform/config"
)

func main() {
	// 本地开发：先加载 .env（不存在或加载失败不阻塞，生产环境用真实环境变量注入）。
	_ = godotenv.Load()

	// ① config → ② logger。后续阶段在此之后插入 Redis / 外部 client。
	cfg := config.MustLoad()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// ③ postgres → ④ repo → ⑤ service → ⑥ handler。构造函数注入，不用全局变量。
	deps := platform.Deps{}
	if cfg.DatabaseURL == "" {
		log.Warn("DATABASE_URL 未设置：只启动健康检查，不挂 /api/auth 路由")
	} else {
		pool, err := database.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Error("database init failed", "err", err)
			os.Exit(1)
		}
		defer pool.Close()

		repo := auth.NewPgRepo(sqlc.New(pool))
		svc := auth.NewService(repo, auth.ServiceConfig{
			Secret: cfg.JWTSecret, BcryptCost: cfg.BcryptCost, TTL: cfg.JWTTTL,
		})
		deps.AuthHandler = auth.NewHandler(svc)
		deps.RequireAuth = auth.RequireAuth(svc)
	}

	srv := platform.NewHTTPServer(cfg, log, deps)

	go func() {
		log.Info("http server listening", "addr", cfg.Addr, "auth_enabled", deps.AuthHandler != nil)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server stopped unexpectedly", "err", err)
		}
	}()

	<-ctx.Done()
	log.Info("shutdown signal received; stop accepting new requests first")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭顺序：HTTP Server → asynq（阶段 16）→ 外部 client → Redis → Postgres → 日志 handler flush。
	// 先停接收请求，再断依赖；反过来会出现“请求还在处理但数据库已关闭”。
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("http shutdown failed", "err", err)
	}
	log.Info("shutdown done")
}
