// Package database 负责 Postgres 连接与事务封装（计划 §3.5 / §4）。
// 这里不含业务：业务模块只拿到 *sqlc.Queries，不碰 pgx 连接池细节。
package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"lumbi-go/internal/infrastructure/database/sqlc"
)

// NewPool 建池并立即 Ping：启动期验明数据库可用，比第一个请求才失败好排查。
// 连接池参数（MaxConns / MaxConnLifetime 等）阶段 4 用 EXPLAIN 与压测再定，别拍脑袋调。
func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("database: 创建连接池失败: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: 连接数据库失败: %w", err)
	}
	return pool, nil
}

// WithTx 把事务边界放在调用方（service 层）。
// repo 自己不 Begin/Commit，否则跨 repo 事务无法组合。
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(*sqlc.Queries) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // 已 Commit 后再 Rollback 是无害的；漏 Rollback 才会泄漏连接。

	if err := fn(sqlc.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
