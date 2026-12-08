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

	"github.com/go-chi/chi/v5"

	"lumbi-go/internal/modules/auth"
	"lumbi-go/internal/platform/config"
	"lumbi-go/internal/shared/apperr"
	appmw "lumbi-go/internal/shared/middleware"
)

// Deps 是由 main 显式 new 好再传进来的依赖；不搞全局变量、不用 wire。
// AuthHandler 为 nil 时只挂健康检查，方便没有数据库的本地冒烟测试。
type Deps struct {
	AuthHandler *auth.Handler
	RequireAuth appmw.Middleware
}

func NewHTTPServer(cfg config.Config, log *slog.Logger, deps Deps) *http.Server {
	r := chi.NewRouter()

	// 顺序固定：RequestID → Recoverer → Logger → CORS → Handler。
	// 阶段 2 补 RealIP / Timeout / Auth；SSE 路由组不能挂 Timeout。
	r.Use(appmw.RequestID, appmw.Recoverer(log), appmw.Logger(log), appmw.CORS)

	health := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
	r.Get("/health", health)

	// 全局前缀 /api，对齐旧 main.ts 的 setGlobalPrefix('api')。
	r.Route("/api", func(api chi.Router) {
		api.Get("/health", health)
		if deps.AuthHandler != nil {
			auth.RegisterRoutes(api, deps.AuthHandler, deps.RequireAuth)
		}
	})

	// 404 / 405 也走统一错误 body，前端 toast 才不会拿到空对象。
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		apperr.Write(w, r, apperr.New(http.StatusNotFound, "NOT_FOUND", "接口不存在"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		apperr.Write(w, r, apperr.New(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "请求方法不支持"))
	})

	return &http.Server{
		Addr:    cfg.Addr,
		Handler: r,
		// SSE 长连接不能靠全局 WriteTimeout 管，这里刻意不设置；
		// 由 handler 自己管心跳与写超时（计划 §11）。
		ReadHeaderTimeout: 10 * time.Second,
	}
}
