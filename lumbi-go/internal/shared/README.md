# internal/shared —— 跨模块共享

只放**纯数据与纯函数**，不放业务规则、不放数据库客户端。

| 目录 | 用途 | 启用阶段 |
| --- | --- | --- |
| `apperr/` | 统一错误类型 + HTTP 映射（对齐 `AllExceptionsFilter`） | 2（骨架已实现） |
| `middleware/` | RequestID / Recoverer / Logger / CORS；阶段 2 补 RealIP / Timeout / Auth | 2（骨架已实现 4 项） |
| `pagination/` | 列表分页参数与响应结构 | 5 |
| `netguard/` | 统一 SSRF 防护：解析后校验全部 IP、用已校验 IP 建连、禁跟随重定向 | 2（建），8/11 复用 |

**为什么不用 `internal/pkg`**：`pkg` 语义模糊（可复用 vs 杂项），`shared` 更准确。
