# LUMOBI Go 后端学习与重写计划

> **目标：通过重写现有 NestJS 后端，系统学习 Go，并最终完成 LUMOBI 的 Go 后端版本。**

这份计划不是单纯的 Go 学习教程，而是一份**知识学习清单 + 原 NestJS 功能迁移清单 + 实际开发任务清单**。

## 学习闭环

学习过程应形成以下闭环：

1. **学习 Go 知识**：明确完成模块所需的技术。
2. **阅读 NestJS 原实现**：理解原有业务逻辑、数据结构、API 和依赖关系。
3. **使用 Go 重写**：自己实现、调试、测试、验证。
4. **对比原 NestJS**：验证行为、接口、数据兼容、性能及错误处理。

**每完成一个模块，就掌握一部分 Go 后端能力，而不是学完 Go 再开始项目。**

## 一、总体学习与重写路线

整个重写项目划分为 12 个阶段：

| 阶段 | 类型 | 主题 | 目标 |
| --- | --- | --- | --- |
| 阶段 0 | 准备 | 原 NestJS 项目分析与 Go 工程准备 | 明确 API、业务模块、数据库、依赖和迁移边界。 |
| 阶段 1 | 基础 | Go 语言核心语法 | 掌握 Struct、Interface、Pointer、Error、Slice、Map、Package。 |
| 阶段 2 | 工程 | Go 后端基础工程 | 掌握 Gin、配置、日志、数据库、Redis、Middleware、错误处理。 |
| 阶段 3 | 业务 | Auth / User / Permission | 完成认证、JWT、用户、权限、API Key。 |
| 阶段 4 | 业务 | Workspace / Friends | 完成 Workspace、成员、邀请、公开资源、好友。 |
| 阶段 5 | 核心 | Workflow 管理 | 完成 Workflow CRUD、版本、发布、保存。 |
| 阶段 6 | 核心 | Workflow Engine | 完成节点注册、执行上下文、调度、日志、节点执行器。 |
| 阶段 7 | AI | AI Provider / Chat / SSE | 完成多模型适配、流式输出、Embedding、结构化输出。 |
| 阶段 8 | AI | Knowledge / RAG | 完成文件解析、Chunk、Embedding、向量检索、重向量化。 |
| 阶段 9 | AI | Agent Runtime | 完成任务决策、工具调用、Agent Loop、Workflow Tool。 |
| 阶段 10 | 扩展 | Skill / MCP | 完成 Skill Runtime、MCP Client、Tool Registry、授权。 |
| 阶段 11 | 工程 | 异步任务、文件、运行管理 | 完成 Worker、队列、任务状态、文件生成、导出。 |
| 阶段 12 | 交付 | 部署、测试、监控、迁移验收 | 完成 Docker、测试、日志、监控、API 兼容性、部署。 |

> 时间参考：每天约 2～3 小时，按 4～6 个月完成比较现实。时间不是硬性要求，复杂模块以验收结果为准。

## 二、阶段 0：重写前的准备工作

**这一阶段不学习 Go，先摸清原 NestJS 项目。**

如果直接开始写 Go，AI 很容易根据零散代码生成不完整的后端，最终导致业务逻辑遗漏。

### 0.1 需要学习什么？

| 知识 | 学习目的 |
| --- | --- |
| HTTP API | 理解原 API 的接口协议 |
| REST API | 理解资源与接口设计 |
| JSON | 理解请求和响应结构 |
| PostgreSQL | 了解原数据库结构 |
| Redis | 了解现有缓存、任务状态 |
| NestJS 模块结构 | 理解原项目业务分层 |
| Prisma | 理解数据访问与模型关系 |

### 0.2 需要在原项目中整理什么？

**建议先让 AI 对原 NestJS 项目进行一次系统审计。**

| 清单 | 具体内容 |
| --- | --- |
| API 清单 | 所有 Controller、路由、HTTP Method |
| DTO 清单 | 请求参数、校验规则 |
| 响应清单 | API 返回结构 |
| 数据库清单 | Prisma Schema、表、关系 |
| 模块清单 | 所有 NestJS Module |
| Service 清单 | 所有业务逻辑 |
| Middleware | Guard、Interceptor、Pipe |
| 认证体系 | JWT、Token、权限 |
| Redis | 使用场景、Key、数据结构 |
| BullMQ | Queue、Job、Worker |
| AI | Provider、模型配置 |
| Workflow | Engine、Executor |
| RAG | Retrieval、Embedding |
| Agent | Agent 运行逻辑 |
| Skill | 类型、授权、执行 |
| MCP | Server、Tools、连接 |
| 文件 | 上传、存储、解析 |
| 实时通信 | SSE、WebSocket |
| 外部依赖 | 七牛云、模型服务、第三方 API |

### 0.3 交付物

- 原 NestJS API 总清单
- 原 Prisma 数据库结构清单
- NestJS 模块依赖图
- Redis 使用清单
- BullMQ 任务清单
- AI Provider 清单
- Workflow 节点清单
- MCP / Skill / Agent 功能清单
- SSE / WebSocket 事件清单
- 文件存储清单
- Go 重写优先级清单

