# logger —— 阶段 2

目前 `cmd/api/main.go` 直接使用 stdlib `slog` JSON handler；阶段 2 把构造逻辑抽到这里，并补日志脱敏（密钥、token、凭据）。

约定：requestID 贯穿日志 / 下游 / 队列；panic 日志可以记详情，但 HTTP 响应体不能泄露堆栈。
