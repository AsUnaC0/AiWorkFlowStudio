# desktop-pet —— 阶段 15

对应旧代码：`backend/src/desktop-pet/`。

协议要点：桌宠 → 网页走 `/platform/ui-command/poll` **长轮询 20s**，不用 WebSocket；网络只在主进程；凭据用系统安全存储加密。
启动/关闭、单实例锁与交接文件等桌面端逻辑在 `desktop/`，本模块只提供 HTTP 协议侧能力。
