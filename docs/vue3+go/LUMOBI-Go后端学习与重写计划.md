# LUMOBI Go 后端学习与重写计划

> **版本**：v6 · 2026-12-02（**范围收缩版，实施基线**）
> **性质**：可执行的重写实施文档。每阶段统一五栏（学什么 / 为什么 / 对应原代码 / Go 重写什么 / 怎么验收）。
>
> **v6 相比 v5.2（本轮唯一变化）**：**删除双跑对照体系**。前端保持不变，后端用 Go 全部重写，验收标准简化为「响应正确的数据格式 + 前端页面可用」。
> - 删除：`contract/` 框架、M1/M2/M3 三种对照模式、归一化规则、DB checksum 比对、需求基线文档
> - 保留：响应样本（写 DTO 时对照）、Go 侧接口测试、前端走查
> - 不变的：18 个阶段与顺序、技术选型、ETL 与数据迁移、安全与性能要求
> - 明细见附录 H
>
> **v5.2 及更早的变更**见附录 E / F / G（其中涉及双跑的条目已被本轮取代）。

---

## 0. 项目背景、目标与使用方式

### 0.1 背景

LUMOBI 是一个 AI 工作流平台：用户在工作流画布上编排节点（LLM / RAG / HTTP / 条件判断），平台负责执行、记录运行、并提供知识库、Agent 对话、技能与 MCP 工具连接能力。

当前后端是 NestJS + Prisma + BullMQ，32,594 行 TypeScript。选择用 Go 重写，目的有两个：

1. **技术目标**：拿到一套更适合长连接、高并发、轻量部署的后端。
2. **学习目标**：借这次重写系统掌握 Go 后端开发（这才是本计划的主线）。

### 0.2 重写目标（可判定的）

| 目标 | 判定方式 |
| --- | --- |
| 前端零改动 | 147 个接口**响应格式对得上**（字段名/类型/层级/状态码/错误结构，口径见 §0.8），Vue 页面无需改一行 |
| 功能对齐 | 24 个模块、32,594 行对应的能力全部可用 |
| 性能不劣化 | 固定测试条件下达到 §17.5 的验收阈值（P50/P95 ≤ 旧版 ×1.1、P99 ≤ ×1.2、QPS ≥ ×0.95），**按场景分别统计**，AI 类请求拆分后端耗时与上游耗时 |
| 数据不丢失 | 五项迁移校验全过（行数 / 登录 / 检索 / 工作流 / 文件） |
| 你学会了 Go | 每阶段 DoD 的「讲清」栏能过 |

> **性能阈值的适用范围**：P50/P95/P99 与 QPS 阈值**仅适用于普通 CRUD 和复杂查询/向量检索**两类场景。SSE、Workflow、Agent、异步任务按 §17.5 对应场景的专项指标验收——SSE 看首字节时间与并发连接数，Workflow 看端到端与节点耗时，Agent 拆后端开销/模型耗时/工具耗时，异步任务看吞吐与积压恢复时间。

> **验收口径（2026-12-02 定稿）**：前端保持不变，后端全部用 Go 重写。目标是**业务能力继承 + 响应格式对齐**，不要求实现一致。验收只看两件事：① 响应数据格式正确（字段名/类型/层级/状态码/错误结构）② 原 Vue 页面能正常跑。不建对照框架，不跑逐字段 diff。

### 0.3 四条已定决策

| 决策 | 选择 | 直接推论 |
| --- | --- | --- |
| 代码分工 | **混合**：核心链路手写，样板代码 AI 生成 | 每阶段标出「手写 / 生成」边界，见 §2.3 |
| 新旧过渡 | **独立新库重来** | 数据库可重设计（原生 enum、去掉遗留列），但必须补 ETL；「按路由灰度」不可行，见 §2.6 |
| 文档栈 | **全部用 Go 重写** | PDF/DOCX/Excel 无对等库，阶段 0 必须出 spike 结论 |
| 工程标准 | **借机整理成边界清晰的工程** | §3 架构基线 + 三条贯穿轨道 |

### 0.4 标记约定

| 标记 | 含义 |
| --- | --- |
| `[必做]` | 本阶段必须掌握，卡住不能往下走 |
| `[用到再学]` | 先知道存在，真需要时再深入 |
| `[陷阱]` | 已知会踩的坑 |
| `[本项目事实]` | 经代码核实，不要凭印象或审阅意见假设 |

### 0.5 知识点三级标准（替代"学过就算会"）

| 级别 | 标准 | 检验方式 |
| --- | --- | --- |
| **理解** | 能解释它是什么、解决什么问题、代价是什么 | 不看资料口述 3 分钟 |
| **实践** | 能不依赖 AI 独立写出最小实现 | 空文件手写，`go test` 通过 |
| **应用** | 能在 LUMOBI 对应模块里正确使用，并说出为什么这样用而不是那样 | 在真实代码里找到位置，讲清取舍 |

以 Interface 为例：理解「Go 接口是隐式实现」→ 实践「独立定义 `NodeExecutor` 并写两个实现」→ 应用「用它设计节点注册表，并解释为什么不为每个 struct 都建接口」。

> 阶段 1 的语法项只需过前两关；阶段 2 之后所有知识点必须过三关。

### 0.6 阶段统一模板（五栏）

从阶段 1 起，每阶段固定五栏，顺序不变。你以后自己推进或让 AI 辅助时，照着五栏填就能开工，不需要重新分析。

| 栏 | 回答什么 |
| --- | --- |
| **1 需要学习什么** | 知识清单，标 `[必做]` / `[用到再学]` |
| **2 为什么学这些** | 连到 LUMOBI 的具体问题，不是泛泛的"很重要" |
| **3 对应原 NestJS 代码** | 具体文件路径，先去读再写 |
| **4 Go 侧重写什么** | 任务清单 + 手写/生成分工 |
| **5 如何测试与验收** | 7 维验收表 + DoD 三段式 |

### 0.7 每个模块的学习闭环（六步，顺序不可跳）

五栏是文档结构，六步是**你的动作顺序**。每个模块都走一遍：

| 步 | 动作 | 产出 |
| --- | --- | --- |
| 1 读原实现 | 找到 Controller / Service / DTO / 数据库操作，**画出完整调用链** | 一张数据流草图 |
| 2 学对应 Go 知识 | 只学本模块真正需要的，不提前钻研 | 本阶段「需要学习什么」里勾掉 `[必做]` |
| 3 自己设计 | 先写数据结构、接口、业务流程，必要时画流程图 | 设计草稿（先不给 AI 看） |
| 4 AI 辅助实现 | 让 AI **审查设计**、补样板代码；核心逻辑自己写 | 可运行的代码 |
| 5 独立解释与修改 | 不看 AI 的解释自己讲清；改一个需求并跑通测试 | 能过「讲清」栏 |
| 6 响应格式与前端验证 | 响应字段、状态码、错误结构对得上，页面能跑通后再进下一模块 | 7 维表全绿 |

**两条纪律**：
- **不要"把 Go 语法学完"当开始重写的前提**——阶段 1 只建立最小集
- **不要"AI 全写完"却认为自己学会了**——第 3、5 步不能外包，这两步才是能力所在

### 0.8 统一验收 7 维（每阶段必过）

只写「完成 XXX 功能」不算验收。每阶段收尾填这张表，7 维全绿才算过：

| 维度 | 要求 |
| --- | --- |
| 功能完整性 | 原 NestJS 对应功能全部覆盖，无遗漏入口 |
| 响应格式 | **前端拿到的字段名、类型、层级、状态码、错误结构都对**（前端不改，所以这是硬约束） |
| 数据兼容性 | 原有数据能正常读取与更新 |
| 权限正确性 | 不同用户/角色的访问权限符合原规则 |
| 异常处理 | 错误码、错误信息、边界情况正确 |
| 自动化测试 | 核心业务测试通过（Go 侧自测，不依赖旧后端） |
| 前端验证 | 原 Vue 页面实际操作可用 |

**「响应格式」怎么验**（三种手段，都便宜）：

| 手段 | 做法 | 成本 |
| --- | --- | --- |
| 响应样本 | 开阶段前用 curl 打一次旧接口，把真实响应存进 `testdata/samples/<module>/`，写 DTO 时对照它 | 每个模块 10 分钟 |
| 接口测试 | Go 侧 `httptest` 断言：字段集合、类型、状态码、错误 body 形状 | 每条 15 分钟 |
| 前端走查 | 真实页面点一遍主流程 | 每阶段半天 |

**必须对上的**：HTTP 状态码、JSON 字段名与类型与层级、错误 body 结构与文案、SSE 事件名与顺序。
**不必对上**：记录 id 的具体值、时间戳、JWT 字符串、分页 total。

> 这里没有「新旧逐字段 diff」。前端不改，页面能跑通 + 接口测试断言字段，就已经证明格式对了。

**原始字节比较**只对**纯静态接口**（如健康检查、枚举字典）额外做一次，不作全局标准。

---

## 1. 基线：先看清要重写的东西有多大

### 1.1 实测数字

| 项目 | 数量 |
| --- | --- |
| TypeScript 文件 | 191 |
| 代码行数 | 32,594 |
| NestJS Module | 24 |
| Controller | 20 |
| HTTP 接口 | 147 |
| Service | 46 |
| Prisma Model | 31 |
| Prisma Schema 行数 | 1,035 |
| 手写 Migration | 27 |
| `Json` 字段 | 16 |
| 数组字段 | 40 |
| enum | 0（全用 String，新库可改真 enum） |
| `queryRaw` / `executeRaw` | 9 处 |
| **BullMQ 队列** | **4**（见 §1.4） |
| **现有测试文件** | **5**（`*.spec.ts`，另有 1 个 e2e） |
| **限流实现** | **无**（无 Throttler，无 rate-limit） |
| 工作流节点类型 | 8：`start` `input` `llm` `output` `prompt` `rag` `http` `condition` |
| SSRF 防护 | **两套且不一致**：`workflows/engine/ssrf-check.service.ts`（无 DNS 校验、跟随重定向）vs `mcp/mcp-url-guard.service.ts`（有） |
| **知识库向量** | **已是 pgvector**：`KnowledgeBaseEmbeddingVersion`（含 `dimensions` / `vectorTable` / `status` / `isActive`）+ **每个版本一张物理表**，列固定 `vector(dimensions)`，可建 HNSW |
| **遗留向量列** | `DocumentChunk.embedding Unsupported("vector(768)")` + 手写索引 `dc_embedding_ivf`（IVFFlat），见 `docs/vue3+nestJS/待理清-DocumentChunk遗留向量列与手写迁移.md` |
| **记忆向量** | `Memory.embedding Float[]` + 应用层余弦，**有意设计**（schema 注释写明理由），不是技术债 |
| **MCP stdio 白名单** | **已存在**：环境变量 `MCP_STDIO_ALLOWED_COMMANDS` |

`[本项目事实]` 关键几条：

- **几乎没有测试** → 没有可复用的测试资产，Go 侧测试要自建（但不做新旧对照，见 T1）
- **没有限流** → Go 侧补限流是**新增能力**，不是迁移项，别指望有原实现可参照
- **没有 Code 节点** → 「Code 节点沙箱」不适用；真风险是 http 节点 SSRF + MCP stdio 子进程
- **两套 SSRF** → Go 侧统一成一套，这是重写红利
- **知识库的向量版本化已经做对了** → 不要"重新设计"它，照搬 `每个版本一张物理表` 的方案（§13.5）；新库红利是**去掉遗留的 `DocumentChunk.embedding` 列与 `dc_embedding_ivf` 索引**，不是引入 pgvector
- **Memory 的 `Float[]` 不要改成 pgvector** → 原设计权衡过：单用户记忆几十~几千条，应用层余弦够用，改 pgvector 反而要付"每版本一张表"的代价
- **MCP 命令白名单已存在** → Go 侧沿用 `MCP_STDIO_ALLOWED_COMMANDS` 语义，不必新设计

### 1.2 模块体量（决定阶段划分）

| 模块 | 行数 | v1 是否覆盖 |
| --- | --- | --- |
| platform-tools | 5,291 | ❌ |
| mcp | 3,913 | ✅ |
| agent | 3,096 | ✅ |
| workflows | 3,036 | ✅ |
| files | 2,785 | ⚠️ |
| knowledge | 2,349 | ✅ |
| chat-files | 1,737 | ❌ |
| ai | 1,492 | ✅ |
| assistant | 1,310 | ❌ |
| llm-config | 1,127 | ❌ |
| memory | 1,115 | ❌ |
| persona | 947 | ❌ |
| dashboard | 918 | ❌ |
| storage | 394 | ❌ |
| tts | 370 | ❌ |
| web-search | 347 | ❌ |
| workspaces | 360 | ✅ |
| friendship | 332 | ⚠️ |
| skill | 300 | ✅ |
| auth | 283 | ✅ |
| desktop-pet | 248 | ❌ |
| common / prisma / queues | 844 | ❌ |

**v1 的 12 阶段漏掉 13,804 行（42.3%）。** v4 的 18 阶段覆盖 100%。

### 1.3 依赖方向（决定迁移顺序）

```
                      ┌────────────────┐
                      │ platform-tools │ ← 依赖几乎所有模块
                      └────────┬───────┘
                    ┌──────────┴────────┐
              ┌─────▼─────┐      ┌──────▼──────┐
              │ assistant │      │  dashboard  │
              └─────┬─────┘      └─────────────┘
                    │
   ┌────────────────▼────────────────┐
   │             agent               │
   └───┬────────┬────────┬───────┬───┘
       │        │        │       │
  ┌────▼───┐ ┌──▼───┐ ┌──▼──┐ ┌──▼──┐
  │   ai   │ │ rag  │ │skill│ │ mcp │
  └────┬───┘ └──┬───┘ └──┬──┘ └──┬──┘
       │        │        │       │
   ┌───▼────────▼────────▼───────▼───┐
   │           workflows             │
   └───────────────┬─────────────────┘
                   │
   ┌───────────────▼──────────────────┐
   │  auth / workspaces / friendship  │ ← 权限与租户，全模块依赖
   └───────────────┬──────────────────┘
                   │
   ┌───────────────▼──────────────────┐
   │       common / db / redis        │
   └──────────────────────────────────┘
```

**迁移铁律：自下而上。** 不要为了"先让某个页面能用"而临时写一套业务逻辑，后面再推翻。

### 1.4 `[本项目事实]` BullMQ 完整盘点（阶段 16 的输入）

审阅意见提醒「不要假设换 asynq 后行为一致」——完全正确。以下是逐个读源码得到的真实配置：

| 队列名 | 任务名 | attempts | backoff | removeOnComplete / Fail | 特殊行为 |
| --- | --- | --- | --- | --- | --- |
| `document-processing` | `process-document` | 3 | exponential 3000ms | 100 / 500 | 上传后自动入队 |
| `knowledge-reembed` | `re-embed` | 2 | exponential 5000ms | 50 / 100 | 支持 `retryFailedOnly` 只重试失败项 |
| `workflow-execution` | `execute-workflow` | **1（不重试）** | 无 | 100 / 500 | 引擎自身有节点级重试，队列层不重试 |
| `chat-file-processing` | `parse-attachment` | 2 | exponential 2000ms | 100 / 200 | **Redis 不可用时降级为进程内解析**（`CHAT_FILE_USE_QUEUE !== 'false'`，入队超时 1500ms 即降级） |

四个必须照搬的语义：

1. **workflow-execution 不重试**（`attempts: 1`）——重试会重复扣费、重复副作用，重试责任在引擎的节点级
2. **chat-file 的降级路径**——Redis 挂了聊天附件仍要能用，这是可用性设计，不是偶然
3. **reembed 的 `retryFailedOnly`**——只重试失败 chunk，不是全量重跑
4. **`removeOnComplete` / `removeOnFail` 不同**——影响 Redis 内存与排障窗口，映射到 asynq 的 `Retention`

---

## 2. 六条核心策略

### 2.1 契约不动，数据库可以重来

「独立新库」不等于可以改接口。前端保持不变，**147 个接口的响应必须格式对得上**（字段名、类型、层级、状态码、错误结构，口径见 §0.8）。内部怎么实现不管。

数据库可重新设计，但**先看清哪些已经是好的**——v4 在这里说错过一次：

| 原实现 | 新库 | 收益 | 说明 |
| --- | --- | --- | --- |
| 知识库：`pgvector` + 每版本一张物理表 | **照搬，不要重设计** | 无（已经是对的） | `KnowledgeBaseEmbeddingVersion.vectorTable` + `vector(dimensions)`，支持换模型换维度 |
| 遗留 `DocumentChunk.embedding vector(768)` + `dc_embedding_ivf` | **删掉** | 去掉双写与索引维护负担 | 这是真红利，见 §13.5 |
| 记忆：`Memory.embedding Float[]` + 应用层余弦 | **保持不动** | 无（有意设计） | 几十~几千条，改 pgvector 反而更差 |
| 枚举用 String 手写校验 | PostgreSQL 原生 enum | 数据库层强约束 | 0 个 enum → 全部新建 |
| 27 个 migration 累积的冗余 | 重新建表 | 去掉历史包袱 | 需 ETL 保证无损 |
| 部分查询缺索引 | 补齐外键与索引 | 查询性能 | 阶段 4 用 EXPLAIN 验证 |

**一句话**：新库红利在"去掉遗留补丁"，不在"引入 pgvector"——pgvector 知识库早就用了。

### 2.2 Walking Skeleton 先行

纯水平分层的风险是到阶段 7 才发现模型映射错了，返工面覆盖全部。阶段 2 末尾强制打通：

```
注册 → 登录 → JWT → 建 Workspace → 建 Workflow
  → 触发执行（假执行器）→ SSE 推 3 帧 → 前端看到结果
  → 单元测试 + API 测试各一个 → 前端页面真的能用
```

闭环里必须含测试，否则验证的只是"能跑"，不是"是对的"。

### 2.3 混合分工的边界

**必须自己手写**（「学 Go」的全部意义）：

- 中间件链：requestID / logger / recovery / CORS / auth
- 统一错误处理与错误码映射
- pgx 事务封装、连接池参数、context 超时传播
- Workflow Engine：拓扑排序、并发度控制、context 取消、节点重试
- SSE 流式转发：帧格式、心跳、断线、背压
- Agent Loop：工具调用循环、终止条件、预算控制
- asynq worker：重试语义、幂等、超时、死信
- **所有并发相关代码**

**AI 生成后你审查**：DTO / CRUD handler / sqlc 查询 / ETL 脚本 / 测试脚手架 / Dockerfile / Makefile。

**规则**：AI 生成的每一段代码，你必须能讲清每个分支为什么这么写。讲不清 → 重写。

### 2.4 风险前置：三个 spike 必须在阶段 0 出结论

| Spike | 验证什么 | 通过标准 | 不通过则 |
| --- | --- | --- | --- |
| 文档解析 | PDF / DOCX / XLSX 提取文本与结构，质量够不够喂 RAG | 3 个真实文件提取结果与 Node 版肉眼可比 | 调外部工具（poppler/tika）或独立 Node 微服务 |
| Edge TTS | WebSocket 握手 + 分帧能否复现 `msedge-tts` 输出 | 输出音频前端能播、音色一致 | 换第三方 TTS，抽象成 Provider |
| SSE 帧 | 抓真实帧，确认事件名、data 结构、心跳间隔 | 能写出 Go 侧帧格式常量表 | 前端必须改，需提前确认 |

**时间盒规则**：每个 spike 限 1 天，但**「1 天」限制的是投入，不是结论**。一天做不完不算失败——允许三种结论：

| 结论 | 后续动作 |
| --- | --- |
| 可行 | 直接进阶段 0 剩余任务 |
| 可行但有前提（如"需要内置 poppler"） | 把前提写进风险登记表，继续 |
| 不可行 / 代价过高 | 立即定降级方案，**不要拖到阶段 15 才发现** |

**禁止**为了"让 spike 通过"而强行判定可行——spike 的价值是暴露问题，不是给自己发通行证。

### 2.5 goose + sqlc，禁用 AutoMigrate

本项目已踩过坑：`prisma migrate dev` 会删掉 IVFFlat 索引。GORM `AutoMigrate` 同样只增不减、不管理索引、不改类型，**生产绝对不能用**。

- 迁移用 **goose**（纯 SQL）
- 查询用 **sqlc**（SQL 生成类型安全代码，SQL 可见可测）
- Prisma schema 只作**建模参照**

**关于 down 迁移（重要）**：

| 环境 | up | down |
| --- | --- | --- |
| 开发 / 测试 | 必写 | 必写，保证本地可重置 |
| **生产** | 必写 | **写了也不当作数据恢复手段** |

原因：`down` 只能撤销结构变更，**撤不回已删除的数据**。生产变更的正确姿势是**向前修复（forward fix）**：

- 删列前先确认无代码引用 → 再分两次发（先停用、再删）
- 改类型前先加新列、双写、回填、切读、再删旧列
- 出问题时写一个新的 `up` 迁移来修，而不是回滚

**回滚预案 ≠ down 迁移。** 真正的回滚是"切回旧后端 + 旧库"（§2.6），不是"在生产跑 down"。

### 2.6 迁移策略：独立新库下的替代方案

Strangler Pattern（按路由灰度）与「独立新库」互斥：两套库数据不同步时，同一用户按路由打到两个后端会看到两套数据。

| 方案 | 做法 | 优点 | 缺点 |
| --- | --- | --- | --- |
| **A（推荐）** | 旧库为主；ETL 定时把数据转换同步到新库（只读）；Go 侧用真实数据做前端联调；切换日停写 → 全量追平 → 转写 | 能在**真实数据**下验证；可回滚 | 需维护 ETL，切换有分钟级停机 |
| B | 完全独立开发，用 fixture 造数 | 简单 | 真实边界测不到（数据量、脏数据、关联深度） |
| C | 改回同库并行 + 路由灰度 | 真正渐进 | 放弃新库红利（pgvector、enum） |

**选 A 的关键洞察**：ETL 写一次，两处复用——既是开发期的数据同步管道，又是阶段 17 的最终迁移脚本。

