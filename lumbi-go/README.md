# lumbi-go —— LUMOBI 后端 Go 重写工程骨架

> 依据：`docs/vue3+go/LUMOBI-Go后端学习与重写计划.md`（v6）§3 架构基线、§6 目录结构、§7 技术选型。
>
> **当前状态：骨架 + 阶段 5 登录注册模块已实现。** `POST /api/auth/register`、`POST /api/auth/login`（JWT + bcrypt cost 10）、`GET /api/auth/me`（Bearer 认证）可用；其余业务模块仍是空目录，按注释往里填代码。

---

## 1. 一眼看懂目录

```text
lumbi-go/
├── cmd/
│   ├── api/main.go          HTTP 入口：只做装配 → 启动 → 优雅关闭
│   └── worker/main.go       异步 worker 入口（阶段 16 接 asynq）
├── internal/
│   ├── modules/             业务模块：一模块一目录，handler/service/repository 三层
│   │   ├── demo/            阶段 3 的复制基准（先做成 CRUD 模板）
│   │   ├── auth/ user/ workspace/ workflow/ ...   其余 22 个业务模块
│   ├── infrastructure/      技术能力：不含业务规则
│   │   ├── database/        pgx pool + WithTx + sqlc 生成代码（sqlc/ 不放手写代码）
│   │   ├── redis/ logger/ storage/ llm/ queue/ docparse/
│   ├── shared/              跨模块纯工具：apperr / middleware / pagination / netguard
│   └── platform/            生命周期装配根：config + HTTP Server 组装
├── db/
│   ├── migrations/          goose 纯 SQL 迁移（up + down；生产禁用 down 回滚）
│   └── queries/             sqlc 的 .sql 查询（SQL 可见、可 EXPLAIN）
├── testdata/samples/        旧接口真实响应样本（阶段 0 抓，写 DTO 时对照）
├── api/openapi.yaml         契约源头（自己写，不从旧系统导出）
├── e2e/                     端到端脚本
├── scripts/                 ETL / spike 等辅助脚本
├── Makefile docker-compose.yml sqlc.yaml .env.example
└── go.mod
```

**为什么不用 `internal/pkg`**：`pkg` 在 Go 社区语义模糊；跨模块共享统一放 `internal/shared`。

---

## 2. 依赖方向（只能向下，不能回头）

```text
handler  →  service  →  repository  →  db(sqlc/pgx)
  ↑            ↑             ↑
  └── 共享：shared/*、infrastructure/*（不含业务）

main / platform 是装配根，只有它们可以 new 所有层。
```

- handler 不 import `pgx`；service 不 import `net/http`。
- 模块之间只通过对方的 **service 公开方法**调用，禁止 import 别人的 repository。
- 接口定义在**消费方**（如 `service.go` 里的 `Repo interface`），不为每个 struct 建接口。
- 共享类型放 `shared`，且只放纯数据与纯函数。

---

## 3. 现在能跑什么

```bash
cp .env.example .env       # 本地配置（已被 .gitignore 忽略）
make run                   # 等价于 go run ./cmd/api
curl localhost:8080/api/health
make test                  # go test ./...
make race                  # go test ./... -race（阶段 2 起必须干净；需 CGO + gcc）
```

响应是**裸 JSON**（不是 `{code,message,data}`）；错误统一为 `statusCode/error/message/path/timestamp`。

首次启用登录注册需要建库并跑迁移（复用旧后端同一个 PostgreSQL 实例）：

```bash
# ① 在旧实例（容器 ai-workflow-postgres）里建独立库 lumbi_go
docker exec ai-workflow-postgres psql -U workflow -d postgres -c "CREATE DATABASE lumbi_go;"

# ② 用 .env 里的 DATABASE_URL 跑 goose 迁移
goose -dir db/migrations postgres "postgres://workflow:workflow@localhost:5432/lumbi_go?sslmode=disable" up
```

之后注册 → 登录拿 `accessToken` → `GET /api/auth/me` 带 `Authorization: Bearer <token>`。
未配 `DATABASE_URL` 时服务只挂健康检查，方便无库冒烟。

---

## 4. 写后续代码前必须遵守的硬约定

| 约定 | 原因 |
| --- | --- |
| 成功响应 = 裸 JSON；错误 = `statusCode/error/message/path/timestamp` | 前端零改动，`src/utils/request.ts` 不解 `res.code` |
| 未知字段静默忽略 | 对应 NestJS `whitelist: true`；**不要**开 `DisallowUnknownFields` |
| 全局前缀 `/api`，路由集中注册在各模块 `routes.go` | 对应 `setGlobalPrefix('api')`，main.go 不堆路由 |
| 中间件顺序：`RequestID → RealIP → Logger → Recoverer → CORS → Timeout → [Auth] → Handler` | SSE 路由**不挂**全局 Timeout；Server 的 `WriteTimeout` 不设 |
| 迁移用 goose，查询用 sqlc，**禁止 GORM AutoMigrate** | 记忆里已有 `prisma migrate dev` 删索引的教训 |
| 构造函数注入、无包级全局 DB、禁止 `init()` 里做 IO | 可测试、启动顺序可控（logger 例外） |
| 启动：`config → logger → db → redis → client → repo → svc → handler → router → http.Server`；关闭严格反向 | 先停接收请求，再断依赖 |
| SSRF 统一走 `shared/netguard` | 原项目两套实现不一致；http 节点与 MCP 都复用它 |
| `MCP_STDIO_ALLOWED_COMMANDS` 白名单沿用 | 原项目已存在，不是新设计 |

---

## 5. 接下来各阶段往哪里填

| 阶段 | 本目录里的落点 |
| --- | --- |
| 0 | `testdata/samples/`、`db/migrations/0001_init.sql`、`scripts/`（spike 与 ETL） |
| 2 | `internal/shared/middleware/`、`internal/platform/server.go` 换成 chi 路由组、Walking Skeleton |
| 3 | `internal/modules/demo/` 六件套 + `internal/shared/apperr/` + `tx.go` |
| 4 | `db/queries/*.sql` + `sqlc.yaml` 生成到 `internal/infrastructure/database/sqlc/` |
| 5 | `auth` 已实现（register/login/me + JWT + bcrypt + goose 迁移）；接着做 workspace / 权限 / 好友 |
| 5 起 | 按阶段填 `internal/modules/<模块>/`，每模块一个 `routes.go` |
| 16 | `cmd/worker/main.go` + `internal/infrastructure/queue/` |
| 17 | `api/openapi.yaml` 全量契约、`e2e/`、Docker + 监控 |
