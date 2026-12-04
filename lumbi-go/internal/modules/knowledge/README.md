# knowledge —— 阶段 9

对应旧代码：`backend/src/knowledge/`。

向量方案**照搬旧实现**：`EmbeddingVersion` + 每版本一张物理表、列 `vector(dimensions)`、HNSW 索引；不要“重新设计”。
真正的新库红利是删掉遗留 `DocumentChunk.embedding vector(768)` 与 `dc_embedding_ivf` 索引。文档解析落地阶段 0 的 spike 结论。