**验收标准：能够明确原 NestJS 后端每个模块的功能、API、依赖、数据结构及其与其他模块的关系。**

## 三、阶段 1：Go 语言核心学习清单

**目的：能独立阅读和编写 Go 代码，为重写后端做准备。**

### 1.1 必学知识清单

#### 基础语法

- 变量、常量
- 基础数据类型
- 类型转换
- 运算符
- if / switch / for
- 函数
- 多返回值
- 匿名函数
- 闭包

#### 数据结构

- Array
- Slice
- Map
- Struct
- Pointer
- Struct Tag
- 嵌套 Struct

#### Go 特性

- Interface
- Method
- Error
- Error Wrapping
- Defer
- Panic / Recover
- Package
- Go Module
- 泛型基础

#### 并发

- Goroutine
- Channel
- Buffered Channel
- Select
- WaitGroup
- Mutex
- RWMutex
- Context
- Race Condition
- Goroutine 泄漏

#### 工程能力

- go mod
- go fmt
- go vet
- go test
- Go Debug
- Go Benchmark
- Go Profiling 基础

### 1.2 学习任务

不要只做语法练习，完成下面的练习：

| 练习 | 需要掌握 |
| --- | --- |
| 实现用户 Struct | Struct、Pointer |
| 实现用户集合 | Slice、Map |
| 实现一个接口 | Interface |
| 实现错误包装 | Error |
| 实现简单配置读取 | Package |
| 实现并发任务 | Goroutine |
| 实现并发结果收集 | Channel |
| 实现并发安全计数器 | Mutex |
| 实现任务取消 | Context |
| 实现 Worker Pool | Goroutine、Channel |

### 1.3 阶段验收

**编写一个 Go 并发任务模拟系统。**

模拟 10 个任务并发执行，限制最多 3 个任务同时运行，支持取消任务、错误处理和结果收集。

完成该练习后，你应该能解释：

- 为什么需要 Goroutine？
- Channel 和 Mutex 的区别？
- 为什么不能无限制地创建 Goroutine？
- Context 如何取消任务？
- 如何避免 Goroutine 泄漏？
- 如何保证并发安全？

## 四、阶段 2：Go 后端基础工程

**对应重写：NestJS App Module、Config、Middleware、基础设施。**

这是 Go 后端的底座，后续所有模块都依赖它。

### 2.1 学习清单

| 知识 | 学习内容 | 对应重写 |
| --- | --- | --- |
| Gin | Router、Handler | Controller |
| HTTP | Request、Response | API |
| JSON | 编解码 | DTO |
| Middleware | 中间件 | Nest Middleware |
| Context | 请求生命周期 | 请求控制 |
| Config | 环境变量、配置文件 | Config Module |
| Logger | 日志 | Logger Module |
| Error | 错误统一处理 | Exception Filter |
| Database | PostgreSQL | Prisma |
| ORM | GORM | Prisma |
| Redis | Redis Client | Redis Module |
| Validation | 参数校验 | class-validator |
| CORS | 跨域 | Nest CORS |
| Recovery | Panic 恢复 | Nest Exception |
| OpenAPI | API 文档 | Swagger |

### 2.2 推荐技术选型

| 功能 | 推荐 |
| --- | --- |
| Web 框架 | Gin |
| ORM | GORM |
| PostgreSQL | pgx / GORM |
| Redis | go-redis |
| 配置 | Viper 或标准库 |
| 日志 | slog 或 Zap |
| JWT | golang-jwt/jwt |
| 参数校验 | go-playground/validator |
| OpenAPI | swaggo 或其他 OpenAPI 方案 |
| UUID | google/uuid |
| 测试 | testing + httptest |
| Docker | Docker Compose |

**建议减少不必要的框架依赖。Go 的标准库已经很强，优先理解标准库，再使用必要的第三方库。**

### 2.3 实际重写任务

#### 任务 A：建立 Go API 服务

- 初始化 Go Module
- 创建 Gin Router
- 创建 API 入口
- 实现健康检查
- 实现统一响应结构
- 实现统一错误处理
- 实现 Recovery
- 实现 Logger
- 实现 CORS
- 实现配置读取

#### 任务 B：数据库连接

- PostgreSQL 连接
- 数据库连接池
- 连接超时
- 数据库关闭
- GORM
- 原 Prisma Schema 映射
- 基础查询
- 事务

#### 任务 C：Redis

- Redis 连接
- String
- Hash
- TTL
- Pipeline
- Redis 错误处理
- Redis 关闭

#### 任务 D：API 基础规范

建议所有接口继续保持原有响应规范，具体以原 NestJS 项目为准。

例如：

