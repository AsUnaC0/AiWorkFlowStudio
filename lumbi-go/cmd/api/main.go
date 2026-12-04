// Package main 是 HTTP 服务入口。
//
// main 的职责只有三件事（计划 §3.2 / §3.7）：
//  1. 按顺序装配：config → logger → (db/redis/client → repo → service → handler → router)
//  2. 启动 http.Server
//  3. 收到信号后严格反向关闭
//
// 任何业务判断都不要写在这里；模块装配以后移到 platform/ 里。
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"lumbi-go/internal/platform"
	"lumbi-go/internal/platform/config"
)

func main() {
	// ① config → ② logger。后续阶段在此之后插入 postgres / redis / 外部 client。
	cfg := config.MustLoad()
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(log)

	// signal.NotifyContext：收到 SIGINT/SIGTERM 时取消 ctx，
	// 比自己起 channel + select 更不容易漏信号。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := platform.NewHTTPServer(cfg, log)

	go func() {
		log.Info("http server listening", "addr", cfg.Addr)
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
