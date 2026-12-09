# sqlc generate 原理与小白讲解（LUMBI-Go）

> 适用仓库：`C:\Users\meibus\Desktop\AI WorkFlow Studio\lumbi-go`
> 教程位置：`docs/vue3+go/教程/sqlc-generate原理与小白讲解.md`（Go 重写相关教程统一放在 `docs/vue3+go/教程/`）。
> 核验时间：2026-12-09。本文与仓库中的 `sqlc.yaml`、`db/queries/auth.sql`、`db/migrations/0001_auth_init.sql` 及生成目录对照过。
> 与《数据库建表与迁移完整教程》的分工：那篇讲 `goose` 怎么建表，这篇只讲 `sqlc generate` 怎么把 SQL 变成 Go 代码。
> 文中不带目录前缀的路径（如 `db/queries/auth.sql`、`internal/infrastructure/database/sqlc/`）均以 `lumbi-go/` 为基准。

---

## 0. 先定调：它到底是什么

**`sqlc generate` 是一个离线的「SQL → Go 翻译器 + 提前检查器」。**

它有三件**不做**的事：

1. 不连接 PostgreSQL；
2. 不建库、不建表、不创建任何数据库对象；
3. 不跑迁移。

它只做一件事：**读文件 → 静态解析 SQL → 生成类型安全的 Go 代码**。

小白最容易卡住的地方，是把「生成代码」和「运行查询」当成同一件事。它们发生在两个完全不同的时刻：

```text
写代码的时刻：sqlc generate（离线读文件，生成 .go）
运行程序的时刻：pgxpool 连接数据库，调用生成好的方法执行 SQL
```

换句话说：`sqlc generate` 的产物是**代码**，不是**数据库里的数据**。

---

## 1. 三个输入：它到底读什么

```text
sqlc.yaml ────────┐
queries/*.sql ────┼──> sqlc generate（离线，不连数据库）──> db.go / models.go / auth.sql.go
migrations/*.sql ─┘
```

| 输入 | 它是什么 | 给 sqlc 提供什么 | 小白类比 |
| --- | --- | --- | --- |
| `sqlc.yaml` | 配置文件 | 从哪里读 SQL、从哪里读表结构、生成到哪个目录、包名是什么、类型怎么映射 | 地图：告诉翻译器「翻哪本、翻成什么格式、放哪儿」 |
| `db/queries/*.sql` | 查询语句清单 | 真正要执行的 SQL；每条 `-- name: Xxx :one` 给即将生成的 Go 方法**起名并规定返回几个结果** | 菜单：点了哪些菜 |
| `db/migrations/*.sql` | 迁移文件 | 表结构：有哪些表、列叫什么、是什么类型。sqlc 靠它离线推断列类型，并检查 SQL 写得对不对 | 厨房布局图：不进厨房，也能知道灶台在哪 |

两个关键点：

- `db/queries/auth.sql` 里的 `-- name: FindUserByEmail :one` **不是普通注释**，而是 sqlc 的指令。没有它，sqlc 不知道该生成什么方法。
- `db/migrations/0001_auth_init.sql` 只是被**读取**，不会被**执行**。迁移文件写错了，生成阶段就会直接报错——这正是 sqlc 能提前发现问题的原因。

---

## 2. 为什么需要这一步：把错误提前

如果直接在 Go 里拼 SQL 字符串：

```go
db.Query(ctx, "SELECT id, username, emial FROM users") // emial 拼错
```

列名写错、参数顺序写错，只有**运行到这一行**才会报错，甚至可能上线后才发现。

sqlc 的做法是：在生成阶段就读懂你的 SQL 和表结构。如果列名不存在、参数对不上，当场报错；如果一切正常，就生成带类型的函数。于是写业务代码时：

```go
row, err := q.FindUserByEmail(ctx, "a@b.com")
```

参数是 `string`、返回值是明确的 `FindUserByEmailRow`，写错了编译器会拦下来，而不是等到程序跑起来。

---

## 3. 三个输出文件：各管一段

