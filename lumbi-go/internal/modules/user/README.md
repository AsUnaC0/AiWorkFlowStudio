# user —— 阶段 5

对应旧代码：`backend/src/user*/`。只通过 service 暴露能力给 auth / workspace / persona 等模块。

注意：跨模块传递必须用领域模型，不能直接把 sqlc 生成的 `db.User` 返回出去。
