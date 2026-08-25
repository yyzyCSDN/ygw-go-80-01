基于 Go 实现的机场登机桥对接控制系统项目，一款机场地面设备控制服务，完成登机桥升降伸缩对接、舱门高度匹配、安全联锁与对接状态管理。

# BoardingBridgeControl

BoardingBridgeControl 是机场登机桥对接控制服务。按机型匹配舱门高度后，桥体升降伸缩对接，到位后联锁锁止；对接与脱离都经过安全联锁，风载超限时收回桥体并告警。遥控室与就地控制按接管状态协调，所有对接口令写入记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/bridgecontrol -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `POST /api/v1/match` 匹配舱门高度
- `POST /api/v1/bridges/{id}/dock` 对接
- `POST /api/v1/bridges/{id}/undock` 脱离
- `POST /api/v1/bridges/{id}/lift` 升降
- `POST /api/v1/panel/takeover` 遥控接管
- `POST /api/v1/panel/release` 释放接管
- `POST /api/v1/wind` 上报风载
- `GET /api/v1/bridges` 查询桥体状态
- `GET /api/v1/interlocks` 查询联锁状态
- `POST /api/v1/recovery` 恢复重建
- `GET /healthz` 健康检查

## 状态机

- 桥体：parked -> extending -> aligned -> docked -> retracting
- 匹配：idle -> measuring -> matched -> mismatch
- 联锁：free -> interlocked -> released
