# auth 样本（阶段 0）

至少三份：`profile-200.json`、`me-401.json`、`register-409.json`。

写 `internal/modules/auth/dto.go` 时逐字段对照：字段名、类型、层级、状态码、错误 body 结构。特别注意 409 的 message 文案要与前端 toast 一致。
