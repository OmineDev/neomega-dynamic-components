# packet_listener

展示 `GetGameListener` 和 `SetTypedPacketCallback` 的用法。

插件启用后会监听国际版 `Text` 数据包，只记录普通聊天消息。回调使用异步模式，不阻塞收包循环。
