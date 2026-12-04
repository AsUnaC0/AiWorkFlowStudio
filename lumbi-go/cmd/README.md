# cmd —— 两个可执行入口

- `api/`：HTTP 服务；装配 + 启动 + 优雅关闭。
- `worker/`：异步任务；阶段 16 接 asynq，和 api 共用 `internal/modules` 的 service。

规则：`main` 包不写业务。依赖注入全部在构造函数里显式完成，不用全局变量（logger 例外），禁止 `init()` 里做 IO。
