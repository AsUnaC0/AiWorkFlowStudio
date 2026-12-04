// Package middleware 放跨请求的 HTTP 中间件。
//
// 计划 §11 的固定链：
//
//	RequestID → RealIP → Logger → Recoverer → CORS → Timeout → [Auth] → Handler
//
// 当前骨架只实现 RequestID / Recoverer / Logger / CORS 四项；
// RealIP、Timeout、Auth 在阶段 2 按路由组补。
//
// [陷阱] Timeout 不能套在 SSE 长连接上：聊天/工作流日志会“聊到一半断流”。
// SSE 组不挂 Timeout，靠心跳 + 写超时控制；全局 http.Server.WriteTimeout 也不设。
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"

	"lumbi-go/internal/shared/apperr"
)

// Middleware 是 net/http 的标准中间件形状，不绑定任何框架。
type Middleware func(http.Handler) http.Handler

// Chain 从最后一个开始包裹，保证调用顺序和书写顺序一致。
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

type ctxKey int

const requestIDKey ctxKey = iota

// RequestIDFrom 供 service / 日志读取当前请求的 ID，贯穿到队列任务里。
func RequestIDFrom(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// RequestID 生成 trace id 并回写响应头，前端报错时可以直接报这个 ID。
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf [16]byte
		if _, err := rand.Read(buf[:]); err != nil {
			// crypto/rand 失败属于极端情况；用时间戳兜底，不能让请求直接挂掉。
			w.Header().Set("X-Request-ID", "fallback-"+time.Now().Format("20060102150405"))
		} else {
			w.Header().Set("X-Request-ID", hex.EncodeToString(buf[:]))
		}
		id := w.Header().Get("X-Request-ID")
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

// Recoverer 捕获 panic：返回 500 且 body 不含堆栈（计划 §11 验收项）。
func Recoverer(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error("panic recovered", "requestID", RequestIDFrom(r.Context()), "panic", v)
					apperr.Write(w, r, apperr.New(http.StatusInternalServerError, "INTERNAL", "服务器内部错误，请稍后重试或联系管理员"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Flush 透传，给后续 SSE 用：包装 ResponseWriter 时最容易漏掉这个接口。
func (s *statusRecorder) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Logger 输出结构化访问日志；日志里带 requestID，便于和队列/下游日志串联。
func Logger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			log.Info("http request",
				"requestID", RequestIDFrom(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}

// CORS 现在放通所有来源；阶段 5 接了 JWT 之后按配置收敛白名单。
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
