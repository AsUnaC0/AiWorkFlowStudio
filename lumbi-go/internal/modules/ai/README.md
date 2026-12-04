# ai —— 阶段 6

对应旧代码：`backend/src/ai/`。

流式返回要区分正文与推理（reasoning）两种 chunk；模型调用记录统一从 AI service 出口写入，流式无 usage 时 Token 记 0，Dashboard 用调用次数兜底。