```
┌──────────┐   ETL（转换 + 增量同步）   ┌──────────┐
│  旧库 PG │ ─────────────────────────→ │  新库 PG │
│ (主，可写)│                            │ (只读)   │
└────┬─────┘                            └────┬─────┘
     │                                       │
     ▼                                       ▼
┌──────────┐                            ┌──────────┐
│ NestJS   │                            │   Go     │
│ (取响应样本)│                            │ (被测)   │
└──────────┘                            └──────────┘
              ↑ 前端不变，页面同时能连两边
```

**验证方式**：不跑双跑 diff。旧后端只做两件事——① 提供真实响应样本（写 DTO 时对照）② 在切换前作为"前端仍可用"的参照。真正的验收是 **Go 侧接口测试 + 前端页面走查**。

**切换日流程（必须演练一次）**：

```
T-0   旧后端只读（写接口 503 或排队）
T+1   最后一次 ETL，比对行数与校验和
T+2   新后端切流量，观察 30 分钟
T+3   异常则切回
T+7   旧库转只读归档
```

**回滚的真相：切换后新库产生的数据，回不去旧库。**

这是 v4 没讲清的一点。切换后只要新库接受了写入，旧库就落后了，而 ETL 是**单向**的（旧→新）。所以"回滚"分两种，必须提前说清楚：

| 时间点 | 回滚方式 | 数据代价 |
| --- | --- | --- |
| T+2 之前（新库未接受写） | 直接切回旧后端 | **无损** |
| T+2 之后（新库已接受写） | 切回旧后端 + 人工补录 T+2 之后的写入 | **有损**，需业务方确认可接受 |

因此有两条硬要求：

1. **T+2 的观察窗口内，尽量引导用户只读**（发公告"系统升级中，暂不新建"），把有损窗口压到最小
2. **要么建反向 ETL（新→旧），要么明确接受有损回滚**——不要假装"可无损回滚"。反向 ETL 成本不低（要处理新库独有字段的丢弃），一般选"接受有损 + 缩短窗口"

---

## 3. 架构基线（设计宪法，阶段 3 落地）

### 3.1 分层与依赖方向

```
handler (HTTP 层)   只做：解析请求、调 service、序列化、错误映射
   ▼
service (业务层)    只做：业务规则、事务边界、跨模块编排
   ▼
repo (数据访问层)   只做：SQL 执行、行→领域对象转换
   ▼
db (sqlc / pgx)
```

依赖只能向下。service 不能 import `net/http`，handler 不能 import `pgx`。

### 3.2 依赖注入：手写装配

不用 wire（生成代码难读）。`cmd/api/main.go` 里显式 new：

```go
cfg := config.MustLoad()
log := logger.New(cfg.Log)
pool := database.MustPostgres(ctx, cfg.DB)
rdb := redisx.MustConnect(ctx, cfg.Redis)

userRepo := user.NewRepo(pool)
userSvc := user.NewService(userRepo, log)
userH := user.NewHandler(userSvc)
```

规则：构造函数注入；不用包级全局变量（logger 例外）；依赖超 5 个说明职责太多；禁止 `init()` 里做 IO。

### 3.3 接口定义位置（Go 惯例，与 Java 相反）

**在消费方定义，不在实现方定义。**

```go
// internal/modules/workflow/service.go  ← 定义在需要它的地方
type Repo interface {
    Get(ctx context.Context, id string) (*Workflow, error)
    Save(ctx context.Context, w *Workflow) error
}

// internal/modules/workflow/repository.go  ← 不声明"我实现了谁"
type RepoImpl struct{ q *db.Queries }
```

**不要为每个 struct 都建接口。** 只有三种情况需要：① 要 mock 单测 ② 多实现（多 Provider）③ 跨模块解耦。

反面教材：`repository/interface.go` 里放 20 个单实现接口——Java 思维，只增加阅读成本。

### 3.4 DTO / 领域模型 / 数据库行 三层分离

| 层 | 类型 | 谁用 | 特征 |
| --- | --- | --- | --- |
| DTO | `dto.CreateWorkflowReq` | handler | 带 `validate` tag，字段对齐前端 |
| 领域模型 | `workflow.Workflow` | service | 业务语义，不含 json/db tag |
| 数据库行 | `db.Workflow` | repo | sqlc 生成，字段对齐表 |

务实折中：**模块内允许直接用 sqlc 类型**，**跨模块传递必须用领域模型**。否则改表结构会波及全项目。

### 3.5 事务边界：在 service 层

```go
func (s *Service) Register(ctx context.Context, req dto.RegisterReq) (*User, error) {
    var out *User
    err := s.tx.WithTx(ctx, func(q *db.Queries) error {
        u, err := q.CreateUser(ctx, ...)
        if err != nil { return err }
        _, err = q.CreateWorkspace(ctx, ...)   // 同一事务
        out = toDomain(u)
        return err
    })
    return out, err
}
```

repo 自己不 begin/commit，只接收已绑定 tx 的 `*db.Queries`。否则跨 repo 事务无法组合。

### 3.6 模块边界

| 规则 | 说明 |
| --- | --- |
| 模块间只通过 service 公开方法调用 | 禁止 import 别人的 repo |
| 禁止循环依赖 | 出现即设计错误，用接口反转或事件解耦 |
| 共享类型放 `internal/shared` | 只放纯数据与纯函数 |
| 每模块一个 `routes.go` | 路由注册集中，main.go 只调装配函数 |

### 3.7 生命周期

**启动**：`config → logger → postgres → (migrate) → redis → 外部 client → repo → service → handler → router → http.Server`

**关闭（严格反向）**：`http.Server.Shutdown(30s) → asynq.Shutdown → 外部 client → redis → postgres → logger.Sync`

先停接收新请求，再断依赖。反过来会出现"请求还在处理但数据库已关闭"。

---

## 4. 四引擎边界（阶段 8/10/11 的设计前提）

审阅意见第 2 条提醒「Workflow Engine 与 Agent Runtime 必须分开设计」。这四者容易混成一个"执行引擎"，必须一开始就分清：

| | Workflow Engine | Agent Runtime | Skill | MCP |
| --- | --- | --- | --- | --- |
| **驱动方式** | 确定性（图结构决定顺序） | 模型驱动（LLM 决定下一步） | 被调用（不主动决策） | 被调用（协议适配层） |
| **执行单位** | 节点（Node） | 轮次（Turn） | 能力（Capability） | 工具（Tool） |
| **终止条件** | 图走完 / 节点失败 / 取消 | 模型不再调工具 / 达最大轮数 / 预算耗尽 | 调用方决定 | 调用方决定 |
| **状态** | Run + NodeRun（可重放） | Session + Message + Trail | 无状态 | 连接状态（session） |
| **失败语义** | 节点级重试 → 下游阻断 | 工具失败回灌给模型继续 | 返回错误给调用方 | 传输失败 / 协议错误 |
| **本项目位置** | 阶段 8 | 阶段 10 | 阶段 11 | 阶段 11 |

**允许的调用关系**：

- Agent 可以调 Workflow（作为一个工具）、调 Skill、调 MCP 工具
- Workflow 的 `llm` 节点调 AI Provider，`rag` 节点调 Knowledge 检索
- **Workflow 不能调 Agent**（会形成不可预测的递归）
- **Skill / MCP 不感知上层是谁在调**

这条边界一旦破了，后期扩展会很痛苦：你会分不清"这个行为是图决定的还是模型决定的"，也就无法复现问题。

---

## 5. 三条贯穿轨道

测试、安全、可观测性不是阶段，是贯穿全程的三条轨道。

### T1 测试体系

| 层 | 工具 | 覆盖对象 | 起始阶段 |
| --- | --- | --- | --- |
| 单元 | `testing` | 权限函数、节点执行器、Agent Loop、切分算法 | 3 |
| 集成 | `testcontainers-go` | repo、事务、pgvector 检索、队列 | 4 |
| API | `httptest` | 147 个接口的**响应格式与错误分支** | 5 |
| 并发 | `-race` + goroutine 计数 | 引擎调度、worker、SSE | 8 |
| E2E | 脚本驱动 | 工作流全链路、RAG、Agent 对话 | 9 |

#### 核心机制：响应格式对齐（不跑双跑 diff）

前端一行不改，所以「响应格式对不对」是硬约束。但**验证它不需要一个对照框架**——用三样东西就够：

| 手段 | 做法 | 成本 |
| --- | --- | --- |
| 响应样本 | 开模块前 curl 一次旧接口，把真实响应存进 `testdata/samples/<module>/<case>.json`，写 DTO 时对照 | 每模块 10 分钟 |
| 接口测试 | Go 侧 `httptest` 断言字段集合、类型、状态码、错误 body 形状 | 每条 15 分钟 |
| 前端走查 | 真实页面点一遍主流程 | 每阶段半天 |

**每条接口至少三个样本**：成功、未认证（401）、业务异常（403/404/400 任选其一）。只做 200 的后果是错误结构对不上，前端 toast 全乱。

**必须对上的**：HTTP 状态码、JSON 字段名/类型/层级、错误 body 结构与文案、SSE 事件名与顺序。
**不必对上的**：记录 id 的具体值、时间戳、JWT 字符串、分页 total。

**不做的事**（明确划掉）：同一请求打两个后端、归一化后字段级 diff、DB checksum 全表比对。这些是「要求实现一致」时才需要的；目标是业务能力继承，它们只会拖慢进度。

**唯一保留的纪律**：涉及外部副作用的测试（LLM 调用、发邮件、第三方写入、生产存储）一律 mock，不能因为"只跑一次"就真打。

### T2 安全与隔离

| 类别 | 要点 | 阶段 |
| --- | --- | --- |
| SQL 注入 | 参数化查询。sqlc 天然满足，但 **9 处 `queryRaw` 要逐个审** | 4 |
| JWT | 算法固定（禁 `none`）、密钥 ≥32、过期与刷新、登出方案 | 5 |
| 密码 | bcrypt cost 对齐；不自己实现加密 | 5 |
| API Key | **哈希存储**，只显示一次 | 5 |
| 数据隔离 | 每条查询强制 `workspace_id`；sqlc 里设为必填参数 | 5 |
| 权限边界 | 校验下沉 service，写成 `assertOwns*` 函数族 | 5 |
| 文件上传 | 类型白名单 + 大小限制 + **魔数校验** | 15 |
| 对象存储 | 私有空间 + 签名 URL + 过期 | 15 |
| SSRF | 解析后校验**全部** IP、**用已校验 IP 建连**（防 DNS Rebinding）、禁跟随重定向、禁内网段 | 2（建）、8、11 |
| 限流 | 原项目**无**，需新增：登录、AI、工具调用 | 5 起 |
| 资源限制 | 单请求超时、单任务超时、并发度上限 | 8、16 |
| 审计 | 工具参数脱敏（子串正则，不能只匹配字段名） | 13 |

#### `[本项目事实]` 关于沙箱

本项目**没有 Code 节点**。真正的三类外部执行风险：

| 风险 | 位置 | 对策 |
| --- | --- | --- |
| http 节点打内网 | `workflows/engine/http.executor.ts` + `ssrf-check.service.ts` | 统一到新 SSRF 模块（见下方 DNS Rebinding） |
| MCP stdio 起子进程 | `mcp/transports/stdio.transport.ts` | 沿用现有白名单 `MCP_STDIO_ALLOWED_COMMANDS`；加进程组隔离、超时 kill、禁 shell 解释 |
| Agent 工具越权 | `platform-tools/*` | userId 只来自 JWT、workspaceId 二次校验 |

#### SSRF：只做"DNS 解析后校验 IP"还不够（DNS Rebinding）

v4 只写了"DNS 解析后校验 IP、禁跟随重定向、禁内网段"。这挡不住**校验与连接之间的重新解析**：

```
1. 首次 DNS 查询 example.com → 公网 IP（校验通过）
2. 校验通过
3. http.Client 建连时再次解析 example.com
4. 第二次返回 127.0.0.1 / 169.254.169.254
5. 请求打到内网
```

**正确做法：校验和连接必须用同一个 IP。**

| 措施 | 做法 |
| --- | --- |
| 自定义 `DialContext` | 解析一次 → 校验 → **直接 dial 已校验的 IP**，不让 transport 再解析 |
| 校验全部解析结果 | 一个域名可能返回多个 A/AAAA 记录，**每一个都要校验**，不能只查第一个 |
| 覆盖三种地址形态 | IPv4、IPv6、**IPv4-mapped IPv6**（`::ffff:127.0.0.1` 常被漏） |
| 重定向 | 默认禁止；若必须允许，**每一跳都重新走完整校验**（不能只校验第一跳） |
| 代理绕过 | 忽略用户传入的 `HTTP_PROXY` / `ALL_PROXY` 等环境变量，或对代理地址同样校验 |
| 端口限制 | 只允许 80/443（或按业务白名单），禁 22/6379/5432 等 |
| 内网段 | 10/8、172.16/12、192.168/16、127/8、169.254/16、::1、fc00::/7、fe80::/10 |

```go
// 核心思路：解析 → 校验 → 用校验过的 IP 建连
dialer := &net.Dialer{}
transport := &http.Transport{
    DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
        host, port, _ := net.SplitHostPort(addr)
        ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
        if err != nil { return nil, err }
        for _, ip := range ips {          // 全部校验
            if isBlocked(ip.IP) {
                return nil, ErrBlockedTarget
            }
        }
        return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
    },
    CheckRedirect: func(req *http.Request, via []*http.Request) error {
        return http.ErrUseLastResponse   // 不跟随，或每跳重新校验
    },
}

var isBlocked = func(ip net.IP) bool { /* v4/v6/mapped 全覆盖 */ }
```

**这条属于安全基础设施，不是阶段 11 的普通功能**：应在阶段 2 随中间件一起建 `internal/shared/netguard`，阶段 8（http 节点）与阶段 11（MCP）都复用它。写一次，两处用，顺带统一原项目的两套实现。

若未来加 Code 节点：独立进程 + cgroup/Job Object 限制 + 无网络 + 超时 kill，绝不在后端进程内 `eval`。

### T3 性能与可观测性

| Profile | 回答什么问题 | 何时用 |
| --- | --- | --- |
| CPU | 哪里在烧 CPU | 接口慢但 DB 不慢 |
| Heap | 内存为什么涨 | 长跑后 OOM |
| **Goroutine** | **是不是泄漏了** | **goroutine 数持续涨（第一信号）** |
| Mutex | 锁竞争在哪 | 并发上不去 |
| Block | 谁在阻塞 | 请求莫名卡住 |

| 能力 | 阶段 |
| --- | --- |
| requestID 贯穿（日志 / 下游 / 队列） | 2 |
| 结构化日志 + 脱敏 | 2 |
| 慢查询日志 + EXPLAIN | 4 |
| goroutine 数量指标 | 8 |
| pprof 端点（仅内网） | 8 |
| 队列深度 / 任务耗时 / 失败率 | 16 |
| Prometheus 指标 | 17 |

排查路径示例：

```
"工作流跑得很慢"
  → 队列深度：积压？→ 队列问题
  → goroutine 数：暴涨？→ 泄漏
  → 节点耗时日志：哪个节点慢？
  → DB 慢查询：RAG 检索慢？
  → AI 上游延迟：模型慢？
```

---

## 6. 目录结构

合并「按模块分层」与「按基础设施分层」两种思路：

```
lumbi-go/
├── cmd/
│   ├── api/main.go              # HTTP 服务入口：装配 + 启动 + 优雅关闭
│   └── worker/main.go           # 异步 worker 入口（可与 api 同进程，先用分开）
├── internal/
│   ├── modules/                 # 业务模块，一个目录一个模块
│   │   ├── auth/
│   │   │   ├── handler.go       # HTTP 层
│   │   │   ├── service.go       # 业务层（含 Repo 接口定义）
│   │   │   ├── repository.go    # 数据访问层（实现上面定义的接口）
│   │   │   ├── model.go         # 领域模型
│   │   │   ├── dto.go           # 请求/响应结构 + validate tag
│   │   │   └── routes.go        # 路由注册 + 装配函数 New(...)
│   │   ├── user/
│   │   ├── workspace/
│   │   ├── workflow/
│   │   ├── knowledge/
│   │   ├── agent/
│   │   ├── mcp/
│   │   └── ...
│   ├── infrastructure/          # 技术能力，不含业务
│   │   ├── database/            # pgx pool、WithTx、sqlc 生成代码
│   │   ├── redis/
│   │   ├── logger/              # slog 封装
│   │   ├── storage/             # 七牛
│   │   ├── llm/                 # AI Provider 实现
│   │   ├── queue/               # asynq client/server
│   │   └── docparse/            # PDF/DOCX/XLSX 解析（spike 结论落地）
│   ├── shared/                  # 跨模块共享：错误、分页、校验、中间件
│   │   ├── apperr/
│   │   ├── middleware/
│   │   └── pagination/
│   └── platform/                # 生命周期装配（config → 资源 → 模块）
├── db/
│   ├── migrations/              # goose SQL
│   └── queries/                 # sqlc 查询（.sql）
├── testdata/
│   └── samples/                 # 旧接口真实响应样本（写 DTO 时对照，阶段 0 抓）
├── api/openapi.yaml             # 契约源头（自己写的，不是从旧系统导的）
├── e2e/
├── Makefile
├── docker-compose.yml
└── sqlc.yaml
```

两条说明：

- **不用 `internal/pkg`**：`pkg` 在 Go 社区语义模糊（有的指可对外复用，有的指杂项），`shared` 表达更准
- **不必每个模块都建全 6 个文件**：只有一个实体的模块可以合并 `model.go` 与 `dto.go`；但 `handler/service/repository` 三层不要省，省了就回到"业务逻辑散在 handler"的老路

---

## 7. 技术选型

| 功能 | 选型 | 为什么不是 X |
| --- | --- | --- |
| HTTP 路由 | **chi v5** | 直接操作 `http.ResponseWriter`/`*http.Request`，学的是真 Go。见 §7.1 |
| 数据库驱动 | **pgx v5**（原生） | 支持 COPY、批量、自定义类型、pgvector 映射 |
| 查询层 | **sqlc** | 见 §7.2 |
| 迁移 | **goose** | 见 §2.5 |
| 向量 | **pgvector + pgvector-go** | 独立新库最大红利 |
| Redis | **go-redis v9** | 事实标准 |
| 队列 | **asynq** | 同为 Redis 语义，心智最接近 BullMQ。映射见 §1.4 |
| 配置 | **env + caarlos0/env** | 结构体映射、类型安全。Viper 有全局状态，测试难 |
| 日志 | **log/slog** | Go 1.21+ 内置，JSON handler 直接接采集 |
| 参数校验 | **go-playground/validator v10** | 见 §7.3 |
| JWT | **golang-jwt/jwt v5** | 事实标准 |
| 密码 | **x/crypto/bcrypt** | cost 必须与原项目一致 |
| API 契约 | **openapi.yaml + oapi-codegen** | 契约先行，生成 stub。swaggo 已不活跃 |
| 测试 | **testing + httptest + testcontainers-go** | 真 Postgres/Redis 跑集成测试 |
| 限流 | **chi/httprate 或 Redis 令牌桶** | 原项目无，新增能力 |
| 可观测 | **pprof + Prometheus（后期）** | 见 T3 |
| Excel | **excelize v2** | 生态最成熟 |
| DOCX 生成 | **unioffice**（商业）或模板法 | 原用 `docx` npm，Go 无免费对等物 |
| PDF 生成 | **maroto** 或 gofpdf | 排版复杂时 maroto 省事 |
| PDF 解析 | **pdfcpu** + 必要时 poppler | 纯 Go 质量弱，属 spike 项 |
| 对象存储 | **qiniu/go-sdk v7** | 官方维护 |
| MCP Client | **mark3labs/mcp-go** 或自写 | 需支持 stdio / sse / streamable-http |

### 7.1 回应：Gin 还是 chi

**你的目标是学 Go，不是学 Gin。**

| | Gin | chi |
| --- | --- | --- |
| Handler 签名 | `func(c *gin.Context)` | `func(w http.ResponseWriter, r *http.Request)` |
| 学到的是 | Gin 的 API | **net/http 标准接口**（所有框架的底座） |
| 中间件 | Gin 专用类型 | `func(http.Handler) http.Handler` |
| 换框架成本 | 重写 handler | 只换路由 |
| SSE/流式 | 需 `c.Stream` | 直接 `w.(http.Flusher).Flush()` |
| AI 生成质量 | 高 | 中 |

结论：选 chi。若更看重 AI 生成质量选 Gin 也可，但**必须额外理解 `http.Handler` 接口本身**，否则学的是 Gin 不是 Go。

### 7.2 回应：GORM 还是 sqlc/pgx

审阅建议"简单 CRUD 用 GORM，复杂查询用原生 SQL"——分层思路正确，落地方式建议换：

| 需求 | 审阅方案 | v4 方案 |
| --- | --- | --- |
| 简单 CRUD | GORM | sqlc（同样类型安全，SQL 可见） |
| 复杂 JOIN / 聚合 | 手写 SQL | sqlc（同一套工具，不用切换心智） |
| 向量查询 | 原生 SQL | sqlc + pgvector-go |
| 迁移 | 独立工具 | goose |

**为什么不用 GORM + 原生 SQL 双轨**：

1. 双轨 = 两套错误处理、两套事务传递。40 个数组字段 / 16 个 JSON 字段下很容易出现"GORM 能跑、原生 SQL 类型不对"
2. GORM 不是 Prisma 等价替代：关联查询、事务嵌套、JSONB、默认值、软删除、零值更新六个坑要逐个验证
3. 9 处 `queryRaw` 说明原作者已遇到 ORM 表达不了的查询，换 Go 后只会更多
4. sqlc 的 `queries/*.sql` 可读、可 review、可 EXPLAIN，**对学数据库最有利**

若坚持 GORM：架构不变，但 JOIN / 聚合 / JSONB 操作符 / `vector` 距离一律写原生 SQL 走 `db.Raw()`。

### 7.3 校验行为差异（易漏）

原 `main.ts`：`ValidationPipe({ whitelist: true, transform: true })`，全局前缀 `/api`。

| 行为 | NestJS | Go 侧注意 |
| --- | --- | --- |
| 未知字段 | `whitelist` **静默丢弃** | `encoding/json` 默认也忽略，**行为天然一致**。切勿开 `DisallowUnknownFields`，会从"忽略"变"报错" |
| 类型转换 | `transform: true` 隐式转 | Go 无隐式转换，query 需显式 `strconv`，**逐接口确认前端是否依赖** |
| 路由前缀 | `setGlobalPrefix('api')` | chi 用 `r.Route("/api", ...)` |
| 成功响应 | **裸数据，无包装** | 见 §7.4 |
| 错误响应 | `{statusCode, error, message, path, timestamp}` | 逐字段复刻 |

