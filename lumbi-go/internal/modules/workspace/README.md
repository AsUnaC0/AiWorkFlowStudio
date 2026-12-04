# workspace —— 阶段 5

对应旧代码：`backend/src/workspaces/`；样本：`testdata/samples/workspaces/`（含 403）。

硬约束：每条业务查询强制带 `workspace_id`；权限校验下沉成 `assertOwns*` 函数族；`WorkspaceMember` 是 403 判断的唯一来源，ETL 阶段 0 必须迁这张表。
