# internal/platform —— 装配根

**只做生命周期装配，不写业务。** 这里认识所有层，业务模块之间不互相 `new`。

- `config/`：环境变量 → 强类型配置；不用 Viper，不用 `init()`。
- `server.go`：现在用 `net/http` 起最小骨架；阶段 2 换成 chi 路由组。
- `cmd/api/main.go`：启动顺序 `config → logger → db → redis → client → repo → svc → handler → router → http.Server`，关闭严格反向。

阶段 2 把 `WithTx`、`apperr`、中间件链接进来；阶段 3 把 `demo` 模块挂到 `routes.go`。