### 7.4 统一响应格式（v1 此处写错，已修正）

v1 写的是 `{code, message, data}`，**与实际不符**：

- 后端**没有** success 拦截器（`main.ts` 只注册 `AllExceptionsFilter`）
- 前端 `src/utils/request.ts` 直接用 axios，全库**无一处**解 `res.code`

**成功响应 = 裸 JSON。** 包壳会让 147 个接口在前端全部解析失败。

错误响应复刻 `src/common/filters/all-exceptions.filter.ts`：

```json
{
  "statusCode": 400,
  "error": "Bad Request",
  "message": "邮箱已被注册",
  "path": "/api/auth/register",
  "timestamp": "2026-10-09T08:00:00.000Z"
}
```

两个细节：① 校验错误 `message` 是**数组 join 成中文分号**（`"a；b"`），不是数组 ② 未知异常统一返回「服务器内部错误，请稍后重试或联系管理员」，不泄露堆栈。

---

## 8. 阶段地图

**18 个阶段 + 3 条贯穿轨道。**

| 里程碑 | 阶段 | 主题 | 覆盖模块 | 累计行数 | 参考工期 |
| --- | --- | --- | --- | --- | --- |
| M0 准备 | 0 | 响应样本、三个 spike、新库设计 | — | — | 2–3 天 |
| M1 底座 | 1 | Go 最小可用语法集 | — | — | 1.5–2 周 |
| M1 底座 | 2 | 骨架 + Walking Skeleton | common | 0.3k | 2 周 |
| M1 底座 | 3 | Go 后端架构设计 | — | 0.3k | 1.5 周 |
| M1 底座 | 4 | 数据库与数据访问 | — | 0.3k | 2 周 |
| M2 业务主干 | 5 | Auth / User / 权限 / Workspace / Friends | auth, workspaces, friendship | 1.0k | 2 周 |
| M2 业务主干 | 6 | LLM 配置 + AI Provider + Chat/SSE | llm-config, ai | 2.6k | 2.5 周 |
| M2 业务主干 | 7 | Workflow 管理 | workflows（管理） | 4.1k | 2 周 |
| M3 核心引擎 | 8 | Workflow Engine | workflows（引擎） | 5.1k | 3 周 |
| M3 核心引擎 | 9 | Knowledge / RAG | knowledge | 7.5k | 2.5 周 |
| M4 智能体 | 10 | Agent Runtime | agent | 10.6k | 3 周 |
| M4 智能体 | 11 | Skill / MCP | skill, mcp | 14.8k | 2.5 周 |
| M4 智能体 | 12 | 人格与记忆 | persona, memory | 16.8k | 1.5 周 |
| M5 平台与外围 | 13 | 平台助理 / 平台工具 / Dashboard | assistant, platform-tools, dashboard | 23.8k | 3 周 |
| M5 平台与外围 | 14 | UI Control 桥接 | platform-tools（UI） | 24.3k | 2 周 |
| M5 平台与外围 | 15 | 文件栈 | files, chat-files, storage, tts, web-search, desktop-pet | 30.1k | 3 周 |
| M5 平台与外围 | 16 | 异步任务 / 队列 | queues | 30.6k | 1.5 周 |
| M6 交付 | 17 | 数据迁移 / 部署 / 监控 / 验收 | — | 32.6k | 2 周 |

### 8.1 时间估算

| 强度 | 工期 | 说明 |
| --- | --- | --- |
| 每天 2–3h | **8–9 个月** | 含架构、数据库、三条贯穿轨道 |
| 每天 4–5h | **5–6 个月** | 适合有整块时间 |

不可压缩：阶段 8（引擎）、11（MCP）、13（平台工具），各约 3 周。

> 时间不是硬指标，7 维验收才是。

---

## 9. 阶段 0：响应样本与技术验证

**里程碑**：M0 ｜ **参考工期**：2–3 天 ｜ **不写业务代码**

### 0.1 需要学习什么

| 知识 | 标记 | 说明 |
| --- | --- | --- |
| curl / DevTools 抓真实响应 | `[必做]` | 把旧接口的响应原样存下来，写 DTO 时逐字段对照 |
| SSE 协议细节 | `[必做]` | 帧格式、`event:`/`data:`、心跳 |
| OpenAPI 3.1 | `[用到再学]` | 只给前端对接用，不必先写全 |
| Postgres `COPY` | `[必做]` | 大批量导出导入 |
| 数据建模（Prisma → SQL） | `[必做]` | 31 模型重设计 |

### 0.2 为什么学这些

- 前端一行不改，**响应字段长什么样只能从旧接口取**，不能靠读 DTO 猜（DTO 与序列化结果经常不一致，比如 `passwordHash` 会不会漏、日期是字符串还是毫秒数）
- 原项目只有 5 个测试，没有可复用的测试资产
- 独立新库意味着表结构要重画，Prisma 的 `Float[]` / String 枚举必须先想清楚新表达

### 0.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `src/main.ts` | 全局前缀、ValidationPipe 配置、过滤器注册 |
| `src/common/filters/all-exceptions.filter.ts` | 错误响应格式、脱敏规则 |
| `src/prisma/schema.prisma` | 31 模型、关系、字段类型 |
| `src/prisma/migrations/` | 27 个迁移的演进历史（看哪些是补丁） |
| `docs/vue3+nestJS/后端代码逻辑/` 12 篇 | 模块职责权威说明 |

### 0.4 Go 侧重写什么

**任务 A：响应样本采集**（本阶段最重要产出，但只是一堆 JSON 文件）

```
testdata/samples/
├── auth/          profile-200.json / me-401.json / register-409.json
├── workspaces/    list-200.json / detail-403.json
├── workflows/     detail-200.json / run-404.json
└── ...
```

做法：起旧后端 → 每个模块 curl 3 次（成功 / 未认证 / 业务异常）→ 响应原样落盘（**不要手改、不要格式化**）→ 写 Go DTO 时逐字段对照。

覆盖范围：**先做阶段 5 要用的 3 个模块**（auth / workspaces / workflows），其余模块在各自阶段开工前补。不要在这里一次性抓 147 条——那时你还不知道哪些字段有用。

为什么不做自动化对照：前端不改，页面能跑通 + 接口测试断言字段就足够；搭 diff 框架的投入远大于收益（见 §5 T1）。

**任务 B：三个 spike**（各限 1 天，超时就下结论）

| Spike | 通过标准 |
| --- | --- |
| 文档解析 | 3 个真实文件（PDF 带表格 / DOCX / XLSX）提取文本+表格，与 Node 版肉眼可比 |
| Edge TTS | 复现握手与分帧，输出音频前端能播，音色一致 |
| SSE 帧 | 抽出 agent 与 workflow 的帧序列，写出 Go 侧帧格式常量表 |

**任务 C：新库设计** — 31 模型 → `migrations/0001_init.sql`；`Json`→`jsonb`、数组→真数组或关联表、String 枚举→原生 enum、**向量按 §4.4 E 的版本化方案（每版本一张物理表）**；补齐缺失外键与索引。

**任务 D：ETL 最小版** — 4 张表（User / Workspace / WorkspaceMember / Workflow）导出→转换→导入。为什么是 4 张而不是 3 张：`WorkspaceMember` 是权限判断的唯一来源（阶段 5 的 403 越权用例全靠它），少了它就没有真实的多用户数据可用。先做最小版的原因：阶段 5 起就要真实数据，ETL 晚做就只能用假数据。

**任务 E：ETL 增量计划（必须随阶段推进，不能堆到阶段 17）**

v4 只说"阶段 0 做最小版、阶段 17 补全"，中间空着——这会让字段转换和关联问题**拖到最后才暴露**。改为按模块递进：

| 阶段 | ETL 增量 |
| --- | --- |
| 0 | User、Workspace、WorkspaceMember、Workflow |
| 5 | Friendship、ApiKey、权限相关关联 |
| 6 | LlmModel、ModelCallLog |
| 7–8 | WorkflowVersion、WorkflowRun、NodeRun |
| 9 | KnowledgeBase、Document、DocumentChunk、EmbeddingVersion、ChunkEmbedding（**含向量物理表**） |
| 10 | Agent、ChatSession、ChatMessage（含 `trail`） |
| 11 | Skill、McpServer、McpTool |
| 12 | Persona、Memory（`Float[]` 原样保留） |
| 13 | PlatformAssistant、OperationLog、Dashboard 依赖的统计源 |
| 15 | File、ChatAttachment、Storage 元数据 |
| 16 | 队列相关的状态字段（未完成任务标记） |

**每加一批就立刻用前端跑一次对应页面**——这是 ETL 增量的意义：字段映射错了当场发现（页面缺字段/报错），而不是等到切换日。

**任务 F：凭据与密钥迁移（独立设计，不能混在普通字段里）**

`[本项目事实]` 原项目对 MCP 凭据、LLM API Key 做了**加密存储**（`src/common/crypto/`）。这类字段 ETL 时不能直接搬密文，必须设计：

| 问题 | 处理 |
| --- | --- |
| 旧密钥能否解密 | 先读 `common/crypto` 确认算法与密钥来源（env / 文件）；**在阶段 0 就试解一条真实密文**，解不开就立刻停 |
| 新密钥如何生成 | 新库独立密钥（不要复用旧的），存 env 或密钥管理服务；长度 ≥32 |
| 旧凭据如何重新加密 | ETL 转换阶段：旧密文 → 解密 → 用新密钥加密 → 写新库（**内存里不落盘**） |
| 加密失败如何处理 | 单条失败记 `status=NEEDS_REENCRYPT`，**不让整批失败**；输出失败清单人工重录 |
| 是否支持轮换 | 密文里带 `keyVersion` 前缀，支持新旧密钥并存解密 |

**验收不能只看"迁移成功"**：必须拿迁移后的凭据**实际连一次**（LLM 发一次 1 token 请求、MCP 建一次连接）。字段搬过去了但解不开，等于没迁。

| 手写 | AI 生成 |
| --- | --- |
| 样本采集脚本、凭据迁移的加解密流程、ETL 转换矩阵 | ETL 转换代码、DDL 初稿、样本文件整理 |

### 0.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 阶段 5 要用的 3 个模块（auth / workspaces / workflows）各有成功与错误样本 |
| 响应格式 | 样本文件原样保存，能逐字段读出类型（不靠猜） |
| 数据兼容性 | `0001_init.sql` 空库跑通；ETL 能迁 4 张表；**旧密文能解密并重新加密**（试解一条真实凭据） |
| 权限正确性 | 样本里含 401 与 403 两种 |
| 异常处理 | 样本里含 400/404/409 至少两种；外部调用一律 mock |
| 自动化测试 | 三个 spike 各有可运行的最小 Go 程序 |
| 前端验证 | 不涉及 |

**DoD**：跑通 = 样本目录建好且能读；讲清 = 三个 spike 的结论、最高风险模块、为什么"响应样本"比"自动 diff"更划算；测出 = 三个 spike 各有最小 Go 程序 + 旧凭据能解密密文验证通过。

---

## 10. 阶段 1：Go 最小可用语法集

**里程碑**：M1 ｜ **参考工期**：1.5–2 周（语法 3–5 天 + 并发 3–4 天 + 练习与独立验收 3–5 天）

### 1.1 需要学习什么

**`[必做]` 最小集（3–5 天）**

| 分组 | 内容 |
| --- | --- |
| 语法 | 变量、常量、基础类型、`if`/`switch`/`for`、函数、多返回值、匿名函数、闭包 |
| 数据 | Array、Slice、Map、Struct、Struct Tag、Pointer、嵌套 Struct |
| 抽象 | Interface（**重点：隐式实现**）、Method、组合优于继承 |
| 错误 | `error`、`errors.Is/As`、`fmt.Errorf("%w")`、哨兵错误 |
| 资源 | `defer`（**参数在 defer 时求值**）、`panic`/`recover` 边界 |
| 工程 | `go mod`、包组织、导出规则、`go fmt`、`go vet`、`go test` |

**`[必做]` 并发（3–4 天，本阶段真正重点）**

Goroutine、Channel（无缓冲/有缓冲/单向）、`select`、`context`（取消/超时/传值）、`sync.WaitGroup`、`sync.Mutex`、`sync.RWMutex`、`errgroup`、`sync.Once`。

**`[用到再学]`**：泛型（阶段 3 的 Repo 抽象）、反射（sqlc/validator 内部用）、`embed`（阶段 17 打包迁移）、pprof/benchmark（阶段 8）、cgo（不用）。

> **工期口径**：语法 3–5 天 + 并发 3–4 天 = 6–9 天纯学习，**不含练习、复习、独立验收**。加上 7 个练习（§1.5）和并发任务系统，实际需要 1.5–2 周。不压缩的理由：后面阶段 8（引擎调度）、6（SSE 转发）、16（worker）全是 goroutine 编排，这里欠账会在三个阶段同时爆。

### 1.2 为什么学这些

- 整个后端只有**一处真正的难点是语言级的**：并发。引擎调度、SSE 转发、worker 全是 goroutine 编排，这里不扎实后面每阶段都会翻车
- `error` 与 `interface` 是 Go 的表达方式，写错风格会导致代码"能跑但不像 Go"，后面 15 个模块都受影响
- 泛型/反射/pprof 现在学是浪费——本项目用到它们的地方很晚，且都是"读懂"而非"写出"

### 1.3 `[陷阱]` 必须提前知道（比语法更重要）

| 陷阱 | 说明 |
| --- | --- |
| Slice 共享底层数组 | `b := a[1:3]` 后改 `b[0]` 会改到 `a[1]`；`append` 超容量才重新分配 |
| nil interface ≠ nil pointer | 返回 `(*T)(nil)` 的 `error` 不等于 `nil`，`err != nil` 会成立 |
| map 并发写 | 直接 fatal（不是 race），必须加锁或 `sync.Map` |
| goroutine 泄漏 | 无缓冲 channel 没人收就永久阻塞；每个 goroutine 都要有退出路径 |
| `defer` 在循环里 | 累积到函数返回才执行，循环内要用函数包裹 |
| `time.After` 在循环里 | 每次新建 Timer，高频路径用 `NewTicker` 或 `NewTimer`+`Reset` |
| 闭包捕获循环变量 | Go 1.22 已修，读旧代码时要知道历史行为 |

### 1.4 对应原 NestJS 代码

无（纯语言基础）。但可以对照读 `src/workflows/engine/workflow.engine.ts` 的执行循环，感受"这个逻辑用 Go 会怎么写"。

### 1.5 Go 侧重写什么

| 练习 | 掌握点 |
| --- | --- |
| 用户 Struct + 集合 | Struct、Pointer、Slice、Map |
| Repository 接口 | Interface 隐式实现 |
| 错误包装链 | `%w`、`errors.Is` |
| 配置读取 | Package、Struct Tag |
| Worker Pool | Goroutine、Channel、WaitGroup |
| 可取消任务 | Context |
| 并发安全计数器 | Mutex |

**阶段验收项目**：并发任务模拟系统——10 个任务并发、最多 3 个同时运行、支持取消、错误处理、结果收集。

### 1.6 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 7 个练习全部完成 |
| 响应格式 | 不涉及 |
| 数据兼容性 | 不涉及 |
| 权限正确性 | 不涉及 |
| 异常处理 | 并发任务系统能正确处理单任务失败并继续其余任务 |
| 自动化测试 | `go test -race` 通过，无 data race |
| 前端验证 | 不涉及 |

**DoD**：跑通 = `go run ./cmd/exercise` 打印结果；讲清 = 能回答 6 问（为什么需要 Goroutine / Channel 与 Mutex 区别 / 为什么不能无限建 Goroutine / Context 如何取消 / 如何避免泄漏 / 如何保证并发安全）；测出 = `-race` 干净。

---

## 11. 阶段 2：骨架 + Walking Skeleton

**里程碑**：M1 ｜ **参考工期**：2 周 ｜ **对应重写**：AppModule、Config、Middleware、异常过滤器、Prisma 连接、Redis 连接

### 2.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| chi | `[必做]` | Router、Route Group、Middleware 链 |
| net/http | `[必做]` | Handler、ResponseWriter、状态码、`http.Flusher` |
| 中间件顺序 | `[必做]` | 洋葱模型、短路、`next` 语义 |
| 错误处理 | `[必做]` | 自定义 error → HTTP 状态码映射 |
| 配置 | `[必做]` | 环境变量、结构体绑定、必填校验 |
| 日志 | `[必做]` | `slog`、结构化字段、请求日志、脱敏 |
| pgx | `[必做]` | 连接池、`pool.Ping`、context 超时 |
| goose | `[必做]` | 迁移文件、up/down |
| sqlc | `[必做]` | `sqlc.yaml`、query 注解、生成 |
| go-redis | `[必做]` | 连接、Pipeline、TTL |
| CORS / Recovery | `[必做]` | 允许源、预检；panic → 500 且不泄露堆栈 |
| OpenAPI | `[用到再学]` | `oapi-codegen` 生成 stub |

### 2.2 为什么学这些

- 这是所有模块的底座。中间件顺序排错，会导致"日志里没有 requestID"或"panic 没被捕获"，而且**症状会出现在 15 个模块里**，很难定位
- 优雅关闭顺序错，会出现"请求还在处理但数据库已关闭"，表现为随机 500
- Walking Skeleton 是**唯一能在两周内验证整体设计的方式**：路由、错误格式、数据库、SSE、前端联调一次全验

### 2.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `src/main.ts` | 全局前缀 `/api`、ValidationPipe、全局过滤器 |
| `src/app.module.ts` | 24 个模块的装配关系 |
| `src/common/filters/all-exceptions.filter.ts` | 错误序列化、基础设施错误提示、堆栈脱敏 |
| `src/prisma/prisma.service.ts` | 连接生命周期、关闭钩子 |
| `src/common/crypto/` | 加解密工具（后续模块会用） |

### 2.4 Go 侧重写什么

**A. 工程骨架**（目录见 §6）

**B. 中间件链**（顺序固定）

```
RequestID → RealIP → Logger → Recoverer → CORS → Timeout → [Auth] → Handler
```

`[陷阱]` **`Timeout` 中间件不能套到 SSE 长连接上。**

v4 的链路里 `Timeout` 在全局，这会让聊天/工作流日志的 SSE 在超时时间一到就被切断，表现为"聊到一半突然断流"，且本地短对话测不出来。

正确做法：**按路由组分别设置超时策略**，不是一刀切。

| 路由类型 | 超时策略 |
| --- | --- |
| 普通 JSON 接口 | 请求级超时，如 30s（可配） |
| 文件上传 / 大响应 | 放宽到 300s，或只限"无数据流动"的空闲超时 |
| **SSE 长连接** | **不设总时长**，只设**心跳间隔 + 写超时**：`WriteTimeout` 要关掉或设很大，靠 `time.Ticker` 发 `: ping` 检测连接是否还活着 |
| 工作流同步执行 | 按节点超时总和 + 余量，不用全局值 |

实现上：`Timeout` 挂在 JSON 路由组上，SSE 路由组不挂；HTTP Server 的 `WriteTimeout` 设为 0（或很大），由 handler 自己控制。

另外 `[本项目事实]` 原 `main.ts` **没有设置任何全局 server timeout**，所以这不是"复刻原行为"，是 Go 侧新引入的风险点，必须自己管好。

**C. 统一错误** — 定义 `apperr.Error{Status, Code, Message}`，中间件序列化成 §7.4 的格式，校验错误 `message` 用 `；` join。

**D. 优雅关闭** — `signal.NotifyContext` + `srv.Shutdown(ctx)`，关闭顺序见 §3.7。

**E. Walking Skeleton（核心）**

```
注册 → 登录 → JWT → 建 Workspace → 建 Workflow
  → 触发执行（假执行器 sleep 2s）→ SSE 推 3 帧 → 前端看到结果
  → 1 个单元测试 + 1 个 API 测试 + 前端页面能跑
```

| 手写 | AI 生成 |
| --- | --- |
| 中间件链、错误映射、优雅关闭、SSE 转发 | 路由注册、DTO、CRUD handler、Makefile、docker-compose |

### 2.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | Walking Skeleton 六步全通 |
| 响应格式 | auth 与 workspaces 的响应字段、状态码与错误结构对得上样本（401/409 都覆盖） |
| 数据兼容性 | 新库能建 workspace / workflow 记录 |
| 权限正确性 | 无 token 访问受保护接口返回 401 |
| 异常处理 | panic 返回 500 且 body 不含堆栈；校验错误 message 用 `；` join |
| 自动化测试 | 1 单元 + 1 API 测试；`go test ./... -race` 通过 |
| 前端验证 | 登录页能登进 Go 后端 |

**DoD**：跑通 = 前端登录成功且 SSE 能推帧；讲清 = 中间件顺序理由、panic 捕获路径、SSE 为什么不能挂 gzip；测出 = auth 三个接口的响应字段与样本一致 + `go test ./...` 通过。

---

## 12. 阶段 3：Go 后端架构设计

**里程碑**：M1 ｜ **参考工期**：1.5 周 ｜ **不写业务，只定宪法**

### 3.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| 分层职责 | `[必做]` | handler / service / repo 各自**不该做什么** |
| 依赖方向 | `[必做]` | 单向向下；service 不 import `net/http`，handler 不 import `pgx` |
| 依赖注入 | `[必做]` | 构造函数注入、装配根（composition root）、禁全局变量 |
| 接口设计 | `[必做]` | 消费方定义、何时才需要接口（三种情况）、避免过度抽象 |
| 三层分离 | `[必做]` | DTO / 领域模型 / 数据库行的转换职责 |
| 事务边界 | `[必做]` | service 层控制、repo 接收 tx、`WithTx` 封装 |
| 模块边界 | `[必做]` | 模块间只走 service、循环依赖的处理 |
| 生命周期 | `[必做]` | 启动顺序、关闭顺序、资源 Close 保证 |
| 可测试性 | `[必做]` | 为什么这个结构天然可测 |

### 3.2 为什么学这些

