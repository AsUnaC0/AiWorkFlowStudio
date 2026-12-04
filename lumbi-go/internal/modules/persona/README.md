# persona —— 阶段 12

对应旧代码：`backend/src/persona/`。

Prompt 四段式：平台职责 → 人格 → 记忆片段 → 动态上下文，前后加 `PERSONA_BOUNDARY`。人格从数据库读，不读常量；旧人格升级只覆盖未修改过的账号。
