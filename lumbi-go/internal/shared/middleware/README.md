# middleware —— 已实现 4 项

现有：`RequestID`、`Recoverer`、`Logger`、`CORS`（见 `middleware.go`）。

阶段 2 补齐 `RealIP`、`Timeout`、`Auth`：
- 链顺序：RequestID → RealIP → Logger → Recoverer → CORS → Timeout → Auth → Handler；
- **SSE 路由组不挂 Timeout**；Server 的 `WriteTimeout` 不设，靠心跳 + 写超时；
- 包装 `ResponseWriter` 时必须透传 `http.Flusher`（已做），否则 SSE 无法 flush。

原项目 `main.ts` 没有全局 server timeout，这不是“复刻”，是 Go 侧新引入的风险点。
