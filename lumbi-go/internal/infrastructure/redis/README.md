# redis —— 阶段 2/4

go-redis v9 客户端封装：连接池、超时、context 传播统一在这里配置。

注意 chat-file 队列的降级路径：Redis 不可用时附件解析要退回进程内，不能整个聊天不可用。
