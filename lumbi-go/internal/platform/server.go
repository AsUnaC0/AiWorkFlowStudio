// Package platform 是装配根（composition root）。
//
// 只有这一层可以同时认识 config、infrastructure、shared 和 modules；
// 业务模块之间不允许直接互相 new（计划 §3.2 / §3.7）。
// 启动顺序在这里写死，关闭顺序在 cmd/api/main.go 里严格反向执行。
package platform

import (
	"log/slog"
	"net/http"
	"time"

	"lumbi-go/internal/platform/config"
	"lumbi-go/internal/shared/apperr"
	"lumbi-go/internal/shared/middleware"
)

// NewHTTPServer 现在只挂一个健康检查，用 net/http 保证骨架零依赖可编译。
// 阶段 2 会把这里换成 chi 路由组：r.Route("/api", ...)，并按
// JSON / 上传 / SSE 分组设置不同超时策略。
func NewHTTPServer(cfg config.Config, log *slog.Logger) *http.Server {
	mux := http.NewServeMux()

	// 成功响应必须是裸 JSON：不要包 {code,message,data}（计划 §7.4）。
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// 兜底路由也走统一错误结构，避免 404 的 body 形状和前端预期不一致。
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		apperr.Write(w, r, apperr.New(http.StatusNotFound, "NOT_FOUND", "接口不存在"))
	})

	// 中间件顺序固定：RequestID → Recoverer → Logger → CORS → Handler。
	// 阶段 2 补齐 RealIP / Timeout / Auth；SSE 路由组不能挂 Timeout。
	handler := middleware.Chain(mux,
		middleware.RequestID,
		middleware.Recoverer(log),
		middleware.Logger(log),
		middleware.CORS,
	)

	return &http.Server{
		Addr:    cfg.Addr,
		Handler: handler,
		// 阶段 2 注意：SSE 长连接不能靠全局 WriteTimeout 管，
		// 这里刻意不设置；由 handler 自己管心跳与写超时。
		ReadHeaderTimeout: 10 * time.Second,
	}
}
