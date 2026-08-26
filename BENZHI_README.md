基于 Go 实现的智慧路灯监控系统项目，一款市政照明控制服务，完成路灯分组开关、调光、漏电保护、故障检测与远程监控管理。

# StreetLightingControl

StreetLightingControl 是市政照明控制服务。系统按回路分组开关路灯、下发调光等级并等待回路应答，漏电触发联动断电保护，单灯故障检测与解除后恢复送电，现场就地操作期间自动集控让位，并持续写入运行记录、推送实时事件到监控台。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
STREET_ADDR=:8080 STREET_RECORD_DIR=records go run -mod=vendor ./cmd/server
```

打开 http://127.0.0.1:8080 查看监控台，接口见 `/api/status`、`/api/records`、`/api/alarms` 与 `/ws/console` 事件流。

## 目录

- `cmd/server`：HTTP 服务入口
- `internal/light`：路灯回路状态机与开关、调光、就地控制
- `internal/group`：分组策略与回路状态门禁
- `internal/dim`：调光执行
- `internal/leak`：漏电保护联动断电
- `internal/fault`：回路故障检测
- `internal/alarm`：告警评估与分发
- `internal/record`：运行记录与指纹校验
- `internal/event`：事件总线
- `web/console.html`：监控台前端页面
