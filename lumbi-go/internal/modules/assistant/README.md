# assistant —— 阶段 13

对应旧代码：`backend/src/assistant/`。

平台助理判据是 `isSystem && isDefault`，`ensure(userId)` 必须幂等（每用户一条，并发冲突回读）。
依赖方向单向：Agent → Assistant → PlatformTools，不能反过来。