NestJS 里你习惯 `Controller → Service → Prisma`，Go 里不能机械换成 `Handler → Service → GORM`。三层名字一样，职责完全不同：

| 问题 | NestJS 的答案 | Go 的答案 |
| --- | --- | --- |
| 依赖怎么来 | 装饰器自动注入（反射） | **显式构造注入** |
| 接口定义在哪 | 通常和实现放一起 | **消费方定义** |
| 事务谁控制 | Prisma `$transaction` | **service 传 tx 给 repo** |
| DTO 与实体 | class-validator + Prisma 类型 | **三层分离** |
| 模块边界 | Nest Module imports 约束 | **约定 + 目录结构** |
| 循环依赖 | forwardRef 硬解 | **设计错误，必须重构** |

**不先定这些，后面 15 个模块会长成 15 种样子。** 这是本项目最大的返工风险（风险 #9）。

### 3.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `src/auth/auth.module.ts` | 模块如何声明依赖与导出 |
| `src/auth/auth.service.ts` | 业务与数据访问如何混在一起（要拆开的典型） |
| `src/workspaces/workspaces.service.ts` | 事务边界在原实现里落在哪 |
| `src/workflows/workflows.module.ts` | 模块间依赖的真实形态 |
| `src/common/filters/all-exceptions.filter.ts` | 横切关注点如何统一 |

### 3.4 Go 侧重写什么

1. **`internal/modules/demo/`**：一个完整模块（handler + service + repository + model + dto + routes），作为后续所有模块的复制基准
2. **`internal/infrastructure/database/tx.go`**：`WithTx(ctx, fn func(*db.Queries) error) error`
3. **`internal/shared/apperr/`**：错误类型与 HTTP 映射
4. **`internal/shared/middleware/`**：中间件统一放这里
5. **画模块依赖图**：把 §1.3 的图变成实际 `routes.go` 装配关系，验证无循环
6. **重构阶段 2 的 Walking Skeleton**：按新架构重写一遍，对比两次代码
7. **写 `docs/架构约定.md`**：把规则写成可 review 的条文

**反面清单（"看起来对但错"）**：

| 反模式 | 为什么错 | 正确做法 |
| --- | --- | --- |
| `repository/interface.go` 放 20 个单实现接口 | Java 思维，只增加阅读成本 | 消费方按需定义 |
| repo 内部自己 `Begin/Commit` | 跨 repo 事务无法组合 | service 传 tx |
| service 直接返回 `db.User` | 改表结构波及上层 | 转成领域模型 |
| handler 里写业务判断 | 无法单测、无法复用 | 下沉 service |
| 全局 `db` 变量 | 测试无法注入、并发不安全 | 构造函数注入 |
| 为"以后可能换数据库"抽象 | 过度设计 | 需要时再抽 |
| `init()` 里连数据库 | 无法控制顺序、无法测试 | main.go 显式装配 |

### 3.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | `demo` 模块具备增删改查全套 |
| 响应格式 | `demo` 的响应格式符合 §7.4 |
| 数据兼容性 | `demo` 表能读写 |
| 权限正确性 | `demo` 的写操作有归属校验示例 |
| 异常处理 | 业务错误返回正确状态码 |
| 自动化测试 | **`demo` 的 service 能在不连数据库的情况下单测** |
| 前端验证 | 不涉及（骨架已在前阶段验过） |

**DoD**：跑通 = `demo` 模块可运行；讲清 = 接口为何定义在消费方、事务为何在 service、为何不为每个 struct 建接口、模块 A 要调模块 B 的 repo 该怎么改；测出 = service 单测通过（证明抽象有效）。

---

## 13. 阶段 4：数据库与数据访问

**里程碑**：M1 ｜ **参考工期**：2 周 ｜ **不写业务，只补数据库这门课**

### 4.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| 索引原理 | `[必做]` | B-Tree、GIN、GiST、HNSW、IVFFlat 各自适合什么 |
| EXPLAIN | `[必做]` | `EXPLAIN (ANALYZE, BUFFERS)` 怎么看、Seq Scan 何时可接受 |
| JOIN | `[必做]` | INNER/LEFT、多表、自连接 |
| 子查询与聚合 | `[必做]` | `EXISTS`、`LATERAL`、`GROUP BY`、窗口函数 |
| 事务隔离级别 | `[必做]` | Read Committed 默认、Repeatable Read、幻读 |
| 锁 | `[必做]` | 行锁 `FOR UPDATE`、乐观锁（version）、悲观锁 |
| 约束 | `[必做]` | 唯一约束、外键、`ON CONFLICT` 幂等 |
| N+1 | `[必做]` | 怎么发现、怎么用 JOIN 或批量查询解决 |
| 连接池 | `[必做]` | `MaxConns`、`MinConns`、`MaxConnLifetime`、超时 |
| JSONB | `[必做]` | 操作符 `->` `->>` `@>` `?`、GIN 索引、路径查询 |
| pgvector | `[必做]` | `vector(N)`、`<=>` `<#>` `<->`、HNSW 参数 `m`/`ef_construction` |
| 迁移管理 | `[必做]` | goose 版本、幂等、回滚、生产变更流程 |

### 4.2 为什么学这些

| 本项目场景 | 需要的知识 |
| --- | --- |
| workflow 画布存 jsonb，要按节点内容查 | JSONB 操作符 + GIN |
| 知识库检索已走 pgvector（版本物理表 + HNSW），要学的是**执行计划与索引选择** | pgvector + HNSW + `EXPLAIN` |
| 向量维度与索引绑定（`vector(N)` 换维度必须换表） | `vector(N)` 的约束 + HNSW 建索引条件 |
| 记忆召回是应用层余弦（几十~几千条，故意不建索引） | 应用层向量计算 + 为何小规模不需要 ANN |
| 两个标签页同时保存同一 workflow | 乐观锁（version 字段） |
| dashboard 按天统计调用次数 | 窗口函数 + `date_trunc` |
| 列表接口带 workspace 与成员信息 | JOIN / N+1 |
| 队列任务抢占不能重复执行 | `FOR UPDATE SKIP LOCKED` 或唯一约束 |
| 高并发下数据库被打死 | 连接池参数 |

**pgvector 不能等到阶段 9 才学**——维度决定物理表结构（每版本一张 `vector(N)` 表），换维度只能新建表 + 重建 HNSW 索引，`ALTER COLUMN TYPE` 改不了。阶段 4 不搞清这一点，阶段 9 的版本切换会写成"改列类型"。

### 4.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `src/prisma/schema.prisma` | 31 模型的关系、数组字段、Json 字段；`KnowledgeBaseEmbeddingVersion` / `DocumentChunkEmbedding` 两张版本表 |
| `src/knowledge/vector/vector-store.service.ts` | **真正的向量检索**：`<=>` 余弦 SQL、`vectorSearchInTable` 动态表名、阈值与 topK |
| `src/knowledge/retrieval/knowledge-retrieval.service.ts` | **检索路由**：按 `isActive` 取版本、按 `dimensions === queryVector.length` 过滤、多知识库并行后按距离归并 |
| `src/knowledge/embedding/embedding-version.service.ts` | **版本 DDL 与状态机**：`ensureVectorTable`、`activateVersion` 事务、`refreshStats` |
| `src/knowledge/embedding/embedding.service.ts` | 只做 embedding 调用与计费记录，**不含检索逻辑** |
| `src/knowledge/documents/chunk/chunk.service.ts` | chunk 存储与查询 |
| `src/dashboard/dashboard.service.ts` | 聚合统计查询 |
| 9 处 `queryRaw` 所在文件 | 哪些查询 ORM 表达不了（`grep -rn "queryRaw\|executeRaw" src`） |
| `src/memory/*.ts` | 应用层余弦（Memory 用，与知识库不同路径） |

### 4.4 Go 侧重写什么

**A. 索引实验（最有价值）** — 在 10 万行数据上对比：

| 实验 | 观察 |
| --- | --- |
| 无索引 vs B-Tree | `EXPLAIN` 从 Seq Scan 变 Index Scan，耗时差多少 |
| JSONB 无索引 vs GIN | `@>` 查询耗时差 |
| 向量暴力扫 vs HNSW | 1 万条 vs 10 万条的差距 |
| 组合索引顺序 | `(workspace_id, created_at)` vs `(created_at, workspace_id)` |

**B. 事务与锁实验** — 两事务同行更新看阻塞；乐观锁替代行锁看失败重试；制造死锁看懂报错。

**C. 10 条真实查询**（用 sqlc 写，每条跑 `EXPLAIN`）

1. 用户所属 workspace 列表（JOIN member）
2. workspace 下 workflow 分页（带权限过滤）
3. workflow 版本历史（版本号倒序）
4. 知识库文档 chunk 数统计（聚合）
5. 向量检索 top10（pgvector）
6. 混合检索：向量 + 关键词
7. dashboard 按天调用次数（`date_trunc` + 窗口）
8. 好友待处理请求（双向关系）
9. 运行记录按状态筛选 + keyset 分页
10. 工具调用审计查询（JSONB 路径）

**D. 连接池与超时** — 算合理 `MaxConns`（经验：`(核心数 × 2) + 有效磁盘数`，且不超过 PG `max_connections` / 实例数）；**每个查询必须有 context 超时**。

| 手写 | AI 生成 |
| --- | --- |
**E. 向量版本化数据模型（本阶段必须定，不能推到阶段 9）**

`[本项目事实]` 原项目已经做对了，**照搬它的方案，不要重新设计**：

```
KnowledgeBase
  └── KnowledgeBaseEmbeddingVersion
        ├── modelId / llmModelId      用哪个向量模型
        ├── dimensions                Int，该版本的维度
        ├── vectorTable               String，该版本专属的物理表名
        ├── status                    PENDING / PROCESSING / READY / FAILED / ARCHIVED
        ├── isActive                  Boolean，当前生效版本
        └── chunkTotal / chunkDone / chunkFailed   进度计数

DocumentChunk
  ├── content / chunkIndex / tokenCount
  └── (遗留 embedding vector(768)  ← 新库删掉)

DocumentChunkEmbedding            ← 只存状态，不存向量值（重算进度与断点续跑靠它）
  ├── chunkId + embeddingVersionId  （唯一键）
  ├── status                        PENDING / DONE / FAILED
  └── error

EmbeddingVector_<uuid32>          ← 每个版本一张物理表（原实现命名，刻意不在 schema 内）
  ├── "chunkId" TEXT PK → DocumentChunk(id) ON DELETE CASCADE
  └── "embedding" vector(dimensions)  ← 建 HNSW 索引 hnsw_<table>
```

**为什么必须"每版本一张物理表"**：

- pgvector 的 `vector(N)` 是**固定维度列**，换模型换维度就要改列 + 重建索引
- pgvector **不允许在无维度的 `vector` 列上建索引**，所以无法"一列存所有版本"
- 换模型时：新建 `vector(newDim)` 表 → 后台重算 → `status=READY` → `isActive=true` → 旧版本转 `ARCHIVED`
- 新旧版本**共存**，重算期间检索仍走旧版本，切换是原子的

**四条约束**：

| 约束 | 说明 |
| --- | --- |
| 维度逐条校验 | 写入前校验 `len(vec) == version.dimensions`，整列必须同维 |
| 索引与维度绑定 | 建表时就建 HNSW 索引，不要事后补 |
| 检索必须带版本 | 查询只走 active 版本表；多知识库各自并行后归并，不做单 KB 跨版本合并 |
| 写入落 active 版本 | 重算期间新文档仍写旧版本表（保证可检索），同时给新版本登记 `PENDING`；切换前补漏，否则切换后这些文档在新表里不存在 |

**不要"优化"成 `Float[]`**：Memory 用 `Float[]` 是有意设计（几十~几千条，应用层余弦够用）；知识库是文档级规模，必须走索引。

| 手写 | AI 生成 |
| --- | --- |
| `WithTx` 封装、连接池参数推导、锁策略选择、向量版本切换流程 | 10 条查询 SQL 初稿、造数脚本、物理表建表 SQL |

### 4.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 10 条查询全部可执行 |
| 响应格式 | 不涉及（尚未接接口） |
| 数据兼容性 | 新库 schema 能承载原 31 模型全部字段；**向量版本化模型（§4.4 E）已定型** |
| 权限正确性 | 查询含 `workspace_id` 强制过滤 |
| 异常处理 | 查询超时返回明确错误，不挂死 |
| 自动化测试 | 集成测试覆盖 10 条查询（testcontainers + 真库）；**换维度建新版本表的建表测试** |
| 前端验证 | 不涉及 |

**DoD**：跑通 = 10 条查询走索引；讲清 = HNSW vs IVFFlat 选择理由、Seq Scan 何时合理、乐观锁 vs 悲观锁、`MaxConns` 过大后果、组合索引顺序为何重要、**为什么向量必须每版本一张物理表**；测出 = 集成测试通过 + 慢查询日志能抓到故意写慢的 SQL。

---

## 14. 阶段 5：Auth / User / 权限 / Workspace / Friends

**里程碑**：M2 ｜ **参考工期**：2 周 ｜ **覆盖模块**：auth(283) + workspaces(360) + friendship(332)

### 5.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| JWT | `[必做]` | 签发、验证、过期、刷新、登出方案 |
| bcrypt | `[必做]` | cost 参数、为什么不能自己实现 |
| context 传值 | `[必做]` | 类型安全包装，不用裸 string key |
| RBAC | `[必做]` | 角色、资源权限、归属校验 |
| 多对多 | `[必做]` | 关联表、JOIN、N+1 规避 |
| 分页 | `[必做]` | offset vs keyset |
| 限流 | `[必做]` | 令牌桶、滑动窗口（原项目无，新增） |
| API Key | `[必做]` | 哈希存储、前缀标识、只显示一次 |

### 5.2 为什么学这些

- 权限是全项目**最容易出安全事故**的地方。原项目有个已知教训：归属校验写在 `isSystem` 分支之外才安全。Go 侧必须把它变成**结构上不可能忘记**（sqlc 强制 `workspace_id` 参数）
- bcrypt cost 不一致 → 迁移后所有用户登录失败，这是**上线当天才会发现的灾难**
- 原项目没有限流，登录接口可以被暴力破解，这是 Go 版要补的

### 5.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `auth/auth.service.ts` | 注册/登录/密码逻辑、bcrypt cost |
| `auth/auth.controller.ts` | 接口形状、状态码 |
| `auth/guards/jwt-auth.guard.ts` | 认证中间件的拦截逻辑 |
| `auth/strategies/jwt.strategy.ts` | token 载荷结构（`sub` / `email` 等字段名） |
| `auth/decorators/current-user.decorator.ts` | 用户信息如何注入 |
| `auth/dto/login.dto.ts`、`register.dto.ts` | 校验规则 |
| `workspaces/workspaces.service.ts` | 归属校验、成员管理 |
| `friendship/friendship.service.ts` | 双向关系查询 |
| `prisma/schema.prisma` 的 `User`/`Workspace`/`WorkspaceMember`/`Friendship` | 表结构 |

### 5.4 Go 侧重写什么

**Auth**：注册、登录、Token 生成/验证、登出、密码修改、认证中间件
**User**：查询、详情、更新、列表、状态
**Permission**：角色、资源权限、Workspace 权限、Owner/Member、访问校验
**API Key**：创建、验证、删除、限流
**Workspace**：CRUD、Owner、Members、公开/私有、资源管理
**Members**：邀请、加入、移除、权限、列表
**Friends**：列表、请求、接受、拒绝、删除、邀请进 Workspace

**三个易错点**：

1. **bcrypt cost 与原项目一致**——先去 `auth.service.ts` 确认数值，写进配置
2. **权限校验在 service 层**——写成 `assertOwns*` 函数族，每个写操作过一遍
3. **数据隔离靠 sqlc 强制**——`workspace_id` 设为每条查询必填参数，让它无法被忘记

| 手写 | AI 生成 |
| --- | --- |
| JWT 中间件、context 注入、权限函数族、限流 | DTO、CRUD handler、sqlc 查询、分页 |

### 5.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 注册/登录/登出/改密/Workspace CRUD/邀请/好友 全可用 |
| 响应格式 | auth / workspaces / friendship 三模块响应格式与样本一致，403 越权分支结构正确 |
| 数据兼容性 | 原库用户数据迁过来能登录（bcrypt cost 一致） |
| 权限正确性 | A 改 B 的 workspace 返回 403；非成员读 workspace 返回 404/403（与原一致） |
| 异常处理 | 邮箱重复 400、密码错 401、token 过期 401，message 文案一致 |
| 自动化测试 | 权限函数表驱动测试；登录接口限流生效 |
| 前端验证 | 登录、注册、建 Workspace、邀请好友、切换 Workspace 正常 |

**DoD**：跑通 = 上述前端操作全通；讲清 = JWT 无状态登出怎么做、权限为何下沉 service、限流算法选型理由；测出 = 响应格式对齐 + 越权用例全拦。

---

## 15. 阶段 6：LLM 配置 + AI Provider + Chat / SSE

**里程碑**：M2 ｜ **参考工期**：2.5 周 ｜ **覆盖模块**：llm-config(1,127) + ai(1,492)

### 6.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| OpenAI 兼容协议 | `[必做]` | `POST /chat/completions`、`stream: true` 的 SSE 响应 |
| Go 流式读取 | `[必做]` | `bufio.Scanner` 逐行读，**不能 `json.Decoder` 一次性解** |
| 多 Provider 抽象 | `[必做]` | interface + 工厂 |
| 流式事件建模 | `[必做]` | 带类型的 channel 事件 |
| 超时与取消 | `[必做]` | `context.WithTimeout`、`ctx.Done()` 停流 |
| SSE 心跳 | `[必做]` | 注释帧、间隔选择 |
| 结构化输出 | `[用到再学]` | JSON mode、schema 校验、重试 |
| Embedding | `[必做]` | 批量、维度对齐、部分失败 |

### 6.2 为什么学这些

- **SSE 是全项目最容易"看起来能用但实际坏了"的部分**：挂个 gzip 中间件就会从流式变成"转圈很久然后一次性出现"，而且本地小数据测不出来
- 原项目 4 种 `LlmProviderType`，其中 openai/deepseek 可合并、openai-compatible 不能合并（无默认 baseUrl）。合并错了会导致某些配置直接 404
- reasoning 字段有**三套命名**（`reasoning_content` / `reasoning` / `message.thinking`），漏一个就会出现"有的模型不显示思考过程"

### 6.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `ai/ai-provider.interface.ts` | Provider 抽象契约 |
| `ai/providers/provider.factory.ts` | 4 种类型如何分发、哪些合并 |
| `ai/providers/openai-compatible.provider.ts` | 请求构造、SSE 解析、reasoning 三套兜底 |
| `ai/providers/ollama.provider.ts` | 本地模型差异 |
| `ai/ai.service.ts` | `recordModelCall` 唯一写入口、Token 统计 |
| `ai/ai.controller.ts` | SSE 接口形状、事件名 |
| `ai/content.util.ts`、`tool-args.util.ts` | 内容归一化、工具参数解析 |
| `llm-config/llm-config.service.ts` | 密钥加密、连通性测试 |
| `llm-config/llm-config.dto.ts` | 配置字段与校验 |

### 6.4 Go 侧重写什么

**llm-config**：模型 CRUD、Provider 配置、默认模型、连通性测试、密钥加密存储（只回 `hasCredentials` + 掩码）
**ai**：Provider 工厂、chat 补全、streamChat、embedding、模型调用记录、Token 统计

**五个关键实现要点**：

1. **reasoning 三套命名都要兜住**
2. **流式无 usage**：原项目记 Token 0，Dashboard 用调用次数兜底。**保持同样行为，不要"优化"成估算**
3. **SSE 必须禁 gzip**
4. **心跳**：`time.Ticker` 发 `: ping\n\n`；桌宠兜底 90s/5s，聊天需确认间隔
5. **客户端断开检测**：`ctx.Done()` + `Flush()` 报错，两者都要处理

| 手写 | AI 生成 |
| --- | --- |
| SSE 转发循环、心跳、断线、背压、channel 生命周期 | Provider struct、字段映射、模型 CRUD |

### 6.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 4 种 Provider 类型都能连；chat/streamChat/embedding 可用 |
| 响应格式 | SSE 帧序列与录制逐帧一致（事件名、data 结构、间隔） |
| 数据兼容性 | 已有模型配置迁过来能直接调通 |
| 权限正确性 | 只能用自己 workspace 下的模型（`llmModelId` 过归属校验） |
| 异常处理 | 上游 500 / 超时 / 中途断流 三种都有降级，不挂死客户端 |
| 自动化测试 | SSE 帧比对；断开后上游请求确实被取消（用假上游计数验证） |
| 前端验证 | 聊天窗口流式打字；切模型切 Provider 正常；取消发送能停 |

**DoD**：跑通 = 前端流式正常；讲清 = `bufio.Scanner` 为何优于 `json.Decoder`、断开后上游如何取消、为何不能 gzip；测出 = 帧序列一致 + 三种异常降级正确。

---

## 16. 阶段 7：Workflow 管理

**里程碑**：M2 ｜ **参考工期**：2 周 ｜ **覆盖模块**：workflows 的管理部分

### 7.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| jsonb 读写 | `[必做]` | pgx 映射 `[]byte`、service 层反序列化 |
| JSON Schema | `[必做]` | 校验画布结构、定位错误路径 |
| 事务原子性 | `[必做]` | 保存 = 删旧版本 + 插新版本 |
| 乐观锁 | `[必做]` | `version` 字段、冲突重试 |
| 软删除 | `[必做]` | `deletedAt` 与查询过滤 |
| keyset 分页 | `[必做]` | 大列表翻页 |

### 7.2 为什么学这些

- 画布数据是**前端产生的复杂 JSON**，后端不认识所有节点类型。保存时如果把未知节点丢掉，用户会看到"我的节点消失了"——这是最难排查的一类 bug
- 两个标签页同时编辑同一工作流是真实场景，没有乐观锁就会**后保存的静默覆盖先保存的**
- 版本保存不是单条 INSERT，是"作废旧版本 + 插入新版本"，必须原子

