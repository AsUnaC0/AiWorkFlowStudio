# auth —— 阶段 5（已实现）

对应旧代码：`backend/dist/src/auth/{auth.controller,auth.service,jwt.strategy,guards,dto}.js`；
响应契约：`backend/testdata/samples/auth/*.json`（200/400/401/409 全对齐）。

## 已实现的三个接口

| 接口 | 行为 |
| --- | --- |
| `POST /api/auth/register` | 查重邮箱/用户名 → bcrypt cost 10 → 建 User → 发 token |
| `POST /api/auth/login` | 按邮箱查用户 → 比 hash → 发 token；错误统一 401「邮箱或密码不正确」 |
| `GET /api/auth/me` | Bearer token → 验签/过期 → 回查用户 → 返回 PublicUser |

**旧实现只建 User，不建 Workspace。** 没有擅自加 `/logout`（JWT 无状态，前端清 token 即可）；不要为了“补全”改契约。

## 文件职责

- `dto.go`：请求结构与 class-validator 英文文案，错误用 `；` join；
- `service.go`：业务规则 + 哨兵错误 + JWT 签发/验证，不 import `net/http`；
- `repository.go`：sqlc 查询 → 领域模型；唯一约束冲突映射成 409；
- `middleware.go`：对应 JwtAuthGuard + JwtStrategy， Principal 用私有 context key；
- `handler.go`：只解析/映射错误/序列化，成功响应是裸 JSON；
- `routes.go`：三个路由集中注册，`/api` 前缀由 platform 层决定。

## 硬约束

- bcrypt cost 固定 10（旧 `auth.service.ts` 写死），JWT TTL 7 天，算法固定 HS256；
- 401 文案由 `shared/apperr` 按路径重写：登录接口固定「邮箱或密码不正确」，其余固定「登录已过期，请重新登录」；
- `passwordHash` 绝不能进 DTO；
- API Key 哈希存储、只显示一次；登录限流是新增能力，尚未实现。
