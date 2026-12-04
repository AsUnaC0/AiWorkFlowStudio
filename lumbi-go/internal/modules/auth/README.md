# auth —— 阶段 5

对应旧代码：`backend/src/auth/`；响应样本：`testdata/samples/auth/`（200/401/409 各一份）。

硬约束：bcrypt cost 与旧项目一致；JWT 算法固定（禁 `none`）、密钥 ≥32 字节；API Key 哈希存储且只显示一次；登录接口需要限流（原项目没有，属新增）。

注册要在一个事务里建 User + Workspace + WorkspaceMember，事务边界在 service 层。