### 7.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `workflows/workflows.service.ts` | 保存/复制/发布/版本的完整逻辑、事务范围 |
| `workflows/workflows.controller.ts` | 接口形状 |
| `workflows/dto/create-workflow.dto.ts`、`update-workflow.dto.ts` | 请求结构 |
| `platform-tools/workflow-definition.util.ts` | 图结构校验（环检测、可达性）——阶段 8 会复用 |
| `prisma/schema.prisma` 的 `Workflow`/`WorkflowVersion`/`WorkflowRun` | 表结构与版本关系 |

### 7.4 Go 侧重写什么

创建、列表、详情、更新、删除、复制、保存、版本、发布、取消发布、运行配置、公开/私有、Workspace 关联、权限、数据校验。

**画布数据结构要点**：

- sqlc 里 `jsonb` 映射成 `[]byte`，**service 层再 `json.Unmarshal`** 到强类型 struct——不要在 SQL 层做 JSON 解析
- 定义 `WorkflowGraph` struct 与 `Node`/`Edge` 接口，**未知节点类型必须透传保留**
- 保存前 JSON Schema 校验，失败返回可定位字段路径
- `jsonb` 字段建 GIN 索引（阶段 4 实验过）

| 手写 | AI 生成 |
| --- | --- |
| 乐观锁、事务边界、未知节点透传逻辑 | CRUD handler、DTO、分页、Schema 校验调用 |

### 7.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | CRUD + 复制 + 版本 + 发布 + 取消发布 全可用 |
| 响应格式 | workflows 管理接口的字段与状态码符合样本；节点/连线 JSON 结构前端能直接渲染 |
| 数据兼容性 | 原库 workflow 数据迁过来画布能正常渲染 |
| 权限正确性 | 非 owner/非成员不能改；公开工作流只读可看 |
| 异常处理 | 环图保存被拒且报错可定位；版本冲突返回明确错误 |
| 自动化测试 | 并发保存测试（两 goroutine 同时保存只有一个成功） |
| 前端验证 | 画布加载/编辑/保存/复制/发布/回滚版本全通 |

**DoD**：跑通 = 前端画布全流程可用；讲清 = 保存为何必须单事务、乐观锁如何防覆盖、为何未知节点要透传；测出 = 并发保存只有一个成功 + 画布数据往返不失真。

---

## 17. 阶段 8：Workflow Engine

**里程碑**：M3 ｜ **参考工期**：3 周（不可压缩） ｜ **覆盖模块**：workflows 的引擎部分

### 8.1 需要学习什么

| 知识 | 标记 | 为什么必需 |
| --- | --- | --- |
| 有向图拓扑排序 | `[必做]` | 决定执行顺序 |
| 环检测 | `[必做]` | 前端允许画环，执行前必须拒绝 |
| 并发调度 | `[必做]` | 无依赖节点并行，有依赖的等 |
| `context` 取消传播 | `[必做]` | 用户点「停止」要立刻中断所有在跑节点 |
| `errgroup` / `semaphore` | `[必做]` | 控并发度，避免打爆上游 API |
| 节点接口设计 | `[必做]` | `Execute(ctx, input) (output, error)` |
| 变量池 / 表达式求值 | `[必做]` | 节点间传参 |
| 重试与超时 | `[必做]` | 单节点级 |
| 状态机 | `[必做]` | 运行中/成功/失败/取消 |
| goroutine 泄漏排查 | `[必做]` | 长跑稳定性 |

### 8.2 为什么学这些

- 这是**全项目技术含量最高**的部分，也是唯一必须完全手写的（AI 写的调度器常见"能跑但泄漏 goroutine"或"取消不生效"）
- 引擎是长驻内存的并发系统，一次泄漏会在几小时后变成 OOM，**症状与代码位置距离很远**
- 队列层不重试（`attempts: 1`），**重试责任全在引擎的节点级**——这个语义必须理解，否则要么重复扣费要么永不重试

### 8.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `workflows/engine/workflow.engine.ts` | 执行主循环、分层调度、状态更新、取消处理 |
| `workflows/engine/node-executor.interface.ts` | 执行器契约（输入输出结构） |
| `workflows/engine/node-executor.registry.ts` | `Map<string, NodeExecutor>` 注册表 |
| `workflows/engine/executors/start.executor.ts` | 入口节点 |
| `workflows/engine/executors/input.executor.ts` | 入参节点 |
| `workflows/engine/executors/llm.executor.ts` | 调 AI Provider、变量替换 |
| `workflows/engine/executors/prompt.executor.ts` | Prompt 拼装 |
| `workflows/engine/executors/rag.executor.ts` | 调知识库检索 |
| `workflows/engine/executors/http.executor.ts` | 外部请求（**SSRF 风险点**） |
| `workflows/engine/executors/condition.executor.ts` | 条件分支 |
| `workflows/engine/executors/output.executor.ts` | 输出节点 |
| `workflows/engine/variable.service.ts` | 变量池与表达式求值 |
| `workflows/engine/run-monitor.service.ts` | 运行日志、事件推送 |
| `workflows/engine/ssrf-check.service.ts` | SSRF 校验（**无 DNS 校验，Go 侧要修**） |

### 8.4 Go 侧重写什么

```
Engine.Run(ctx, workflowID, input)
  ├─ 加载图 → 校验（环、孤立节点、必填配置）
  ├─ 拓扑分层（同层可并行）
  ├─ 逐层执行：errgroup + semaphore(并发度)
  │    └─ 每个节点：Executor.Execute(ctx, in)
  │         ├─ context.WithTimeout（单节点超时）
  │         ├─ 重试策略
  │         └─ 写 RunLog（状态、耗时、输出摘要、错误码）
  └─ 汇总输出，更新 Run 状态
```

**执行器注册表**（原项目就是 `Map<string, NodeExecutor>`，照搬结构）：

```go
type Executor interface {
    Type() string
    Execute(ctx context.Context, in NodeInput) (NodeOutput, error)
}
var registry = map[string]Executor{}
```

`[本项目事实]` 8 种节点：`start` `input` `llm` `output` `prompt` `rag` `http` `condition`。**没有 Code 节点**。新增节点 = 加一个文件 + 一行注册，不改引擎。

**必须自己写的部分**：调度器、并发控制、context 传播、状态机、重试。

#### 执行入口统一（解决阶段依赖冲突）

v4 的 8.5 要求"同步与异步两种驱动都通"，但队列在阶段 16——这会让阶段 8 无法验收。

**修正**：阶段 8 只做同步，但**入口先抽象好**，阶段 16 只做适配，不改引擎。

```go
// 阶段 8 定义，阶段 16 复用
type Runner interface {
    Run(ctx context.Context, in RunInput) (*RunResult, error)
}
```

| 阶段 | 负责 | 验收 |
| --- | --- | --- |
| 8 | 实现 `Engine` 与同步 HTTP handler，两者都调 `Runner.Run` | 同步执行全通 |
| 16 | 加 asynq worker，worker 内部调同一个 `Runner.Run` | 异步执行全通 |
| 17 | 验证同步/异步两种模式 + 崩溃恢复 | 两模式结果一致 |

这样阶段 8 不会被队列阻塞，也不会出现"两套执行逻辑"。

#### 单节点失败后的语义（必须明确，否则测试没法写）

| 问题 | 决策 |
| --- | --- |
| 同层其他**并行**节点怎么办 | **让它们跑完**（不强制取消）。理由：已发出的请求/已花的 token 取消也收不回，且它们的结果对排障有用 |
| 下游依赖节点 | **不执行**，状态标 `SKIPPED` |
| 无关分支 | **继续执行**（图可能有多条独立链，一条失败不该全废） |
| 运行整体状态 | `FAILED`（只要有一个节点失败）；`PARTIAL` 暂不引入，避免前端状态机改动 |
| 失败结果如何持久化 | 失败节点写 `NodeRun{status:FAILED, errorCode, errorMessage, finishedAt}`，**输出保留已产生的部分**（LLM 节点可能已吐一半内容） |
| 错误如何上抛 | `RunResult` 里带 `FailedNodes []NodeFailure`，不靠 panic |

**这条必须写进代码注释**：并行节点"跑完但不影响结论"这个选择，如果不写清，后来的人会以为是 bug。

| 手写 | AI 生成 |
| --- | --- |
| 调度器、并发控制、取消传播、状态机、重试、失败语义 | 8 个执行器的具体实现（逐个对照原实现）、RunLog 落库 |

