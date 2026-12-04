# agent —— 阶段 10

对应旧代码：`backend/src/agent/`。

Agent Runtime 与 Workflow Engine 是两套东西：模型驱动、按轮次（Turn）推进、工具失败回灌给模型继续；终止条件为不再调工具/最大轮数/预算耗尽。

SSE 按事件名分发，推理与正文双通道；`trail` 全文落 ChatMessage。可以调 Workflow / Skill / MCP 工具。
