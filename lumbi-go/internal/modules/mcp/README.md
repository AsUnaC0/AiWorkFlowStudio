# mcp —— 阶段 11

对应旧代码：`backend/src/mcp/`。

支持 stdio / sse / streamable-http 三种传输；stdio 沿用白名单 `MCP_STDIO_ALLOWED_COMMANDS`，禁 shell 解释、进程组隔离、超时 kill。

凭据加密存储，对外只回 `hasCredentials` + 掩码；SSRF 用 `shared/netguard`，与原项目两套不一致的实现统一成一套。
