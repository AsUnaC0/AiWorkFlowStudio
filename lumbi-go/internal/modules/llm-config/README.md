# llm-config —— 阶段 6

对应旧代码：`backend/src/llm-config/`。

Provider 层只保留 Ollama / OpenAICompatible 两种实现，承载多种 provider 类型；`meta.provider` 必须写实际模型厂商名（模型调用监控依赖它）。API Key 走凭据加密，ETL 时旧密文需解密后用新密钥重加密并实连验证。
