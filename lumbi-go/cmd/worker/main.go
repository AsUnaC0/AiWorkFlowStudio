// Package main 是异步 worker 入口。
//
// 现在只保留生命周期占位。阶段 16 才接 asynq，并把 4 个队列的真实语义映射过来：
//   - document-processing / process-document      attempts 3, exponential 3000ms
//   - knowledge-reembed / re-embed                attempts 2, exponential 5000ms
//   - workflow-execution / execute-workflow       attempts 1（引擎自己重试，队列不重试）
//   - chat-file-processing / parse-attachment     Redis 不可用时降级为进程内解析
//
// worker 和 api 先分成两个进程；共用 internal/modules 下的 service，不复制业务代码。
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Info("worker skeleton started (asynq 将在阶段 16 接入)")
	<-ctx.Done()
	log.Info("worker skeleton stopped")
}