| 文件 | 生成内容 | 作用 | 小白类比 |
| --- | --- | --- | --- |
| `db.go` | `DBTX` 接口、`Queries` 结构体、`New()`、`WithTx()` | 连接层适配器 | 插座 |
| `models.go` | `User`、`Workspace`、`WorkspaceMember` 结构体，`UserStatus` 枚举及其 `Scan/Value` | 数据库表的 Go 映射，供跨多条查询复用的场景使用 | 表的照片 |
| `auth.sql.go` | 每条 SQL 对应一个 SQL 常量、一个 `XxxParams`、一个 `XxxRow`、一个 `(q *Queries) Xxx()` 方法 | 真正执行查询的函数 | 翻译好的菜谱 |

重点理解 `db.go` 里的 `DBTX`：

```go
type DBTX interface {
    Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
    Query(context.Context, string, ...interface{}) (pgx.Rows, error)
    QueryRow(context.Context, string, ...interface{}) pgx.Row
}
```

它只要求对象会做 `Exec / Query / QueryRow` 三件事。而 `*pgxpool.Pool`（连接池）会，`pgx.Tx`（事务）也会。所以同一套查询代码：

- 平时用 `sqlc.New(pool)` 拿连接池版本；
- 要事务时用 `internal/infrastructure/database/pool.go` 里的 `sqlc.New(tx)` 拿事务版本。

**一套查询，两种用法，不需要写两遍。**

---

## 4. 一条 SQL 如何变成一个 Go 函数

`db/queries/auth.sql` 里的一条查询：

```sql
-- name: FindUserByEmail :one
SELECT id, username, email, password_hash, avatar, status
FROM users WHERE email = $1;
```

生成后大致长这样（节选，说明用）：

```go
func (q *Queries) FindUserByEmail(ctx context.Context, email string) (FindUserByEmailRow, error)

type FindUserByEmailRow struct {
    ID           string
    Username     string
    Email        string
    PasswordHash string
    Avatar       pgtype.Text
    Status       string
}
```

对应关系：

| SQL 里的东西 | 生成的 Go 代码 | 规则 |
| --- | --- | --- |
| `-- name: FindUserByEmail` | 方法名 `FindUserByEmail` | 注释就是命名指令 |
| `:one` | 返回单条 `Row` | `:many` 返回切片，` :exec` 只返回 `error` |
| `$1` 只有一个参数 | 直接是 `email string` 入参 | 参数多了才会生成 `XxxParams` 结构体 |
| `SELECT` 的 6 列 | `FindUserByEmailRow` 的 6 个字段 | 列 → 字段，类型从迁移文件推断 |
| `FROM users WHERE ...` | 生成文件里的 SQL 常量 | 原样保留，执行时才真正跑 |

`auth.sql` 里四条查询（`FindUserByEmail`、`FindUserByUsername`、`GetUserByID`、`CreateUser`）的 `SELECT` 列完全一样，但 sqlc 会生成**四个字段相同的 Row 类型**，不会合并。

这不是冗余，而是设计：**每条查询独立拥有自己的返回契约**。以后改其中一条 SQL 的 `SELECT` 列，只会影响它自己的类型，不会波及另外三条。

---

## 5. 三个看起来「不一致」的类型细节

| 现象 | 原因 | 好处 |
| --- | --- | --- |
| `uuid` 生成的是 `string`，不是 `pgtype.UUID` | `sqlc.yaml` 里做了 override：`uuid → string` | JWT 的 `sub` 本来就是字符串，`string` 可以直接用，省掉来回转换 |
| `Row.Status` 是 `string`，但 `models.go` 里是 `UserStatus` 枚举 | 查询里写了 `status::text AS status`，显式转成文本；而 `models.go` 是从迁移文件的 enum 推断的 | 同一个列两种视角：查询结果要简单字符串，表模型要保留枚举语义。有意为之，不是 bug |
| `avatar` 是 `pgtype.Text`，业务层却是 `*string` | 头像允许为 `NULL`，需要能表达「没有值」；`repository.go` 的 `toDomain` 负责把它转成 `*string`（`nil` 表示没头像） | 数据库驱动的类型不泄漏到业务层，领域模型保持干净 |

