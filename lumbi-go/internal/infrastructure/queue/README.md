# queue —— 阶段 16

asynq client/server 封装，映射旧项目 4 个队列的真实语义（不是假设一比一）：

| 队列 | attempts | backoff | 特殊行为 |
| --- | --- | --- | --- |
| document-processing | 3 | exp 3000ms | 上传后自动入队 |
| knowledge-reembed | 2 | exp 5000ms | `retryFailedOnly` 只重试失败 chunk |
| workflow-execution | **1** | 无 | 引擎自己有节点级重试，队列层不重试 |
| chat-file-processing | 2 | exp 2000ms | Redis 挂了降级为进程内解析 |

`removeOnComplete/removeOnFail` 映射到 asynq 的 Retention；优雅关闭、幂等、超时、死信都在这里处理。
