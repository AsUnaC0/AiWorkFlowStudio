# files —— 阶段 15

对应旧代码：`backend/src/files/`。

文件上传：类型白名单 + 大小限制 + **魔数校验**（不能只看扩展名）；对象存储私有空间 + 签名 URL + 过期时间。队列为 `document-processing`，attempts 3、exponential 3000ms。