一句话总结：**生成代码长什么样，取决于配置怎么覆盖、SQL 怎么写、迁移文件怎么定义。三处都能解释，就不是玄学。**

---

## 6. 运行时调用链：生成的代码怎么用

`cmd/api/main.go` 里的装配顺序：

```text
pgxpool.Pool                 连接池，真正连数据库
   │  sqlc.New(pool)
   ▼
*sqlc.Queries                生成出来的查询工具箱
   │  auth.NewPgRepo(q)
   ▼
*auth.PgRepo                 翻译员
   │  auth.NewService(repo)
   ▼
*auth.Service                业务规则
```

`PgRepo` 这一层做两件事：

1. 把 sqlc 生成的 `Row` 类型转换成领域模型 `User`；
2. 把数据库错误翻译成业务错误，例如 `pgx.ErrNoRows`、`23505` 唯一约束冲突。

`Service` 只管业务规则，不需要知道 SQL 长什么样。事务场景下，用 `sqlc.New(tx)` 拿到同一套查询方法的事务版本即可。

---

## 7. 连接池 vs 事务：区别与代码用法

先给结论：**连接池是长期养着的一批数据库连接，用来复用；事务是从连接池里临时借一条连接，把多条 SQL 圈成一个「要么全成功、要么全撤销」的单元。**

最容易误解的一点：**事务不是第二种连接**。它是把池里的一条连接借出来，加上 `BEGIN ... COMMIT / ROLLBACK` 的边界；结束后连接仍归还池。

### 7.1 一句话区分

```text
连接池（长期）：进程启动时建好几条连接，所有请求轮流借；每条 SQL 执行完自动提交，用完归还。

事务（临时）：从池里借一条连接，BEGIN → 多条 SQL → COMMIT / ROLLBACK；
              全成功才提交，出错整段撤销，连接最后归还池。
```

| 维度 | 连接池 `*pgxpool.Pool` | 事务 `pgx.Tx` |
| --- | --- | --- |
| 生命周期 | 进程级：启动时建好，退出时关闭 | 一次操作级：`Begin` 到 `Commit/Rollback` 就结束 |
| 连接数量 | 多条，供并发请求轮流借 | 一条，从池里借出来的 |
| SQL 提交方式 | 每条 SQL 执行完自动提交 | 多条 SQL 统一提交，或一起撤销 |
| 解决什么问题 | 复用连接，避免反复握手 | 保证多步操作「要么全成、要么全撤」 |
| 代码入口 | `pgxpool.New()` / `sqlc.New(pool)` | `pool.Begin()` / `sqlc.New(tx)` |

### 7.2 为什么同一套 `Queries` 能两边用

看生成文件 `internal/infrastructure/database/sqlc/db.go:14-31`：

```go
type DBTX interface {
    Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
    Query(context.Context, string, ...interface{}) (pgx.Rows, error)
    QueryRow(context.Context, string, ...interface{}) pgx.Row
}

func New(db DBTX) *Queries { return &Queries{db: db} }

type Queries struct { db DBTX }

func (q *Queries) WithTx(tx pgx.Tx) *Queries { return &Queries{db: tx} }
```

`DBTX` 只要求 `Exec / Query / QueryRow` 三个方法，而 `*pgxpool.Pool` 和 `pgx.Tx` 都满足。`Queries` 内部只存一个 `db DBTX`，调用 `FindUserByEmail` 时实际执行的是 `q.db.QueryRow(...)`——至于这个 `db` 是连接池还是事务，它根本不关心。

```text
sqlc.New(pool) → Queries{db: pool} → 同款生成方法 → 每条 SQL 各自自动提交
sqlc.New(tx)   → Queries{db: tx}   → 同款生成方法 → 多条 SQL 一起 Commit / Rollback
```

### 7.3 日常路径：连接池

`cmd/api/main.go:46,53`：

```go
pool, err := database.NewPool(ctx, cfg.DatabaseURL) // 建池 + 启动期 Ping
defer pool.Close()

repo := auth.NewPgRepo(sqlc.New(pool)) // Queries 里装的是 pool
```

之后 `PgRepo.FindByEmail`（`repository.go:24-32`）里的 `r.q.FindUserByEmail(ctx, email)` 就走 `pool.QueryRow`，**每条 SQL 各自自动提交**。

