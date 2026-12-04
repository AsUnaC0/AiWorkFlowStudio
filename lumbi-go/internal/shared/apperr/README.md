# apperr —— 已实现骨架

错误 body 对齐 `AllExceptionsFilter`：`statusCode / error / message / path / timestamp`。

- 校验错误的 `message` 是中文分号 `；` join 的字符串，不是数组；
- 未知异常统一「服务器内部错误，请稍后重试或联系管理员」，不返回堆栈；
- handler 统一调用 `apperr.Write`，不要各写各的错误 JSON。
