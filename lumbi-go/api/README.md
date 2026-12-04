# api —— 契约源头

`openapi.yaml` 自己写，不从旧系统导出。目前只有 `/health` 骨架；阶段 5 起按模块补齐 147 个接口。

字段名/类型/层级以 `testdata/samples/` 的真实响应为准；错误结构以 `internal/shared/apperr` 为准。生成 stub 用 oapi-codegen（swaggo 已不活跃）。