### 7.4 事务路径：`WithTx`

`internal/infrastructure/database/pool.go:30-41`：

```go
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(*sqlc.Queries) error) error {
    tx, err := pool.Begin(ctx) // 从池里借一条连接，BEGIN
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx) // 兜底：没 Commit 就回滚，连接归还池

    if err := fn(sqlc.New(tx)); err != nil { // 同一个 tx 传给同款 Queries
        return err // 任一步出错 → 整段撤销
    }
    return tx.Commit(ctx) // 全成功 → 一次提交
}
```

调用方长这样：

```go
err := database.WithTx(ctx, pool, func(q *sqlc.Queries) error {
    repo := auth.NewPgRepo(q) // 这个 repo 里的每条 SQL 都走同一个 tx
    if _, err := repo.Create(ctx, "u1", "a@b.com", "hash"); err != nil {
        return err // 自动回滚
    }
    return nil // 自动 Commit
})
```

两个容易忽略的细节：

- `defer tx.Rollback(ctx)` 是安全网：已经 `Commit` 后再 `Rollback` 是无害的；**漏掉 Rollback 才会泄漏连接**。
- 事务边界放在调用方（service 层），repo 自己不 `Begin/Commit`——否则跨 repo 的事务没法组合。这正是 `pool.go:28-29` 注释强调的。

### 7.5 当前仓库状态

`Register / Login / GetMe` 目前都走**连接池路径**；`WithTx` 已经写好，但还没有业务调用方。`Register` 里的「查邮箱 → 查用户名 → Create」是三次独立自动提交，并不是一个事务。将来出现「必须同时成功」的多步写操作时，才需要在 service 层用 `WithTx` 包起来。

---

## 8. 三条使用规则

1. **生成文件不要手改。** 每个生成文件头部都是 `Code generated by sqlc. DO NOT EDIT.`，下次 `sqlc generate` 会整体覆盖。
2. **改查询先改 `db/queries/*.sql`，再 `sqlc generate`。** SQL 是唯一事实源，`.go` 文件只是产物。
3. **`generate` 不碰数据库。** 不建库、不建表、不跑迁移；建表是 `goose up` 的事。迁移文件只是被 sqlc 读取用来推断结构，所以迁移写错会直接报错。

---

## 9. 验证生成结果是否同步

在 PowerShell 中执行：

```powershell
& "$(go env GOPATH)\bin\sqlc.exe" generate
git status --short internal/infrastructure/database/sqlc
```

第二条命令**没有输出**，说明生成代码和 SQL 一致；如果有文件被改动，说明你刚改过 SQL 但还没重新生成，或者有人手改了生成文件。

---

## 10. 常见误解速查

| 误解 | 实际情况 |
| --- | --- |
| `sqlc generate` 会建表 | 不会。建表是 `goose up` 的事；sqlc 只读取迁移文件 |
| 直接改 `auth.sql.go` 就能加查询 | 会被下次生成覆盖。要改 `db/queries/auth.sql` 再生成 |
| 四个 `Row` 类型字段一样，是重复代码 | 每条查询独立拥有返回契约，改一条不波及其他 |
| `status` 一处是 `string`、一处是枚举，是写错了 | `Row` 来自 `status::text` 显式转换；`models.go` 来自迁移文件推断 |
| 程序运行时还要读迁移文件 | 不需要。迁移文件只在 `sqlc generate` 时被读取 |
| `-- name: ... :one` 只是注释 | 它是 sqlc 指令，决定生成的方法名和返回数量 |
| 事务是和连接池并列的另一种连接 | 事务只是从池里借一条连接，加上 `BEGIN/COMMIT/ROLLBACK` 边界，结束仍归还池 |
| `Register` 的查重 + 创建是一个事务 | 不是，三次查询各自自动提交；`WithTx` 已备好但暂无业务调用方 |

---

**一句话总结：** 你负责写 SQL 和建表语句，`sqlc generate` 负责把 SQL 提前翻译成类型安全的 Go 函数；数据库真正的创建和运行，跟它无关。
