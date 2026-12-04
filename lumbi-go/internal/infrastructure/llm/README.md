# llm —— 阶段 6

Provider 层只保留 **2 个实现类**（Ollama / OpenAICompatible），承载多种 provider 类型；`createProvider` 是纯函数。

不可改的三件事：`DEFAULT_BASE_URL` 的 key；构造第三参数 name 必须与类型同名（会写进 `ModelCallLog.provider`）；流式 chunk 区分 `content` / `reasoning`，不使用 onReasoning 回调。
