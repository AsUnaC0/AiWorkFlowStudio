# memory —— 阶段 12

对应旧代码：`backend/src/memory/`。

`embedding Float[]` + 应用层余弦是**有意设计**，不要改成 pgvector（单用户几十~几千条，ANN 反而更贵）。召回失败熔断 5 分钟走关键词；沉淀 fire-and-forget + 3 分钟冷却。
