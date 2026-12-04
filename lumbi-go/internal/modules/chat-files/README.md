# chat-files —— 阶段 15

对应旧代码：`backend/src/chat-files/`。

队列 `chat-file-processing`：attempts 2、exponential 2000ms；入队超时 1500ms 或 Redis 不可用时**降级为进程内解析**——这是可用性设计，不是偶然，必须保留。
