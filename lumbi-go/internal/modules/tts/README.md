# tts —— 阶段 15

对应旧代码：`backend/src/tts/`。

阶段 0 的 Edge TTS spike 结论落地于此：WebSocket 握手 + 分帧复现 `msedge-tts` 输出；音色与音频要能被前端直接播放。失败则抽象 Provider，换第三方实现，不把协议细节漏到业务层。
