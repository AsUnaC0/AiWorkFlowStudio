# queries —— sqlc 查询源

每个文件对应一个业务域，如 `auth.sql` / `workflow.sql` / `knowledge.sql`。

约定：
- `workspace_id` 设为必填参数，从 SQL 层强制数据隔离；
- 复杂 JOIN / 聚合 / JSONB / 向量检索都写在这里，不用第二套 ORM；
- 写完跑 `sqlc generate`，生成代码只读。
