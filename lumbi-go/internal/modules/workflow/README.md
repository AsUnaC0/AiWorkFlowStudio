# workflow —— 阶段 7（管理）/ 8（引擎）

对应旧代码：`backend/src/workflows/`；样本：`testdata/samples/workflows/`。

两条边界不能破：
1. 管理（CRUD/版本）与执行引擎（拓扑排序、并发控制、节点重试、context 取消）分开；
2. **Workflow 不能调 Agent**（会形成不可预测递归）；`llm` 节点调 AI Provider，`rag` 节点调 Knowledge。

阶段 8 只做同步执行，先定 `Runner` 接口；阶段 16 的 worker 调同一个 Runner，不改引擎。http 节点的 SSRF 统一走 `shared/netguard`。
