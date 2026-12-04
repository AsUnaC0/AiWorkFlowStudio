# db —— 迁移与查询的唯一源头

- `migrations/`：goose 纯 SQL，阶段 0 产出 `0001_init.sql`（31 个 Prisma 模型重设计）；
- `queries/`：sqlc 的 `.sql` 查询，生成代码到 `internal/infrastructure/database/sqlc/`。

**禁用 GORM AutoMigrate**：只增不减、不管理索引、不改类型。原项目已被 `prisma migrate dev` 删掉 IVFFlat 索引坑过一次。

枚举用 PostgreSQL 原生 enum（原项目 0 个 enum）；`Json → jsonb`、数组用真数组/关联表；向量照搬“每版本一张物理表”，不要改成 Memory 那套应用层余弦。
