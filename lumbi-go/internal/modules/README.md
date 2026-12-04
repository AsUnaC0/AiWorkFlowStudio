# internal/modules —— 业务模块

一个目录一个模块。每个模块固定六件套（只有一个实体时可合并 `model.go` / `dto.go`，但三层不能省）：

```text
<module>/
├── handler.go       只解析请求、调 service、序列化、错误映射；不 import pgx
├── service.go       业务规则、事务边界、Repo 接口（消费方定义）；不 import net/http
├── repository.go    只执行 SQL、行→领域对象；不自己 Begin/Commit
├── model.go         领域模型（无 json/db tag）
├── dto.go           请求/响应结构 + validate tag（字段以 testdata/samples 为准）
└── routes.go        路由注册 + New(...) 装配函数；main.go 不堆路由
```

模块间只走 **service 公开方法**，禁止 import 别人的 repository；出现循环依赖即设计错误。

| 模块 | 阶段 | 对应旧代码 |
| --- | --- | --- |
| demo | 3（模板） | 无，先做 CRUD 基准 |
| auth / user / workspace / friendship | 5 | `backend/src/auth`、`workspaces`、`friendship` |
| llm-config / ai | 6 | `backend/src/llm-config`、`ai` |
| workflow | 7（管理）/ 8（引擎） | `backend/src/workflows` |
| knowledge | 9 | `backend/src/knowledge` |
| agent | 10 | `backend/src/agent` |
| skill / mcp | 11 | `backend/src/skill`、`mcp` |
| persona / memory | 12 | `backend/src/persona`、`memory` |
| assistant / platform-tools / dashboard | 13（UI 工具 14） | `backend/src/assistant`、`platform-tools`、`dashboard` |
| files / chat-files / storage / tts / web-search / desktop-pet | 15 | `backend/src/files` 等 |
