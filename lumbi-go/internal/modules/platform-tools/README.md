# platform-tools —— 阶段 13（19 个业务工具）/ 14（5 个 UI 工具）

对应旧代码：`backend/src/platform-tools/`。

注册表最终 24 个工具，但阶段 13 只注册 19 个业务工具；阶段 14 把 5 个 UI 工具挂进同一注册表，合计 24。UI 工具 `meta.audit = false`。

安全红线：userId 只来自 JWT；workspaceId 二次校验；llmModelId 过归属校验；`create_mcp_server` 不收密钥；审计参数脱敏用子串正则（不能只匹配字段名）。
