# internal/infrastructure —— 技术能力

这里只放“怎么做”的技术细节（连接池、SDK、协议），**不放业务规则**。业务模块通过构造函数注入使用它们。

| 目录 | 内容 | 阶段 |
| --- | --- | --- |
| `database/` | pgx pool、`WithTx(ctx, fn func(*db.Queries) error)`、sqlc 生成代码 | 4 |
| `redis/` | go-redis v9 客户端封装 | 2/4 |
| `logger/` | slog JSON handler + 脱敏 | 2（现用 stdlib 内联，阶段 2 抽出） |
| `storage/` | 七牛 SDK v7 | 15 |
| `llm/` | Ollama / OpenAICompatible 两种 Provider 实现 | 6 |
| `queue/` | asynq client/server + 4 个队列语义映射 | 16 |
| `docparse/` | PDF / DOCX / XLSX 解析（阶段 0 spike 结论落地） | 15 |
