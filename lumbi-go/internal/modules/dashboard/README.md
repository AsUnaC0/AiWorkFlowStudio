# dashboard —— 阶段 13

对应旧代码：`backend/src/dashboard/`。

统计口径：模型调用次数来自唯一写入口；流式请求没有 usage，Token 记 0，用 `calls` 兜底展示，不要伪造 token 数。