### 8.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 8 种节点全部可执行；**同步执行全通**（异步在阶段 16） |
| 响应格式 | 运行/日志/取消接口字段正确；**SSE 事件名与顺序**符合录制帧 |
| 数据兼容性 | 原库已发布工作流能在新引擎跑出相同结果 |
| 权限正确性 | 只能运行自己有权限的工作流 |
| 异常处理 | 单节点失败：下游 `SKIPPED`、**同层并行节点跑完**、无关分支继续、整体 `FAILED`；失败节点保留部分输出；环图拒绝；取消后状态为取消 |
| 自动化测试 | 线性/菱形/含环/单点失败/**部分失败**五类图；100 次运行无泄漏；取消后 1s 内全退出；http 节点 SSRF 拦截（含 DNS Rebinding） |
| 前端验证 | 点「运行」能看到按拓扑顺序执行、无依赖并行、日志实时 |

**DoD**：跑通 = 前端运行全流程；讲清 = 拓扑排序实现、并行度控制、取消如何中断在跑节点、**并行节点失败后为何不取消**、泄漏怎么排查；测出 = `-race` + `runtime.NumGoroutine()` 对比平稳 + 五类图测试通过。

---

## 18. 阶段 9：Knowledge / RAG

**里程碑**：M3 ｜ **参考工期**：2.5 周 ｜ **覆盖模块**：knowledge(2,349)

### 9.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| 文本切分 | `[必做]` | 递归字符切分：分隔符优先级 + chunk size + overlap |
| Embedding 批处理 | `[必做]` | 批量大小、失败重试、部分失败 |
| pgvector 检索 | `[必做]` | `<=>` 余弦、HNSW 参数、**维度与索引的绑定关系**（`vector(N)` 的 N 不可变，换维度只能换表） |
| **向量版本生命周期** | `[必做]` | `PENDING → PROCESSING → READY → ARCHIVED`（失败落 `FAILED`）；`isActive` 原子切换；同一知识库**任意时刻只有一个 active 版本** |
| **动态物理表管理** | `[必做]` | 每个版本一张 `EmbeddingVector_<uuid32>` 表；表名来自 DB 字段而非用户输入，拼接前必须白名单校验；**这张表不进 schema 文件**（否则迁移工具会误删） |
| **写入与检索路由** | `[必做]` | **写入永远落当前 active 版本**表；检索按 `isActive` + 维度匹配选表（单知识库只命中一张表；多知识库各自并行后按距离归并） |
| **切换前的覆盖率门槛** | `[必做]` | 激活前必须 `chunkDone == chunkTotal` 且 `chunkFailed == 0`（或已重试成功），否则新版本缺块，切过去直接丢召回 |
| **重向量化的进度与恢复** | `[必做]` | 进度落 `chunkTotal / chunkDone / chunkFailed`；失败 chunk 单独记录、`retryFailedOnly` 只重跑失败部分；进程重启后能续跑 |
| 混合检索 | `[必做]` | 向量 + 关键词、加权或重排 |
| 降级策略 | `[必做]` | 召回失败熔断 → 关键词 |
| 多租户隔离 | `[必做]` | 强制 `workspace_id` |
| 文档解析 | `[必做]` | 阶段 0 spike 结论落地 |

### 9.2 为什么学这些

- `[本项目事实]` **知识库已经用 pgvector**，而且是"每 embedding 版本一张物理表 + HNSW"的方案（§4.4 E）。所以这一阶段**不是引入 pgvector，而是照搬已有设计 + 清掉遗留**
- 真正要清的是 `DocumentChunk.embedding vector(768)` 这个**遗留列**和它上面的 `dc_embedding_ivf`（IVFFlat）索引——双写与索引维护是历史包袱，新库不带
- 原项目有"召回失败熔断 5 分钟走关键词"的降级逻辑，这是可用性设计，必须保留
- 切分质量直接决定检索质量，这是 RAG 效果的第一瓶颈

> v4 在这里说错过：写成"原实现是 `Float[]` + 应用层余弦，全表拉出来算"。那只适用于 **Memory**，知识库不是。

### 9.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `knowledge/knowledge.controller.ts` | 知识库 CRUD 接口 |
| `knowledge/documents/document.service.ts` | 文档生命周期 |
| `knowledge/documents/document-parser.service.ts` | 解析调度、格式分发 |
| `knowledge/documents/parsers/pdf.parser.ts` | PDF 解析（spike 对照基准） |
| `knowledge/documents/parsers/docx.parser.ts` | DOCX 解析 |
| `knowledge/documents/parsers/markdown.parser.ts`、`txt.parser.ts` | 简单格式 |
| `knowledge/documents/chunk/chunk.service.ts` | 切分、存储、**按版本物理表检索** |
| `knowledge/embedding/embedding.service.ts` | Embedding 调用、检索实现 |
| `knowledge/embedding/embedding-version.service.ts` | **版本状态机**：PENDING→PROCESSING→READY→ARCHIVED、`isActive` 切换、`retryFailedOnly` |

### 9.4 Go 侧重写什么

知识库 CRUD、文档上传、解析、切分、Embedding、检索、重向量化、文档删除、chunk 管理、**版本切换**。

**五个实现重点**（这是本阶段真正的难点，比"调通检索"难得多）：

| # | 要实现的 | 关键约束 |
| --- | --- | --- |
| 1 | 版本创建 / 切换 / 归档 | 切换必须原子：事务内先把同 `knowledgeBaseId` 的旧版本 `isActive=false`，再置新版本 `true` 并写 `activatedAt`；DB 层用部分唯一索引兜底（`CREATE UNIQUE INDEX ... ON "KnowledgeBaseEmbeddingVersion" ("knowledgeBaseId") WHERE "isActive"`），保证一个知识库不会有两个 active |
| 2 | 动态建表与销毁 | 建表语句只能在"新建版本"时执行一次；表名由 `version.id` 派生后**白名单校验**，绝不接受外部输入 |
| 3 | 共存期写入与检索路由 | **写入落 active 版本**（重算期间就是旧版本，保证新文档立即可检索）；同时给新版本登记一条 `PENDING` 记录。切换前跑一次补漏：把 active 之后新增的 chunk 全登记进新版本并算完。检索只查 active 表，**不做跨版本合并** |
| 4 | 重算进度与恢复 | 进度落 `chunkTotal / chunkDone / chunkFailed`；失败 chunk 单独记录、`retryFailedOnly` 只重跑失败部分；进程重启后按 `PENDING/FAILED` 续跑 |
| 5 | HNSW 与维度绑定 | 索引建在具体版本表上，`m`/`ef_construction` 与维度一起确定；换维度 = 新建表 + 重建索引，**不能 ALTER 列类型** |

> **为什么不能"新文档直接写新版本"**：新版本还没 `READY`，检索仍走旧版本表——这时候写进新表的文档在切换前**查不到**。反过来，如果只顾写旧表、不给新版本补登记，切换后这些文档在新表里**不存在**，同样是丢召回。两个方向都得堵：**写旧表 + 登记新版本 + 切换前补漏**，这是唯一自洽的顺序。
>
> **激活事务**（原实现 `activateVersion` 的做法，照搬）：① 校验 `status == READY`，否则拒绝 ② 同一事务里把同 KB 的旧 active 置 `isActive=false, status=ARCHIVED` ③ 新版本置 `isActive=true` 并写 `activatedAt` ④ 同步 `KnowledgeBase.embeddingModel / embeddingDimension`，保证"配置显示"与"实际检索向量"一致。

**检索实现**（注意表名是版本动态的，不是固定 `document_chunks`）：

```sql
-- vectorTable 来自当前 active 版本（EmbeddingVector_<uuid 去横线>），运行时拼接
-- 表名不能参数化，必须白名单校验；且这张表不进 schema 文件，否则迁移工具会误删
CREATE TABLE IF NOT EXISTS "EmbeddingVector_<uuid32>" (
  "chunkId"   TEXT NOT NULL PRIMARY KEY REFERENCES "DocumentChunk"("id") ON DELETE CASCADE,
  "embedding" vector(<dimensions>) NOT NULL
);
CREATE INDEX IF NOT EXISTS "hnsw_EmbeddingVector_<uuid32>"
  ON "EmbeddingVector_<uuid32>" USING hnsw ("embedding" vector_cosine_ops);

SELECT dc."id", dc."content", d."knowledgeBaseId",
       v."embedding" <=> $1::vector AS distance
FROM "EmbeddingVector_<uuid32>" v
JOIN "DocumentChunk" dc ON dc."id" = v."chunkId"
JOIN "Document" d      ON d."id" = dc."documentId"
WHERE d."knowledgeBaseId" = ANY($2::text[])
  AND v."embedding" <=> $1::vector <= $3      -- 距离阈值
ORDER BY v."embedding" <=> $1::vector ASC
LIMIT $4;
```

**两个安全点**：① 表名不能用参数占位符，只能从 `KnowledgeBaseEmbeddingVersion.vectorTable` 读取后做**白名单校验**（`^EmbeddingVector_[0-9a-f]{32}$`）再拼接 ② `dimensions` 同理，必须是整数且在允许集合内。

**一个容易踩的坑**：这张表**不要放进 Prisma schema / sqlc 的 schema 文件**。原实现就是刻意让它"不在 Prisma schema 内，避免被 migrate 误删"。Go 侧同理——sqlc 只声明静态表，动态版本表用 `pgx` 手写查询。

**不要带过来的东西**：`DocumentChunk.embedding vector(768)` 这个遗留列，以及它上面的 `dc_embedding_ivf`（IVFFlat）索引。新库只有版本表这一套路径——**如果两套并存，检索会分裂成两条代码路径，双写迟早不一致**。

| 手写 | AI 生成 |
| --- | --- |
| 切分算法、检索降级逻辑、版本管理状态机 | 文档解析器适配层、CRUD、chunk 落库 |

### 9.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 上传→解析→切分→向量化→检索 全链路可用 |
| 响应格式 | knowledge 接口字段与分页结构正确；检索结果结构前端能直接渲染 |
| 数据兼容性 | 原库文档与 chunk 迁过来能检索；**旧版本向量归档、新版本切换后 top3 重合度 >80%** |
| 权限正确性 | A 检索不到 B 的文档 |
| 异常处理 | Embedding 服务挂掉时检索降级到关键词，不 500；重算中检索仍走旧版本 |
| 自动化测试 | 10 个问题抽样人工判断 top3 相关性；跨 workspace 隔离测试；**换维度重建版本 + 原子切换测试**；**重算中途 kill 进程后能续跑、且 `chunkDone+chunkFailed == chunkTotal`**；**重算期间上传新文档 → 切换后仍能检索到（补漏测试）**；覆盖率不足时 `activate` 必须被拒绝 |
| 前端验证 | 上传 PDF 能在知识库看到并提问召回 |

**DoD**：跑通 = 上传 PDF 能召回，且能在 UI 上换一次 embedding 版本；讲清 = chunk size/overlap 怎么选、HNSW 参数怎么调、降级逻辑、**版本切换为何是原子的**、**为何重算期间写入要落旧版本而不是新版本**；测出 = 抽样准确率 + 隔离测试 + 版本切换测试 + 重算中断续跑测试 + 补漏测试通过。

---

## 19. 阶段 10：Agent Runtime

**里程碑**：M4 ｜ **参考工期**：3 周 ｜ **覆盖模块**：agent(3,096)

### 10.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| Agent Loop | `[必做]` | 决策 → 调工具 → 观察 → 再决策 |
| 终止条件 | `[必做]` | 最大轮数 / 最大 token / 用户取消 / 无工具调用 |
| 工具注册表 | `[必做]` | 注册、查找、参数校验 |
| 上下文管理 | `[必做]` | 多轮历史、超长裁剪 |
| 轨迹记录 | `[必做]` | 推理 + 工具调用全文落库 |
| 双通道 SSE | `[必做]` | reasoning 与 content 分开推 |
| 预算控制 | `[必做]` | token / 轮数 / 时长上限 |

### 10.2 为什么学这些

- **没有硬上限的 Agent 会无限循环烧钱**：工具反复失败时，模型会一直重试同一个工具。必须有最大轮数 + token 预算
- 原项目 `trail` 字段存全文推理轨迹，这是**调试 Agent 的唯一手段**——用户说"它为什么这么答"，只能靠轨迹回放
- 按 §4 的边界，Agent 与 Workflow 是两套引擎，**不能混**。Agent 调 Workflow 是"把工作流当一个工具"，不是"Agent 变成工作流"

### 10.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `agent/agent.service.ts` | Agent Loop 主循环、终止条件、上下文组装 |
| `agent/agent.controller.ts` | 对话接口、SSE 事件类型 |
| `agent/chat-session.service.ts` | 会话与消息持久化 |
| `agent/tool-registry.service.ts` | 工具注册与查找 |
| `agent/tools/agent-tool.interface.ts` | 工具契约 |
| `agent/tools/knowledge.tool.ts` | 知识库检索工具 |
| `agent/tools/workflow.tool.ts` | 工作流工具（Agent 调 Workflow 的入口） |
| `agent/tools/web-search.tool.ts` | 联网搜索工具 |
| `agent/tools/generate-file.tool.ts` | 文件生成工具 |
| `agent/dto/chat-session.dto.ts` | 会话接口形状 |

### 10.4 Go 侧重写什么

Agent Loop、工具注册表、会话与消息持久化、双通道 SSE、轨迹落库、上下文裁剪。

**四个关键点**：

1. **Agent Loop 必须有硬上限**
2. **推理与正文分开流式推送**（原项目 SSE 区分 `reasoning` / `content`）
3. **`trail` 全文落库**（调试唯一手段）
4. **工具失败要让模型知道**，不要把 error 吞掉直接返回给用户

| 手写 | AI 生成 |
| --- | --- |
| Loop 主循环、终止条件、上下文裁剪、双通道 SSE | 工具注册表样板、各工具 schema、会话 CRUD |

### 10.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 对话、工具调用、多轮、中断、继续 全可用 |
| 响应格式 | 对话 SSE 事件序列与录制一致（含 reasoning 事件） |
| 数据兼容性 | 原库会话与消息迁过来能继续对话 |
| 权限正确性 | Agent 只能访问自己有权限的知识库/工作流 |
| 异常处理 | 工具失败回灌给模型；达上限时优雅终止并说明原因 |
| 自动化测试 | 构造必然失败的工具，验证 N 轮后终止；`-race` 通过 |
| 前端验证 | 能看到推理过程实时输出、能中断、能继续多轮 |

**DoD**：跑通 = 前端对话全流程；讲清 = 终止条件有几种、上下文超长怎么裁剪、工具失败如何回灌；测出 = 失败工具循环能在 N 轮终止。

---

## 20. 阶段 11：Skill / MCP

**里程碑**：M4 ｜ **参考工期**：2.5 周 ｜ **覆盖模块**：skill(300) + mcp(3,913)

### 11.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| MCP 协议 | `[必做]` | JSON-RPC 2.0、`initialize` 握手、`tools/list`、`tools/call` |
| 三种传输 | `[必做]` | stdio（子进程）、SSE（旧）、streamable-http（新） |
| 子进程管理 | `[必做]` | `exec.Cmd`、管道、进程组 kill、僵尸进程清理 |
| **SSRF 防护** | `[必做]` | **DNS 解析后校验 IP**、禁跟随重定向、禁内网/元数据段 |
| 凭据加密 | `[必做]` | 存储加密、只回 `hasCredentials` + 掩码 |
| 工具聚合 | `[必做]` | 多 Server 工具合并、命名冲突处理 |
| 连接生命周期 | `[必做]` | 建连、心跳、断线重连、关闭 |

### 11.2 为什么学这些

- MCP 是**唯一会起外部进程**的模块。子进程泄漏在长跑后会变成"服务器进程数暴涨"，而且 `ps` 里看不出是谁起的
- **两套 SSRF 实现不一致**是本项目的真实技术债：`workflows/engine/ssrf-check.service.ts` 无 DNS 校验且跟随重定向，`mcp/mcp-url-guard.service.ts` 有。Go 侧必须统一——这是重写红利
- SSRF 的经典绕过是"DNS 解析到内网 IP"和"302 跳到内网"，只校验字符串前缀必然被绕过

### 11.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `mcp/mcp.service.ts` | Server CRUD、连接管理 |
| `mcp/mcp-connection.service.ts` | 建连、保活、断开 |
| `mcp/mcp-tool.service.ts` | 工具列表与调用转发 |
| `mcp/mcp-url-guard.service.ts` | **SSRF 正确实现**（对照基准） |
| `mcp/transports/mcp-transport.interface.ts` | 传输抽象契约 |
| `mcp/transports/stdio.transport.ts` | 子进程传输 |
| `mcp/transports/sse.transport.ts` | SSE 传输 |
| `mcp/transports/streamable-http.transport.ts` | 新版 HTTP 传输 |
| `mcp/transports/mcp-http.util.ts` | HTTP 工具函数 |
| `mcp/dto/create-mcp-server.dto.ts` | 配置字段 |
| `skill/skill.service.ts` | Skill 类型、授权、执行 |
| `skill/dto/create-skill.dto.ts` | Skill 定义结构 |

### 11.4 Go 侧重写什么

Skill Runtime、MCP Client（三种传输）、Tool Registry、授权、凭据加密、连接池。

**可顺手修的两处**：

- **统一 SSRF**（合并两套实现，带 DNS 校验、不跟随重定向）
- **MCP OAuth 未实现** → 加分项，不阻塞主线

| 手写 | AI 生成 |
| --- | --- |
| 子进程生命周期、SSRF 校验、连接保活 | 三种传输的协议编解码、DTO、CRUD |

### 11.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | stdio + sse + streamable-http 三种都能连、能列工具、能调用 |
| 响应格式 | MCP 接口字段正确；工具列表结构与前端渲染所需字段一致 |
| 数据兼容性 | 原库 MCP Server 配置迁过来能连（凭据解密正确） |
| 权限正确性 | 只能用自己的 Server；凭据只回掩码 |
| 异常处理 | 传输失败有明确错误；子进程崩溃能感知并清理 |
| 自动化测试 | SSRF 三例全拦（`127.0.0.1` / `169.254.169.254` / 302 跳内网）；连 100 次断开无残留进程 |
| 前端验证 | 添加 Server、查看工具列表、手动调用工具 |

**DoD**：跑通 = 三种传输各连一个真实 Server；讲清 = 子进程生命周期、SSRF 为何必须校验 DNS 解析后的 IP、为何不跟随重定向；测出 = SSRF 三例全拦 + 无进程残留。

---

## 21. 阶段 12：人格与记忆

**里程碑**：M4 ｜ **参考工期**：1.5 周 ｜ **覆盖模块**：persona(947) + memory(1,115)

### 12.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| Prompt 拼装 | `[必做]` | 四段式 + 边界标记 |
| 向量召回 | `[必做]` | 记忆片段检索 |
| 熔断 | `[必做]` | 失败 5 分钟走关键词 |
| 冷却 | `[必做]` | 写入 3 分钟内不重复 |
| fire-and-forget | `[必做]` | 异步沉淀、失败只记日志 |

### 12.2 为什么学这些

- **人格读 DB 不读常量**：原项目教训——改 `DEFAULT_PERSONA_PROMPT` 对已有账号无效，因为已有账号的人格已落库。Go 侧必须同样从 DB 读，且要有"用户改过的不覆盖"的升级逻辑
- **记忆召回失败不能阻塞对话**：宁可少一点记忆，也不能让聊天卡住
- **沉淀必须异步**：写记忆要调 Embedding，同步会拖慢响应

### 12.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `persona/persona.prompt.ts` | **四段式模板与边界标记** |
| `persona/persona.service.ts` | 人格读写、默认值升级逻辑 |
| `persona/persona-format.util.ts` | 人格格式化 |
| `persona/dto/update-persona.dto.ts` | 字段与校验 |
| `memory/memory.service.ts` | 召回、熔断、冷却 |
| `memory/memory-writer.service.ts` | 异步沉淀 |
| `memory/memory.constant.ts` | 熔断/冷却的时间常量 |

### 12.4 Go 侧重写什么

人格 CRUD、Prompt 四段式拼装、记忆召回（向量 + 关键词降级）、熔断、冷却、异步沉淀。

| 手写 | AI 生成 |
| --- | --- |
| 四段式拼装、熔断与冷却状态机、异步沉淀 | CRUD、DTO、召回查询 |

### 12.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 改人格生效；聊几轮后能召回之前信息 |
| 响应格式 | persona / memory 接口字段正确；星图数据点与边结构符合前端预期 |
| 数据兼容性 | 原库人格数据迁过来语气一致 |
| 权限正确性 | 只能改自己的人格与记忆 |
| 异常处理 | Embedding 挂掉时走关键词降级，对话不失败 |
| 自动化测试 | 冷却期内不重复沉淀；熔断期间不再尝试向量召回 |
| 前端验证 | 人格设置页保存后对话语气变化 |

**DoD**：跑通 = 改人格后语气变化 + 能召回；讲清 = 四段式为何这么排、熔断与冷却作用、为何沉淀要异步；测出 = 降级与冷却测试通过。

---

## 22. 阶段 13：平台助理 / 平台工具 / Dashboard

**里程碑**：M5 ｜ **参考工期**：3 周 ｜ **覆盖模块**：assistant(1,310) + platform-tools(5,291) + dashboard(918)

### 13.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| 工具注册表 | `[必做]` | 注册表最终管 **24 个工具**；**本阶段只实现 19 个业务工具**，5 个 UI 工具在阶段 14 接入同一个注册表 |
| 归属校验 | `[必做]` | 每个工具的入参都要验归属 |
| 审计与脱敏 | `[必做]` | 参数脱敏用子串正则 |
| 幂等初始化 | `[必做]` | `ensure` + 唯一冲突回读 |
| 聚合查询 | `[必做]` | 按天统计、成功率、错误码分布 |
| 系统实体保护 | `[必做]` | 系统 Agent 白名单可编辑字段 |

### 13.2 为什么学这些

这是**全项目最大模块（5,291 行）**，也是安全风险最集中的地方：

| 红线 | 为什么 |
| --- | --- |
| `userId` 只来自 JWT | 从请求体读 = 任意用户冒充 |
| `workspaceId` 二次校验 | 工具入参里的 workspace 可能是别人的 |
| `llmModelId` 过归属校验 | 否则能用别人的付费模型 |
| 创建 MCP Server 时不收密钥 | 密钥走单独接口，避免进审计日志 |
| 审计脱敏用子串正则 | 只匹配字段名会漏掉 `apiKeyValue` 这类命名 |

`[本项目事实]` **流式调用无 usage，Token 记 0**，Dashboard 用调用次数兜底。**不要"修正"成估算值**——那会让数字与原系统对不上。

### 13.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `assistant/platform-assistant.service.ts` | 系统 Agent 的会话逻辑 |
| `assistant/platform-assistant.prompt.ts` | 平台助理 Prompt（只写能力，不写语气） |
| `assistant/platform-assistant.context.ts` | 动态上下文注入 |
| `platform-tools/platform-tools.service.ts` | 工具聚合与分发 |
| `platform-tools/platform-tool.interface.ts` | 工具契约（含 `meta.audit`） |
| `platform-tools/platform-operation-log.service.ts` | 审计日志与脱敏 |
| `platform-tools/tools/user.tools.ts` | 用户类工具 |
| `platform-tools/tools/workspace.tools.ts` | workspace 类工具 |
| `platform-tools/tools/workflow.tools.ts` | 工作流类工具 |
| `platform-tools/tools/knowledge.tools.ts` | 知识库类工具 |
| `platform-tools/tools/agent.tools.ts` | Agent 类工具 |
| `platform-tools/tools/skill-mcp.tools.ts` | Skill / MCP 类工具 |
| `platform-tools/tools/ui-control.tools.ts` | UI 类工具（阶段 14） |
| `dashboard/dashboard.service.ts` | 聚合统计口径 |

### 13.4 Go 侧重写什么

工具注册表、19 个业务工具、系统 Agent 初始化、审计脱敏、Dashboard 聚合。

> **与阶段 14 的边界**：本阶段注册表只装 19 个业务工具；`ui-control.tools.ts` 的 5 个工具**先不注册**（文件可留着当参照），等阶段 14 建好 UI 桥接再挂进来。注册表本身要能"加工具不改调用方"，阶段 14 只需加一个注册文件。

| 手写 | AI 生成 |
| --- | --- |
| 工具注册表骨架、归属校验函数族、审计脱敏、幂等初始化 | 19 个工具实现（逐个对照原实现）、Dashboard 聚合 SQL |

### 13.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 19 个业务工具全部可用；平台助理能建 workspace/建 workflow/查数据 |
| 响应格式 | assistant / platform-tools / dashboard 接口字段正确；统计口径与原实现一致（含 Token 记 0） |
| 数据兼容性 | Dashboard 数字与原后端一致（含 Token 记 0 的行为） |
| 权限正确性 | 越权用例全拒（A 的 token 操作 B 的资源） |
| 异常处理 | 工具失败返回结构化错误；审计日志密钥被脱敏 |
| 自动化测试 | 越权测试全拦；脱敏测试（`apiKeyValue` 这类命名也被脱） |
| 前端验证 | 与平台助理对话能真的操作出结果 |

**DoD**：跑通 = 19 个业务工具全可用；讲清 = 19 个工具如何注册、注册表如何做到"加工具不改调用方"、为何 `userId` 只能来自 JWT；测出 = 越权全拒 + 脱敏有效。

---

## 23. 阶段 14：UI Control 桥接

**里程碑**：M5 ｜ **参考工期**：2 周 ｜ **覆盖模块**：platform-tools 的 5 个 UI 工具

**这是跨前后端的子系统，不是普通 CRUD。**

### 14.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| 指令生命周期 | `[必做]` | `createCommand` → `dispatch` → `poll` → `resolve` |
| 长轮询 | `[必做]` | 20s 超时、不占连接、不用 WebSocket |
| 会话管理 | `[必做]` | `Map<userId, Map<sessionId, ...>>` |
| 竞态处理 | `[必做]` | `resolve` 可能早于 `wait` → `earlyResults` 缓存 |
| 跨页编排 | `[必做]` | 先 `navigate` 再 `waitForHandler` |
| 超时与取消 | `[必做]` | `wait()` 15s、`cancelTask` 语义 |

### 14.2 为什么学这些

- 这是**唯一需要"后端配合前端状态"的模块**，语义比普通 CRUD 复杂得多：`dispatched` 与 `status` 是两个独立维度
- `resolve` 早于 `wait` 是真实竞态，不处理会导致"填表填了一半就超时"
- 五条硬约束一旦破了，会造成**真实业务数据被改**（比如自动点了提交按钮）

### 14.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `platform-tools/ui-action-bridge.service.ts` | 指令生命周期、会话、等待与唤醒 |
| `platform-tools/ui-action.types.ts` | 指令与结果类型 |
| `platform-tools/tools/ui-control.tools.ts` | 5 个 UI 工具定义（含 `meta.audit = false`） |
| `docs/vue3+nestJS/前端代码逻辑/03-界面操作桥接.md` | 前端侧执行器与协议说明 |

### 14.4 Go 侧重写什么

指令创建/分发/轮询/回填、会话管理、`earlyResults` 缓存、超时与取消、5 个 UI 工具。

> **与阶段 13 的边界**：阶段 13 的注册表已有 19 个业务工具，本阶段把 5 个 UI 工具挂进去，**合计 24**。验收时要确认注册表总数 = 24，且 UI 工具全部带 `meta.audit = false`。

**五条硬约束**：

1. **只动界面，不动业务数据**（`meta.audit = false`）
2. **`ui_fill_form` 之后绝不点确定**（填表就停，提交由人做）
3. **`uiContext` 只含 `pageId/title/route/actions`**
4. **`navigate` 后必须重读真实路由校验**
5. **`cancelTask` 清队列 + 唤醒 `wait` + 记标记，但不 abort SSE**

| 手写 | AI 生成 |
| --- | --- |
| 会话与等待/唤醒、竞态处理、超时取消 | 5 个工具的参数 schema、DTO |

### 14.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 5 个 UI 工具全部可用；跨页操作成功 |
| 响应格式 | 轮询/回填接口字段正确；长轮询超时返回结构与前端处理一致 |
| 数据兼容性 | 无业务数据写入（验证：操作前后业务表 checksum 不变） |
| 权限正确性 | 只能操作自己会话的指令 |
| 异常处理 | 执行器 15s 不响应返回明确超时；取消能立刻唤醒等待方 |
| 自动化测试 | 竞态测试（先 resolve 后 wait）；超时测试；**业务表 checksum 不变测试** |
| 前端验证 | 让助理"帮我把表单填上"，表单真的被填好 |

**DoD**：跑通 = 填表与跨页操作成功，注册表工具数 = 24；讲清 = 长轮询为何不用 WebSocket、`earlyResults` 解决什么、为何填完表不能自动提交；测出 = 竞态/超时/checksum 三类测试通过。

---

## 24. 阶段 15：文件栈

**里程碑**：M5 ｜ **参考工期**：3 周
**覆盖模块**：files(2,785) + chat-files(1,737) + storage(394) + tts(370) + web-search(347) + desktop-pet(248)

### 15.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| multipart 上传 | `[必做]` | `ParseMultipartForm`、流式落盘、大小限制、**魔数校验** |
| 七牛云 | `[必做]` | 上传、私有空间签名 URL、过期 |
| Excel 生成 | `[必做]` | excelize：样式、合并、公式、流式写 |
| DOCX 生成 | `[必做]` | unioffice 或模板法（占位符替换） |
| PDF 生成 | `[必做]` | **中文字体必须嵌入** |
| 文档解析 | `[必做]` | 阶段 0 spike 结论落地 |
| Edge TTS | `[必做]` | 自实现 WebSocket 客户端 |
| 联网搜索 | `[必做]` | 博查 / Tavily |
| 桌宠协议 | `[用到再学]` | 客户端协议、token 加密、SSE 兜底 |

### 15.2 为什么学这些

- 这是**Go 生态最薄弱的一块**：`pdf-parse` / `mammoth` / `exceljs` / `docx` / `pdfkit` 在 Go 里没有对等物。阶段 0 的 spike 就是为了这里不翻车
- **PDF 中文字体必须嵌入**，否则输出全是方框——这个坑几乎人人踩一次
- `[本项目事实]` **博查 HTTP 200 但 body.code≠200**，只判 HTTP 状态码会把失败当成功
- `chat-file-processing` 在 Redis 不可用时降级为进程内解析（§1.4），这个降级路径必须保留

### 15.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `files/files.service.ts` | 文件生命周期 |
| `files/file-generator.service.ts` | 生成调度、格式分发 |
| `files/generators/excel.generator.ts` | Excel 生成（excelize 对照） |
| `files/generators/word.generator.ts` | Word 生成 |
| `files/generators/word.repair.ts` | Word 修复（原项目补丁，看它修什么问题） |
| `files/generators/pdf.generator.ts` | PDF 生成（字体处理） |
| `files/generators/markdown.generator.ts`、`markdown.util.ts` | Markdown |
| `files/generators/opc.util.ts` | OOXML 包结构工具 |
| `files/file-storage.service.ts` | 存储抽象 |
| `files/file-preview.service.ts` | 预览 |
| `storage/storage.service.ts` | 七牛封装 |
| `chat-files/chat-files.service.ts` | **队列降级逻辑**（§1.4） |
| `chat-files/chat-file-processing.processor.ts` | 附件解析 worker |
| `chat-files/file-parser.service.ts` | 解析分发 |
| `chat-files/parsers/*.ts` | csv / docx / excel / image / pdf / text 六种解析器 |
| `chat-files/file-context.service.ts` | 文件上下文注入对话 |
| `tts/tts.service.ts` | Edge TTS 协议实现 |
| `web-search/web-search.service.ts` | 博查 / Tavily 调用与响应体判定 |
| `desktop-pet/desktop-pet.service.ts` | 桌宠启动、交接、SSE |

### 15.4 Go 侧重写什么

上传与存储、Excel/DOCX/PDF 生成、文档解析（6 种格式）、TTS、联网搜索、桌宠协议。

**风险与降级**：

| 功能 | 风险 | 降级 |
| --- | --- | --- |
| DOCX 生成 | unioffice 商业授权 | 模板法：预置 .docx + 占位符替换 |
| PDF 解析 | 纯 Go 质量弱 | 调 poppler `pdftotext`（镜像内置） |
| Edge TTS | 协议逆向，可能变更 | 抽象 `TTSProvider` 接口，可切第三方 |

| 手写 | AI 生成 |
| --- | --- |
| 上传流式处理、魔数校验、TTS 协议、搜索降级 | 各格式解析器适配、生成器、存储封装 |

### 15.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 上传、6 种解析、3 种生成、TTS、搜索、桌宠 全可用 |
| 响应格式 | files / chat-files / tts / web-search 接口字段正确；下载与预览返回的 Content-Type 与前端一致 |
| 数据兼容性 | 原库文件与附件迁过来能下载、能解析 |
| 权限正确性 | 私有文件签名 URL 有期限；他人文件不可读 |
| 异常处理 | 伪造 Content-Type 被魔数拦；博查 body.code≠200 被识别为失败；Redis 挂时附件仍能解析 |
| 自动化测试 | 50MB 上传不 OOM；PDF 中文不乱码；解析结果与 Node 版对比；魔数校验测试 |
| 前端验证 | 上传附件、生成报表、播放语音、搜索 全通 |

**DoD**：跑通 = 六类功能全可用；讲清 = 流式落盘为何不能全读内存、七牛签名怎么算、PDF 字体为何必须嵌入；测出 = OOM/乱码/魔数/降级四类测试通过。

---

## 25. 阶段 16：异步任务 / 队列

**里程碑**：M5 ｜ **参考工期**：1.5 周 ｜ **覆盖模块**：queues(519)

### 16.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| asynq 基础 | `[必做]` | Server / Client / Handler / 任务选项 |
| 重试与退避 | `[必做]` | `MaxRetry`、指数退避、重试计数 |
| 唯一性 | `[必做]` | `TaskID` 去重、`Unique` TTL |
| 超时 | `[必做]` | `Timeout`、`Deadline` |
| 保留策略 | `[必做]` | `Retention`（对应 BullMQ 的 removeOnComplete/Fail） |
| 死信 | `[必做]` | 超过重试后进归档队列 |
| 优雅关闭 | `[必做]` | `server.Shutdown()` 等在跑任务 |
| 降级 | `[必做]` | Redis 不可用时的进程内兜底 |

### 16.2 为什么学这些

审阅意见提醒得对：**不要假设换 asynq 后行为一致**。§1.4 已盘点出 4 个队列的真实配置，映射时必须逐项对齐：

| BullMQ 概念 | asynq 对应 | 注意 |
| --- | --- | --- |
| `attempts: 3` | `MaxRetry: 2` | **差 1**：BullMQ 的 attempts 含首次，asynq 的 MaxRetry 不含 |
| `backoff: exponential 3000` | `RetryDelayFunc` | 需自己实现指数退避 |
| `removeOnComplete: 100` | `Retention: 100` | 语义接近 |
| `removeOnFail: 500` | `Retention` + 归档队列 | asynq 失败任务进 archived，需单独清理 |
| `jobId` 去重 | `TaskID` + `Unique` | 语义不同，需验证 |

`[本项目事实]` **原项目没有配置 `limiter`**（已 grep 全库确认，无 limiter / rateLimit / concurrency 配置）。所以不需要"映射 limiter"——若 Go 侧想加限速（比如避免重向量化打爆 Embedding 上游），那是**新增设计**，用 asynq 的 `IsFailure` + 延迟重入队或 worker 内 `semaphore` 实现。

**四个必须照搬的语义**（§1.4）：

1. `workflow-execution` **不重试**（`attempts: 1`）——重试会重复扣费，责任在引擎节点级
2. `chat-file-processing` 的**降级路径**——Redis 挂了附件仍要能用
3. `knowledge-reembed` 的 `retryFailedOnly`——只重试失败 chunk
4. 不同队列的**保留策略不同**——影响 Redis 内存与排障窗口

**本阶段与阶段 8 的衔接**：阶段 8 已定好 `Runner` 接口，这里**只加 worker 适配层**，不改引擎：

```go
// 阶段 16 新增，内部调用阶段 8 的 Runner
func handleExecuteWorkflow(ctx context.Context, t *asynq.Task) error {
    var p ExecutePayload
    if err := json.Unmarshal(t.Payload(), &p); err != nil { return err }
    _, err := engine.Runner.Run(ctx, RunInput{RunID: p.RunID, WorkflowID: p.WorkflowID, Input: p.Input})
    return err   // 返回 nil 才算成功；MaxRetry=0 所以不会重试
}
```

**验收要求**：同步（HTTP 直接调 `Runner.Run`）与异步（worker 调 `Runner.Run`）跑同一个工作流，**结果必须一致**。这是阶段 17 的验收项之一。

### 16.3 对应原 NestJS 代码

| 文件 | 读什么 |
| --- | --- |
| `queues/queues.module.ts` | 三个 processor 的装配 |
| `queues/document-processing/document.processor.ts` | 文档处理全流程、`OnWorkerEvent` 状态回写 |
| `queues/re-embedding/re-embedding.processor.ts` | 重向量化、`retryFailedOnly` 实现 |
| `queues/workflow-execution/workflow.processor.ts` | 异步执行驱动 |
| `chat-files/chat-files.service.ts` 的 `scheduleProcessing` | **降级逻辑**（`withTimeout` 1500ms） |
| `knowledge/documents/documents.controller.ts` 的入队处 | 任务选项（attempts/backoff/removeOn） |
| `knowledge/embedding/embedding-version.controller.ts` 的入队处 | reembed 任务选项 |
| `workflows/workflows.service.ts` 的入队处 | workflow 任务选项（`attempts: 1`） |

### 16.4 Go 侧重写什么

asynq client/server、4 个队列的 handler、重试与退避、幂等、降级、优雅关闭、指标上报。

**必须想清的三件事**：

1. **幂等**：重试时不产生重复数据（业务唯一键 + `ON CONFLICT DO NOTHING`）
2. **超时**：单任务最长多久？超时后状态怎么标？
3. **可观测**：任务卡住怎么发现？（队列深度 + 耗时指标）

| 手写 | AI 生成 |
| --- | --- |
| 重试/退避/幂等策略、降级逻辑、优雅关闭 | handler 样板、任务结构体、指标埋点 |

### 16.5 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 4 个队列全部工作；上传文档自动走完解析链路；换模型触发全量重向量化 |
| 响应格式 | 任务状态字段与原实现一致（前端运行详情页能显示） |
| 数据兼容性 | 迁移中未完成的任务能续跑或明确标记失败 |
| 权限正确性 | 任务只能被其归属者触发与查看 |
| 异常处理 | 超时/失败有明确状态；重试次数与 BullMQ 对齐；Redis 挂时 chat-file 走进程内解析 |
| 自动化测试 | 重复投递只入库一次；`kill -9` 后重启任务能恢复；重试次数与退避时序验证 |
| 前端验证 | 上传文档后进度能推进到完成 |

**DoD**：跑通 = 4 队列全工作；讲清 = asynq 与 BullMQ 的重试语义差异（attempts vs MaxRetry）、幂等如何配合重试、优雅关闭如何等在跑任务；测出 = 幂等/恢复/重试时序三类测试通过。

---

## 26. 阶段 17：数据迁移 / 部署 / 监控 / 验收

**里程碑**：M6 ｜ **参考工期**：2 周

### 17.1 需要学习什么

| 知识 | 标记 | 内容 |
| --- | --- | --- |
| ETL | `[必做]` | 导出 → 转换 → 导入 → 校验 |
| Postgres `COPY` | `[必做]` | 大批量导入、先关约束再建 |
| 多阶段构建 | `[必做]` | 最终镜像 `scratch`/`distroless` |
| 健康检查 | `[必做]` | liveness / readiness 区别 |
| 指标暴露 | `[必做]` | Prometheus 格式、指标命名 |
| 切换演练 | `[必做]` | 停机窗口、回滚路径 |

### 17.2 为什么学这些

- 「独立新库」的代价就在这里，**不能跳过**。迁移丢了字段，前面 16 个阶段的努力全白费
- 切换日只有几分钟窗口，**没演练过的流程一定会出事**
- 没有指标，上线后出问题只能靠用户投诉发现

### 17.3 对应原 NestJS 代码 / 数据

| 对象 | 看什么 |
| --- | --- |
| `prisma/schema.prisma` | 31 模型的字段映射（哪些改了类型/结构） |
| `prisma/migrations/` | 27 个迁移里哪些是数据修复（迁移时可能也要跑一次） |
| `docs/vue3+nestJS/待理清-DocumentChunk遗留向量列与手写迁移.md` | **已知的向量列遗留问题**，迁移时必须处理 |
| 旧库实际数据 | 抽样比对基准 |

### 17.4 Go 侧重写什么

**A. 数据迁移（ETL 完整版）**

1. **导出**：按表 `COPY TO` 或分页 SELECT → NDJSON
2. **转换**：**分类处理，禁止"所有数组向量统一转 vector"**（见下表）
3. **导入**：`COPY FROM` 批量，先关外键与索引，导完再建
4. **校验**：见下
5. **回滚**：旧库保留只读

**转换矩阵（哪类转、哪类不转）**：

| 数据 | 源形态 | 目标 | 处理方式 |
| --- | --- | --- | --- |
| 知识库向量 | 已是 pgvector，**每版本一张物理表**（`EmbeddingVector_<uuid32>`，列 `vector(N)`） | 同构 | **原样搬运，零类型转换**。逐版本 `CREATE TABLE` + `COPY` 表数据，保留 `vectorTable` / `dimensions` / `status` / `isActive`；HNSW 索引随建表语句生成，不迁移索引定义 |
| 记忆向量 | `Memory.embedding Float[]` | `Float[]` | **不转，保持原样**（有意设计，§1.1）。若强行转 pgvector，要为每个用户维度建表，得不偿失 |
| 枚举 | String + 应用层校验 | PostgreSQL 原生 enum | 先扫全表取 distinct 值生成 enum 类型，再 `ALTER ... USING`；**遇到脏值（不在枚举内）先列清单人工确认，不要静默丢弃** |
| Json 字段 | `Json` | `jsonb` | 结构不变，仅类型升级；`null` 与 `{}` 语义要保持一致（原代码可能靠 `null` 判空） |
| 数组字段 | `String[]` 等 | 保留数组 / 关联表 | 默认保留数组；只有需要外键约束或反查的才拆关联表，**拆了就要改查询代码，需登记** |
| 遗留列 | `DocumentChunk.embedding vector(768)` + `dc_embedding_ivf` | **不迁移** | 旧列数据确认已被版本表覆盖后丢弃；迁移前抽样比对两边向量是否同源 |

> 转换矩阵是 ETL 的**唯一依据**。每加一类转换，先在表里加一行并写清"为什么转"，否则到阶段 17 会凭印象改字段。

**五项校验**：

| 项 | 方法 |
| --- | --- |
| 行数 | 逐表 `count(*)` 比对 |
| 用户可登录 | 抽样 20 个账号，旧密码能登进（验证 bcrypt cost） |
| 向量检索 | 抽样 10 个查询，新旧 top3 重合度 > 80% |
| 工作流能跑 | 抽样 10 个已发布工作流，新库能执行 |
| 文件可访问 | 抽样 20 个文件 URL 能打开 |

**B. 部署** — Dockerfile 多阶段、docker-compose（api + worker + postgres + redis）、健康检查、优雅关闭验证、环境变量清单。

**C. 监控（T3 收口）**

| 指标 | 内容 |
| --- | --- |
| 请求 | QPS、P95/P99、错误率（按接口） |
| 数据库 | 连接池使用率、慢查询 |
| 队列 | 各队列深度、任务耗时、失败率 |
| AI | 上游成功率、延迟、Token 消耗 |
| 运行时 | **goroutine 数量**、GC 停顿 |

| 手写 | AI 生成 |
| --- | --- |
| 切换流程与回滚预案、校验脚本逻辑 | ETL 转换代码、Dockerfile、compose、指标埋点 |

### 17.5 性能验收口径（固定条件 + 多指标）

v4 只写"核心接口 P95 ≤ NestJS 版"——**这个条件不成立**，因为没约定测试环境，两边数据量/索引/并发不同，比出来的数字没意义。

**固定条件（七项必须一致）**：

| 条件 | 要求 |
| --- | --- |
| 硬件 | 同一台机器，或同规格容器（CPU/内存限额相同） |
| 数据量 | 同一份数据（ETL 已同步），行数级差不超过 1% |
| 索引 | 两边索引等价（新库补齐后对比 `pg_indexes`） |
| 并发数 | 同一并发梯度（如 10 / 50 / 100） |
| 请求比例 | 同一 mix（读写比、接口分布固定，用同一份压测脚本） |
| AI 上游延迟 | **必须 mock**，固定延迟（否则 LLM 抖动淹没结论） |
| 预热与缓存 | 都跑 5 分钟预热后再采样，Redis 预热状态一致 |

**按场景分层（六类分别出报告，禁止混算成一个 P95）**：

| 场景 | 代表接口 | 主要瓶颈 | 特别要求 |
| --- | --- | --- | --- |
| 普通 CRUD | workspace / workflow 列表、用户信息 | 框架开销、JSON 序列化 | 最能反映"语言与框架"差异，是主对比项 |
| 复杂查询 / 向量检索 | 知识库检索、Dashboard 聚合 | SQL 与索引 | 必须与旧版**同一份数据、同一套索引**；单列 P95 |
| SSE 长连接 | chat 流式、工作流日志流 | 连接数、背压、写阻塞 | 看**首字节时间**与**并发连接数**，不看 QPS |
| 工作流执行 | 触发一次多节点执行 | 调度、并发、上游节点 | 看**端到端耗时**与节点级耗时分布，非 HTTP 延迟 |
| Agent 工具调用 | 助理对话中调工具 | 模型轮次 × 工具耗时 | 必须拆分"模型耗时 / 工具耗时 / 后端开销" |
| 异步任务 | 文档解析、重向量化 | 队列吞吐、worker 并发 | 看**任务吞吐（个/分钟）与积压恢复时间** |

**AI 类请求必须拆两段**：`后端自身耗时`（收到请求 → 发起上游、上游返回 → 写完响应）与 `上游耗时`（模型/工具调用）。只报总耗时会得出"Go 比 NestJS 慢"的错误结论——真相往往是上游抖动。压测时上游一律 mock 固定延迟（见固定条件表），另做一轮真实上游的对照，只用于确认"后端没有额外引入延迟"。

**指标（不能只看 P95）**：

| 指标 | 目的 | 判据 |
| --- | --- | --- |
| P50 | 普通请求延迟 | ≤ 旧版 × 1.1 |
| P95 | 绝大多数请求 | ≤ 旧版 × 1.1 |
| P99 | 极端慢请求 | ≤ 旧版 × 1.2（长尾更容易暴露锁/GC 问题） |
| QPS | 吞吐 | ≥ 旧版 × 0.95 |
| CPU | 计算消耗 | 同 QPS 下 ≤ 旧版 × 1.2 |
| 内存 | 长期稳定 | 24h 后 RSS 增幅 < 20% |
| Goroutine | 泄漏 | 24h 后数量与起始持平（±10%） |
| DB 连接池 | 资源竞争 | 使用率 < 80%，无等待超时 |

> 八项指标**在六类场景下各自取值**，不取全局平均。HTTP 延迟阈值（×1.1 / ×1.2）只适用于普通 CRUD 与复杂查询两类；SSE 看首字节与并发连接、工作流看端到端、异步任务看吞吐，判据按上表"特别要求"另算——**用 QPS 衡量 SSE 或工作流执行是没有意义的**。

**稳定性不能只靠 24h 静置**（静置测不出泄漏和竞争）。至少补三类：

| 测试 | 做法 | 看什么 |
| --- | --- | --- |
| 持续压力 | 中等负载跑 2h 不降速 | QPS 是否衰减、内存是否阶梯上涨 |
| 突发流量 | 10 并发 → 3 秒内打到 200 并发 | 错误率、连接池是否打满、是否雪崩 |
| 依赖故障恢复 | 手动停 Redis / 杀 DB 连接 / 断上游 | 是否降级而非崩溃、恢复后能否自愈 |

### 17.6 如何测试与验收

| 维度 | 本阶段判据 |
| --- | --- |
| 功能完整性 | 前端全流程走通（注册→建工作流→跑→知识库→Agent 对话→平台助理操作界面）；**同步与异步两种执行模式结果一致** |
| 响应格式 | **147 个接口响应格式全部对得上**（口径 §0.8）；前端页面零改动可用 |
| 数据兼容性 | 五项校验全过 + 凭据实际可用（连一次 LLM / 一次 MCP） |
| 权限正确性 | 全量越权用例回归通过 |
| 异常处理 | 依赖宕机（DB/Redis/上游 LLM）时服务降级而非崩溃；恢复后自愈 |
| 自动化测试 | 24h 静置 + 2h 持续压力 + 突发流量 + 依赖故障恢复，四项全过 |
| 前端验证 | 全页面人工走查一遍 |

**DoD**：跑通 = 切换演练成功；讲清 = 完整模块依赖图、每模块职责与关键取舍、**性能数字是在什么条件下测的**、**为什么六类场景不能合并成一个 P95**；测出 = 147 接口响应格式对齐 + 八项指标达标 + 六类场景各有报告 + 四类稳定性测试通过。

---

## 27. 风险登记表

| # | 风险 | 概率 | 影响 | 应对 | 阶段 |
| --- | --- | --- | --- | --- | --- |
| 1 | 文档解析质量不如 Node | 高 | 知识库入库质量下降 | 阶段 0 spike，不达标调 poppler/tika | 0 |
| 2 | DOCX 生成无免费对等库 | 中 | 报表导出受阻 | 模板法（占位符替换） | 0 / 15 |
| 3 | Edge TTS 协议变更 | 中 | 语音功能失效 | 抽象 `TTSProvider` 接口 | 0 / 15 |
| 4 | SSE 帧格式与前端不一致 | 高 | 聊天/工作流界面失效 | 阶段 0 录帧，逐帧比对 | 0 / 6 |
| 5 | 校验行为差异（transform） | 中 | 部分接口前端传参被拒 | 逐接口确认，显式解析 | 2 / 5 |
| 6 | bcrypt cost 不一致 | 中 | 迁移后所有用户登录失败 | 阶段 0 确认 cost，写进配置 | 5 / 17 |
| 7 | 引擎 goroutine 泄漏 | 高 | 长跑后内存爆 | `-race` + goroutine 计数监控 | 8 |
| 8 | MCP 子进程泄漏 | 中 | 进程数暴涨 | 进程组 kill + 定期巡检 | 11 |
| 9 | **架构走样（15 模块 15 种写法）** | **高** | 后期无法维护 | **阶段 3 定宪法 + demo 基准 + code review** | 3 |
| 10 | ETL 数据不一致 | 中 | 字段映射错、迁移丢数据 | 校验和比对 + 抽样人工核对 + **随阶段增量推进（§9.4 E），每批导完立刻跑前端页面** | 0–17 |
| 11 | asynq 与 BullMQ 语义错配 | 中 | 重复执行 / 不重试 | §1.4 盘点表逐项对齐 + 时序测试 | 16 |
| 12 | **凭据解密失败** | 中 | MCP / LLM 全部不可用 | 阶段 0 试解一条真实密文；失败清单 + 人工重录 | 0 / 17 |
| 13 | **SSRF 被 DNS Rebinding 绕过** | 中 | 内网渗透 | 自定义 DialContext 用已校验 IP 建连（§5 T2） | 2 / 8 / 11 |
| 14 | 切换后有损回滚 | 中 | 数据丢失 | 压缩观察窗口 + 明确告知（§2.6） | 17 |
| 15 | 工期低估 | 高 | 中途放弃 | 按里程碑交付，M1 完成就有可用骨架 | 全程 |

---

## 28. 学习资源

**Go 语言**

| 资源 | 用途 | 阶段 |
| --- | --- | --- |
| [A Tour of Go](https://go.dev/tour/) | 官方交互教程，2 天过一遍 | 1 |
| [Go by Example](https://gobyexample.com/) | 按主题查语法，最实用速查 | 1–2 |
| [Effective Go](https://go.dev/doc/effective_go) | 惯用法，写完第一版后回看 | 2–3 |
| **《100 Go Mistakes》** | **最有价值的一本**，覆盖 §10.3 所有陷阱 | 1–8 |
| 《Go 语言圣经》 | 系统深入，并发章节必读 | 1–2 |
| [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | 代码风格自查 | 2–3 |
| [Standard Go Project Layout](https://github.com/golang-standards/project-layout) | 目录结构参考（不必全照抄） | 2 |
| [Go 并发模式](https://go.dev/blog/pipelines) | pipeline、fan-out/fan-in | 8 |

**后端专题**

| 资源 | 用途 | 阶段 |
| --- | --- | --- |
| [pgx 示例](https://github.com/jackc/pgx/tree/master/examples) | 连接池、COPY、事务 | 2 |
| [sqlc 文档](https://docs.sqlc.dev/) | 查询注解、类型映射 | 2–4 |
| [chi 文档](https://github.com/go-chi/chi) | 中间件链 | 2 |
| [Use The Index, Luke](https://use-the-index-luke.com/) | **索引与 SQL 性能，阶段 4 必读** | 4 |
| [PostgreSQL 索引类型](https://www.postgresql.org/docs/current/indexes-types.html) | B-Tree/GIN/GiST | 4 |
| [pgvector README](https://github.com/pgvector/pgvector) | HNSW 参数、距离算子 | 4、9 |
| [asynq 文档](https://github.com/hibiken/asynq/wiki) | 重试、幂等、优雅关闭 | 16 |
| [mark3labs/mcp-go](https://github.com/mark3labs/mcp-go) | MCP 三种传输参考 | 11 |
| [Go 官方博客：Profiling](https://go.dev/blog/pprof) | pprof 实战 | 8、17 |
| [OWASP SSRF 防护](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) | SSRF 校验清单 | 11 |

**项目内文档（比外部资料更重要）**

`docs/vue3+nestJS/后端代码逻辑/` 12 篇 —— 原实现权威说明，每阶段开工前先读对应篇章。

---

## 29. 进度追踪

每完成一项打勾。**7 维验收全绿才算完成。**

### M0 准备（10 项，全绿才进 M1）

- [ ] 建立独立 Go 后端仓库（含 `Makefile` / `docker-compose.yml` / `sqlc.yaml`）
- [ ] 通读 `docs/vue3+nestJS/后端代码逻辑/` 12 篇，标出自己不确定的地方
- [ ] 起 NestJS + 真 Postgres + 真 Redis，跑通
- [ ] **响应样本**：auth / workspaces / workflows 三模块各抓 3 条（成功 / 401 / 业务异常），原样存 `testdata/samples/`
- [ ] Spike：PDF / DOCX / XLSX 解析（含结论判定，不强行通过）
- [ ] Spike：Edge TTS
- [ ] 录制并分析 SSE 帧（agent + workflow）
- [ ] PostgreSQL 新库初版设计（`0001_init.sql` 空库跑通，含向量版本化方案）
- [ ] User / Workspace / WorkspaceMember / Workflow 的最小 ETL + **试解一条真实密文**
- [ ] 阶段 0 风险与技术决策文档（三个 spike 结论 + 最高风险模块）

### M1 底座

- [ ] 阶段 1：最小语法集 + 并发练习
- [ ] 阶段 1：并发任务系统验收（`-race` 干净）
- [ ] 阶段 2：chi + 中间件链
- [ ] 阶段 2：统一错误复刻（逐字段比对）
- [ ] 阶段 2：pgx + goose + sqlc + redis 接通
- [ ] 阶段 2：优雅关闭（顺序正确）
- [ ] 阶段 2：**Walking Skeleton 全通（含测试）**
- [ ] 阶段 3：`internal/modules/demo` + `docs/架构约定.md`
- [ ] 阶段 3：service 能脱离数据库单测
- [ ] 阶段 3：模块依赖图无循环
- [ ] 阶段 4：4 个索引实验 + 2 个锁实验
- [ ] 阶段 4：10 条真实查询走索引
- [ ] 阶段 4：连接池参数有依据

### M2 业务主干

- [ ] 阶段 5：Auth（bcrypt cost 对齐）
- [ ] 阶段 5：User / Permission / API Key（哈希存储）
- [ ] 阶段 5：Workspace / Members / Friends
- [ ] 阶段 5：限流（原项目无，新增）
- [ ] 阶段 6：llm-config
- [ ] 阶段 6：Provider 抽象 + 4 种类型（含合并规则）
- [ ] 阶段 6：Chat 流式 + 心跳 + 取消
- [ ] 阶段 6：reasoning 三套命名兜底
- [ ] 阶段 7：Workflow CRUD + 版本 + 发布
- [ ] 阶段 7：jsonb 画布 + 未知节点透传 + 并发保存保护

### M3 核心引擎

- [ ] 阶段 8：拓扑排序 + 环检测
- [ ] 阶段 8：并行调度 + 并发度控制
- [ ] 阶段 8：context 取消传播
- [ ] 阶段 8：8 种节点执行器
- [ ] 阶段 8：运行日志 + 状态机
- [ ] 阶段 8：泄漏测试 + http 节点 SSRF 测试
- [ ] 阶段 9：文本切分
- [ ] 阶段 9：版本化物理表（动态建表 + 表名白名单）
- [ ] 阶段 9：pgvector + HNSW
- [ ] 阶段 9：混合检索 + 熔断降级
- [ ] 阶段 9：重向量化 + `retryFailedOnly` + 断点续跑
- [ ] 阶段 9：版本原子切换 + 共存期路由

### M4 智能体

- [ ] 阶段 10：Agent Loop + 终止条件
- [ ] 阶段 10：推理/正文双通道 SSE
- [ ] 阶段 10：trail 落库
- [ ] 阶段 11：MCP stdio 传输
- [ ] 阶段 11：MCP sse / streamable-http
- [ ] 阶段 11：**统一 SSRF（含 DNS）**
- [ ] 阶段 11：工具聚合 + 凭据加密
- [ ] 阶段 12：Prompt 四段式
- [ ] 阶段 12：记忆召回 + 熔断降级
- [ ] 阶段 12：异步沉淀 + 冷却

### M5 平台与外围

- [ ] 阶段 13：`ensure` 幂等
- [ ] 阶段 13：19 个业务工具
- [ ] 阶段 13：安全红线五项
- [ ] 阶段 13：Dashboard 聚合（Token 记 0 口径）
- [ ] 阶段 14：指令生命周期 + 长轮询
- [ ] 阶段 14：5 个 UI 工具 + 8 个执行器联调
- [ ] 阶段 14：业务表 checksum 不变测试
- [ ] 阶段 15：上传 + 七牛 + 魔数校验
- [ ] 阶段 15：Excel / DOCX / PDF 生成（含中文字体）
- [ ] 阶段 15：6 种格式解析落地
- [ ] 阶段 15：TTS
- [ ] 阶段 15：联网搜索（博查 body.code 判定）
- [ ] 阶段 15：桌宠协议
- [ ] 阶段 16：4 个队列（含 chat-file 降级路径）
- [ ] 阶段 16：重试语义与 BullMQ 对齐
- [ ] 阶段 16：优雅关闭 + 崩溃恢复

### M6 交付

- [ ] 阶段 17：ETL 完整版
- [ ] 阶段 17：五项迁移校验全过
- [ ] 阶段 17：切换演练一次
- [ ] 阶段 17：Docker 镜像 + compose
- [ ] 阶段 17：监控指标接入
- [ ] 阶段 17：147 接口响应格式全部对齐（前端零改动可用）
- [ ] 阶段 17：24h 稳定性测试
- [ ] 阶段 17：能画完整模块依赖图并讲清

---

## 附录 A：每日学习方法（2–3 小时怎么分配）

固定节奏，减少决策成本：

| 时段 | 时长 | 做什么 |
| --- | --- | --- |
| 读原代码 | 30 min | 打开本阶段「对应原 NestJS 代码」表里的文件，只读不改，画出数据流 |
| 学知识 | 30 min | 本阶段「需要学习什么」里的 `[必做]` 项，只学一个概念 |
| 写代码 | 60 min | 手写清单里的东西。**卡住超过 15 分钟就去看文档，不要硬扛** |
| 测试验证 | 20 min | 跑 `go test -race` + 对照响应样本看字段，记录失败项 |
| 写笔记 | 10 min | 用一句话回答"今天这个东西解决了什么 LUMOBI 的问题" |

三条纪律：

1. **每天必须让代码跑起来一次**，哪怕只是 `go build` 通过。长期停在"读"的状态会失去节奏
2. **每周五做一次 7 维验收自检**，没过就不进入下一阶段
3. **遇到"这个设计好像不对"的直觉，停下来记录**，不要带着疑问往下写。疑问通常在 2–3 天后会变成 bug

---

## 附录 B：迁移检查表（每模块复用）

每个模块切换前逐项勾选，全绿才算迁移完成：

**代码层**

- [ ] 原模块所有 Controller 路由都有对应 Go 路由（对照 `grep -c "@Get\|@Post\|@Put\|@Patch\|@Delete"`）
- [ ] 原模块所有 DTO 字段都有对应 struct 字段与 validate tag
- [ ] 原模块所有 Service 公开方法都有对应实现（对照 service 的 public 方法列表）
- [ ] 原模块的 Guard / 权限判断都在 service 层有对应 `assertOwns*`
- [ ] 原模块的定时/异步逻辑都有对应 worker 或 goroutine

**行为层**

- [ ] 响应格式：成功分支字段与样本逐项对得上
- [ ] 响应格式：401 / 403 / 404 / 400 分支结构与样本一致
- [ ] 错误 message 文案逐字一致（含中文标点）
- [ ] 分页参数与返回结构一致（`page`/`pageSize`/`total` 字段名）
- [ ] 时间格式一致（ISO8601 带 Z）

**数据层**

- [ ] 该模块涉及的表已完成 ETL 迁移
- [ ] 行数与校验和一致
- [ ] 外键关系完整（无孤儿记录）
- [ ] 抽样 10 条记录人工核对

**前端层**

- [ ] 该模块对应的 Vue 页面全部功能可用
- [ ] 列表、详情、新建、编辑、删除 五个基本操作走通
- [ ] 错误提示文案与原来一致（用户感知不到换了后端）

**收尾**

- [ ] 7 维验收表填完且全绿
- [ ] 回滚方案写清楚（这个模块出问题怎么退）
- [ ] 本模块踩的坑记入 `docs/架构约定.md`

---

## 附录 C：模块 → 阶段映射（防遗漏）

| 模块 | 行数 | 阶段 |
| --- | --- | --- |
| common | 292 | 2、3 |
| prisma | 33 | 0 |
| auth | 283 | 5 |
| workspaces | 360 | 5 |
| friendship | 332 | 5 |
| llm-config | 1,127 | 6 |
| ai | 1,492 | 6 |
| workflows（管理） | ~1,500 | 7 |
| workflows（引擎） | ~1,500 | 8 |
| knowledge | 2,349 | 9 |
| agent | 3,096 | 10 |
| skill | 300 | 11 |
| mcp | 3,913 | 11 |
| persona | 947 | 12 |
| memory | 1,115 | 12 |
| assistant | 1,310 | 13 |
| platform-tools（业务） | ~4,800 | 13 |
| dashboard | 918 | 13 |
| platform-tools（UI） | ~500 | 14 |
| files | 2,785 | 15 |
| chat-files | 1,737 | 15 |
| storage | 394 | 15 |
| tts | 370 | 15 |
| web-search | 347 | 15 |
| desktop-pet | 248 | 15 |
| queues | 519 | 16 |
| **合计** | **32,594** | **全部覆盖** |

## 附录 D：审阅意见采纳对照

| # | 意见 | 处理 | 说明 |
| --- | --- | --- | --- |
| 1 | 阶段 6 后缺正文、只有 12 阶段 | ❌ **不成立** | 当前文档 18 阶段（0–17）全部有正文。审阅看的是 v1（已在 v2 修复） |
| 2 | 缺独立架构设计阶段 | ✅ **采纳** | 阶段 3 + §3 架构基线 + `demo` 基准模块 + 反面清单 |
| 3 | 数据库学习不够深 | ✅ **采纳** | 阶段 4，含索引/锁/EXPLAIN/JSONB/pgvector/连接池 + 4 实验 + 10 查询 |
| 4 | 测试/安全/监控没贯穿 | ✅ **采纳** | 三条贯穿轨道 T1/T2/T3，每阶段有落地检查点 |
| 5 | 验收标准不够具体 | ✅ **采纳** | §0.8 统一 7 维验收表，每阶段填一张 |
| 6 | 每阶段应统一五栏 | ✅ **采纳** | §0.6 定义五栏，全部 18 阶段已按此重写，并补真实文件路径 |
| 7 | pgvector 不要等到 RAG 才学 | ✅ **采纳** | 阶段 4 就学（建表时定维度与索引类型） |
| 8 | BullMQ 不要假设一比一复刻 | ✅ **采纳并盘点** | §1.4 逐个读源码得到 4 队列真实配置；阶段 16 给出 asynq 映射差异表（含 `attempts` vs `MaxRetry` 差 1） |
| 9 | Workflow Engine 与 Agent Runtime 分开 | ✅ **采纳** | §4 四引擎边界表（Engine/Agent/Skill/MCP 六维对比 + 允许的调用关系） |
| 10 | 目录结构示例 | ✅ **采纳并调整** | §6，用 `modules/` + `infrastructure/` + `shared/`；不用 `pkg`（语义模糊） |
| 11 | 加每日学习方法、阶段验收表、迁移检查表 | ✅ **采纳** | 附录 A / §0.8 / 附录 B |
| 12 | 技术选型用 Gin + GORM | ⚠️ **部分不采纳** | 改 chi + sqlc，理由见 §7.1/§7.2。若坚持 Gin/GORM，架构不变，但复杂查询必须落原生 SQL |
| 13 | Strangler 渐进迁移 | ⚠️ **部分不采纳** | 与「独立新库」互斥，改 §2.6 方案 A（ETL 同步 + 切换日转写） |
| 14 | 保留原 12 阶段主体顺序 | ⚠️ **部分调整** | 主体保留，插入阶段 3、4，并拆分平台工具为 13、14（5,291 行一个阶段装不下） |
| 15 | Code 节点沙箱 | ❌ **不适用** | 本项目无 Code 节点（8 种已核实）；真风险是 http 节点 SSRF + MCP 子进程 |

## 附录 E：v4 → v5 变更与审阅采纳对照

> **注**：本附录的 E.1 第 1、2 项（双跑三种模式、归一化契约比对）**已在 v6 删除**，保留仅作历史记录。当前验收口径见 §0.8 与 §5 T1，变更说明见附录 H。

### E.1 七个工程边界问题

| # | 问题 | 处理 | 改动位置 |
| --- | --- | --- | --- |
| 1 | 双跑对照不能把同一请求打两边 | ✅ **采纳** | §5 T1 改为三种模式（只读 / 隔离写入 / 录制回放）+ 禁止真实不可逆外部操作 |
| 2 | "逐字节一致"与归一化自相矛盾 | ✅ **采纳** | §0.8 改为"归一化后结构化契约"，给出"必须一致 / 允许不同"对照表；§0.2、§2.1 同步改口径 |
| 3 | pgvector 需版本化，不能固定 `vector(N)` | ✅ **采纳，且发现原项目已实现** | 新增 §4.4 E（照搬 `vectorTable` 每版本一张物理表）；阶段 9 检索 SQL 改为动态表名 + 白名单校验 |
| 4 | 阶段 8 依赖阶段 16 的队列 | ✅ **采纳** | 阶段 8 只做同步 + 先定 `Runner` 接口；阶段 16 只加 worker 适配；阶段 17 验证两模式一致 |
| 5 | SSRF 需防 DNS Rebinding | ✅ **采纳** | T2 新增完整防护表（自定义 `DialContext` 用已校验 IP、全部 IP 校验、IPv4-mapped、重定向重校验、代理绕过）+ Go 代码示例；提前到阶段 2 建 `netguard` |
| 6 | ETL 要随阶段增量 + 密钥迁移 | ✅ **采纳** | 阶段 0 新增任务 E（11 阶段增量表）、任务 F（凭据迁移五项问题 + 必须实连验证）；风险表加"凭据解密失败" |
| 7 | 性能验收条件不统一、只看 P95 | ✅ **采纳** | 新增 §17.5：七项固定条件 + 八项指标 + 四类稳定性测试（静置/压力/突发/故障恢复） |

### E.2 五处细节修正

| 位置 | 修正 |
| --- | --- |
| 阶段 16 | 删除"BullMQ limiter 映射"行——**已核实原项目无 limiter**；改为"若需限速属新增设计" |
| §2.4 | spike 的"1 天"改为"限制投入不限结论"，允许三种结论（可行 / 可行有前提 / 不可行），禁止强行判定通过 |
| §2.5 | 补 down 迁移说明：生产以向前修复为主，**down 撤不回已删数据**，回滚预案 ≠ down |
| §2.6 | 补回滚真相：切换后新库写入**回不去**旧库；分"未接受写/已接受写"两种，明确有损窗口与压缩办法 |
| 阶段 8 | 补单节点失败语义：同层并行节点跑完、下游 `SKIPPED`、无关分支继续、整体 `FAILED`、部分输出保留、错误靠 `RunFailures` 不靠 panic |

### E.3 额外发现（审阅未提，但顺手修了）

| 项 | 说明 |
| --- | --- |
| SSE 超时例外 | 阶段 2 中间件链的 `Timeout` 不能套到 SSE 上，否则长连接被切断且本地测不出。改为按路由组分别设超时 |
| 三处事实纠正 | ① 知识库**早已用 pgvector**（v4 说成 `Float[]` 应用层余弦，错）② `Memory.embedding Float[]` 是**有意设计**，不要改 ③ **MCP 命令白名单已存在**（`MCP_STDIO_ALLOWED_COMMANDS`） |
| M0 清单对齐 | 改为 12 项（v6 又精简为 10 项），含"试解一条真实密文" |

### E.4 学习路线结论

审阅建议"不建议再大幅调整 18 阶段顺序"——**采纳，本轮未改动任何阶段的顺序与编号**。新增的只是 §0.7 六步学习闭环（读原实现 → 学知识 → 自己设计 → AI 辅助 → 独立解释 → 响应格式与前端验证），用于约束动作顺序，不改变阶段结构。

**本版定位：正式实施基线。** 后续不再为"计划本身"反复迭代，遇到设计问题在实际编码与测试中迭代。

---

## 附录 F：v5 → v5.1 勘误对照

v5.1 是**勘误补丁**，不改阶段划分、不改技术选型、不改路线。

### F.1 六处修正

| # | 问题 | 处理 | 改动位置 |
| --- | --- | --- | --- |
| 1 | 阶段 1 写 1 周，但内容是语法 3–5 天 + 并发 3–4 天，不含练习 | ✅ **采纳** | 阶段头改为 **1.5–2 周**（语法 + 并发 + 练习与独立验收三段）；§8 阶段地图同步；补"为何不压缩"说明 |
| 2 | 阶段 9 知识清单漏了版本管理这一组 | ✅ **采纳** | §9.1 新增 4 行（版本生命周期 / 动态物理表 / 共存期路由 / 重算进度与恢复），pgvector 行补"维度与索引绑定"；§9.4 新增"五个实现重点"表；DoD 补两条 |
| 3 | 阶段 13/14 工具数量口径混用（24 / 19 / 24） | ✅ **采纳** | §13.1 明确"注册表最终 24，本阶段只做 19"；§13.4 加与阶段 14 的边界；§14.4 加"合计 24"；DoD 改为 19 |
| 4 | 性能只给一个总 P95，AI 请求上游延迟淹没结论 | ✅ **采纳** | §17.5 新增"六类场景分别出报告"表 + AI 请求拆分后端耗时/上游耗时 |
| 5 | 阶段 17 写 `Float[]`→`vector`，会把 Memory 也转掉 | ✅ **采纳** | §17.4 第 2 步改为**转换矩阵**（知识库零转换 / Memory 不转 / 枚举 / Json / 数组 / 遗留列六类分别规定） |
| 6 | §0.2 说"不劣于 NestJS"，§17.5 实际允许 ×1.1/×1.2/×0.95 | ✅ **采纳** | §0.2 性能行直接写出阈值并注明"按场景分别统计" |

### F.2 一处不成立（审阅看的是旧内容）

| 审阅说法 | 实际 |
| --- | --- |
| 阶段 9 仍写"原知识库 `Float[]` + 应用层余弦全表扫"、§9.4 用单表 `document_chunks` 示例 | **v5 已修正**：§9.2 明写"不是引入 pgvector，而是照搬已有设计 + 清掉遗留"，§9.4 的 SQL 已是 `<vectorTable>` 动态表名 + 白名单校验，并注明"表名不能参数化"。审阅看到的应是 v4 内容 |

不过它建议的"版本创建/切换/归档、共存期路由、重算恢复"这几点在 §9.1 清单里**确实没有单列**，已按 F.1 第 2 项补入。

### F.3 未改动（明确不做）

- 不加阶段、不改编号、不改顺序
- 不换技术选型（chi / sqlc / goose / asynq 维持）
- 不重写任何章节正文，只做定点修改
- 不引入新的验收维度（仍是 7 维 + §17.5 性能口径）

---

## 附录 G：v5.1 → v5.2 收尾修正（冻结）

### G.1 三处修正

| # | 问题 | 处理 | 改动位置 |
| --- | --- | --- | --- |
| 1 | 阶段 4 遗留旧描述："知识库检索要从全表算余弦改成索引查询"、`embedding.service.ts` 是"应用层余弦检索" | ✅ **采纳，并发现 §4.3 文件指错了** | §4.2 场景行改为"已走 pgvector，要学的是执行计划与索引选择"，另加"维度与索引绑定""Memory 才是应用层余弦"两行；§4.3 改为指向真实实现：`vector/vector-store.service.ts`（`<=>` 查询）、`retrieval/knowledge-retrieval.service.ts`（版本路由与多 KB 归并）、`embedding/embedding-version.service.ts`（DDL 与状态机），并注明 `embedding.service.ts` **只做 embedding 调用与计费，不含检索** |
| 2 | 阶段 9 的"新文档走新版本"会导致切换前查不到新文档；"只命中一张表"表述不准确 | ✅ **采纳，改为唯一自洽顺序** | §9.1 拆成"写入与检索路由""切换前的覆盖率门槛"两行；§9.4 第 3 点改为**写 active 表 + 登记新版本 + 切换前补漏**，并补"为什么不能新文档直接写新版本"与"激活事务四步"；§4.4 E 的四条约束加"写入落 active 版本" |
| 3 | §0.2 的性能阈值没写适用范围 | ✅ **采纳** | §0.2 表下加一句：P50/P95/P99 与 QPS 仅适用普通 CRUD 与复杂查询；其余四类按 §17.5 专项指标 |

### G.2 顺带核实纠正的三处事实（v5.1 写错）

| 项 | v5.1 写的 | 实际代码 |
| --- | --- | --- |
| 物理表名 | `chunk_embedding_<hash>`，白名单 `^chunk_embedding_[a-f0-9]{8}$` | `EmbeddingVector_${versionId.replace(/-/g,'')}`，即 `EmbeddingVector_<uuid32>`；白名单应为 `^EmbeddingVector_[0-9a-f]{32}$` |
| 表结构 | `chunk_id uuid` + `embedding vector(N)` | `"chunkId" TEXT` PK → `DocumentChunk(id) ON DELETE CASCADE` + `"embedding" vector(N)`；索引名 `hnsw_<table>` |
| 检索 SQL 过滤 | `WHERE c.document_id = ANY($2)` | `WHERE d."knowledgeBaseId" = ANY($2::text[])`（经 `DocumentChunk → Document` 关联），并带距离阈值 `<= $3` |

另外补了一条原实现的关键注释：**这张动态表刻意不放进 Prisma schema，避免被 migrate 误删**。Go 侧同理——sqlc 只声明静态表，动态版本表用 `pgx` 手写查询。

### G.3 冻结声明

- 本版为**冻结版**，不再因审阅意见修改文档结构
- 后续只在两种情况更新：① 某阶段实际开工时发现设计不可行 ② 响应格式与前端实际需求不符
- 更新方式：只改对应阶段小节 + 在该阶段末尾追加一行"实施记录（日期 / 变更 / 原因）"，不改全局
- **注**：G.3 的冻结在 v6 被主动解除一次（删除双跑体系），见附录 H

### G.4 冻结后文字勘误（不影响方案）

| 位置 | 原文 | 改为 |
| --- | --- | --- |
| §0.4 任务 D | ETL 最小版迁 **3 张表**（user / workspace / workflow） | **4 张表**（User / Workspace / **WorkspaceMember** / Workflow），与 §0.5、阶段 0 验收表一致；补一句"少了 WorkspaceMember，403 分支就验不了" |
| §29 M0 清单 | 标题写 **11 项**，实际列了 12 条 | 标题改 **12 项** |

---

## 附录 H：v5.2 → v6 范围收缩（删除双跑对照）

**决策**：前端保持不变，后端用 Go 全部重写。验收只看「响应格式正确 + 前端页面可用」，不追求实现一致，也不再建对照框架。

### H.1 删除了什么

| 删除项 | 原位置 | 原因 |
| --- | --- | --- |
| `contract/` 目录（runner / diff / cases） | §6 目录结构 | 框架投入大于收益；前端页面本身就是验收器 |
| M1/M2/M3 三种对照模式 | §5 T1 | 写操作双打会污染数据，规避成本高；而只读部分用响应样本即可覆盖 |
| 归一化规则（id/timestamp/jwt/signed-url） | §0.8、§5 T1 | 没有 diff 就不需要归一化 |
| DB checksum 副作用比对 | §5 T1 | 同上 |
| 阶段 0「任务 A：双跑对照框架」 | §9.4 | 改为「响应样本采集」 |
| `LUMOBI-平台需求基线.md` | docs/vue3+go/ | 与本文 §1/§2 重复；用户要求删除 |
| M0 的 2 个对照项 | 附录 C | M0 从 12 项精简为 10 项 |

### H.2 保留了什么（这些不能省）

| 保留项 | 位置 | 为什么不能删 |
| --- | --- | --- |
| 响应样本（每模块 3 条：成功 / 401 / 业务异常） | §9.4 任务 A、`testdata/samples/` | 前端不改，字段长什么样只能从旧接口取；读 DTO 猜会错（`passwordHash` 是否漏、日期是字符串还是毫秒数） |
| Go 侧接口测试（`httptest` 断言字段/类型/状态码/错误形状） | §5 T1 | 这是唯一能自动回归的手段，不依赖旧后端 |
| 前端走查 | §0.8、每阶段验收 | 最便宜也最真实 |
| SSE 帧录制与分析 | 阶段 0 任务 B | 事件名与顺序是硬契约，前端解析器按名分发 |
| ETL 与数据迁移 | §2.6、阶段 0 任务 D/E/F、阶段 17 | 数据不丢与实现一致无关，仍是硬约束 |
| 性能验收（六类场景） | §17.5 | 与对照测试无关 |

### H.3 验收口径的变化

| 维度 | v5.2 | v6 |
| --- | --- | --- |
| 响应格式 | 归一化后与旧后端逐字段 diff | 与响应样本对照 + `httptest` 断言 |
| 判断依据 | 自动化 diff 报告 | 字段集合/类型/状态码/错误结构 + 前端页面可用 |
| 阶段 0 产出 | 可运行的对照框架 | 一堆 JSON 样本 + 3 个 spike 结论 |
| 7 维验收表的第 2 维 | 「API 兼容性」 | 改名「响应格式」，判据改为"与样本一致" |

### H.4 仍然要守的纪律

- **外部副作用一律 mock**：LLM、Embedding、邮件、第三方写入、生产对象存储。不因为"只跑一次"就真打
- **错误分支不能省**：只做 200 的模块，上线后 toast 会乱
- **147 这个数字仍是覆盖清单**：路由一条都不能少，只是不再要求逐字段 diff

### H.5 对工期的影响

| 项 | 变化 |
| --- | --- |
| 阶段 0 | 1 周 → **2–3 天**（不再搭框架，只抓样本） |
| 每阶段验收 | 省去 diff 调试，改为对照样本 + 页面走查，**每阶段省 0.5–1 天** |
| 总计 | 约省 **1–2 周**（相比 8–9 个月可忽略，但前期启动更快） |

