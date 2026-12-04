# database —— pgx + sqlc

- `sqlc/`：由 `db/queries/*.sql` 自动生成，**禁止手改**。
- 阶段 4 在这里写 `pool.go`（连接池参数、超时传播）和 `tx.go`（`WithTx`）。

事务边界在 **service 层**：repo 只接收已绑定 tx 的 `*db.Queries`，自己不 Begin/Commit，否则跨 repo 事务无法组合。

禁止 GORM AutoMigrate；迁移走 `db/migrations` 下的 goose SQL。
