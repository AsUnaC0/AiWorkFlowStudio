# samples —— 阶段 0 先抓 3 个模块

```text
auth/        profile-200.json / me-401.json / register-409.json
workspaces/  list-200.json / detail-403.json
workflows/   detail-200.json / run-404.json
```

起旧 NestJS 后端，每个接口 curl 一次，把响应原样落盘。其余模块在各自阶段开工前补，不要一次性抓 147 条。
