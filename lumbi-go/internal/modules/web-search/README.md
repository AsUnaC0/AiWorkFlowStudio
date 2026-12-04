# web-search —— 阶段 15

对应旧代码：`backend/src/web-search/`。

只读环境变量配置装配在单一入口；博查返回 HTTP 200 但 `body.code != 200` 要当作失败处理；摘要截断 520 字。
