# netguard —— 阶段 2 建，8 / 11 复用

统一 SSRF 防护，替换原项目两套不一致的实现（workflow 那套无 DNS 校验且跟随重定向）。

关键点：**解析 → 校验全部 IP → 用已校验的 IP 建连**（防 DNS Rebinding）；IPv4 / IPv6 / IPv4-mapped IPv6 全覆盖；禁内网段；默认不跟随重定向；禁用户传入的代理环境变量。

`http` 节点与 MCP 客户端都复用这一套，写一次两处用。