```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

### 2.4 阶段验收

**建立一个完整的 Go Backend Skeleton。**

能够启动服务、连接 PostgreSQL 和 Redis、读取配置、处理请求、返回统一响应、记录日志、处理错误、生成 API 文档。

## 五、阶段 3：Auth / User / Permission

**对应重写：NestJS Auth、User、Passport、Guard、Permission。**

### 3.1 学习清单

| 知识 | 学习内容 |
| --- | --- |
| HTTP Authentication | 认证机制 |
| JWT | Token |
| Password Hash | bcrypt / Argon2 |
| Middleware | 认证中间件 |
| Context | 用户信息传递 |
| RBAC | 权限管理 |
| SQL | 用户查询 |
| Transaction | 事务 |
| Validator | 参数校验 |
| Security | 密码、Token、安全 |

### 3.2 原 NestJS 模块迁移清单

#### Auth

- 登录
- 注册
- Token 生成
- Token 验证
- Token 刷新（如果原项目有）
- 登出
- 密码加密
- 密码修改
- 认证 Middleware

#### User

- 用户查询
- 用户详情
- 用户更新
- 用户列表
- 用户状态
- 用户删除（如果原项目有）
- 用户相关业务

#### Permission

- 用户角色
- 资源权限
- API 权限
- Workspace 权限
- Owner
- Member
- 访问校验

#### API Key

- API Key 创建
- API Key 验证
- API Key 删除
- API Key 权限
- API Key 相关限流（如原项目有）

### 3.3 Go 学习与重写对应

| Go 知识 | 应用 |
| --- | --- |
| Gin Middleware | JWT 认证 |
| Struct | User Model |
| GORM | 用户查询 |
| Error | 登录错误 |
| Context | User ID 传递 |
| Interface | Repository |
| Transaction | 用户业务 |
| Validator | 注册校验 |

### 3.4 阶段验收

- 注册
- 登录
- JWT
- 用户 CRUD
- 认证中间件
- 权限校验
- API Key
- 与原前端正常交互

## 六、阶段 4：Workspace / Friends / Resource

**对应重写：Workspace、Workspace Members、Friends、邀请、资源管理。**

### 4.1 学习清单

- GORM Association
- PostgreSQL 关联
- 多对多
- 一对多
- SQL JOIN
- Transaction
- Pagination
- Permission
- 状态机基础
- 数据权限

### 4.2 重写清单

#### Workspace

- Workspace 创建
- Workspace 列表
- Workspace 详情
- Workspace 更新
- Workspace 删除
- Workspace Owner
- Workspace Members
- Workspace 权限
- Workspace 公开/私有
- Workspace 资源管理

#### Members

- 成员邀请
- 成员加入
- 成员移除
- 成员权限
- 成员列表
- Owner 权限

#### Friends

- 好友列表
- 好友请求
- 好友接受
- 好友拒绝
- 好友删除
- 好友邀请 Workspace

#### Resource

- Resource Owner
- Resource Members
- Resource Visibility
- Resource Permission
- Resource Sharing

### 4.3 阶段验收

**完整恢复 Workspace 业务体系。**

用户可以创建 Workspace、管理成员、邀请好友、访问共享资源，并且权限校验符合原业务规则。

## 七、阶段 5：Workflow 管理模块

**对应重写：Workflow CRUD、Workflow Version、Publish、Workflow 保存与复制。**

这一阶段先不重写执行引擎，只完成 Workflow 的管理、保存和发布相关业务。

### 5.1 学习清单

| 知识 | 为什么需要 |
| --- | --- |
| JSON | Workflow 配置存储 |
| PostgreSQL JSONB | 节点配置 |
| GORM | Workflow 数据操作 |
| Transaction | 保存、版本 |
| SQL | 查询、分页 |
| Struct | Workflow 模型 |
| Interface | 数据访问抽象 |
| Error | 保存异常 |
| API Design | Workflow API |

### 5.2 重写清单

- Workflow 创建
- Workflow 列表
- Workflow 详情
- Workflow 更新
- Workflow 删除
- Workflow 复制
- Workflow 保存
- Workflow 版本
- Workflow 发布
- Workflow 取消发布（如果原项目有）
- Workflow 运行配置
- Workflow 公开/私有
- Workspace 关联
- Workflow 权限
- Workflow 数据验证

### 5.3 重点学习：JSONB

Workflow 画布数据通常涉及：

- Nodes
- Edges
- Node Config
- Position
- Parameters
- Connections

这类结构可能适合使用 PostgreSQL JSONB 保存，但应以原项目真实数据结构为准。

Go 需要学习：

- JSON Marshal
- JSON Unmarshal
- 自定义类型
- Struct Tag
- JSONB
- JSON Schema（如用于校验配置）
- 数据结构校验

### 5.4 阶段验收

**Go 后端能够完整管理 Workflow。**

前端 Workflow Editor 能够加载、编辑、保存、复制、发布工作流，数据与原数据库兼容。

## 八、阶段 6：Workflow Engine

> 当前提供的原始内容到此为止。本阶段及阶段 7～12 的详细学习清单、重写任务与验收标准待后续补充。
