# 古生物标本制备协同服务

该 Go HTTP 服务为馆藏制备团队记录标本接收、制备方案、阶段观察和同行复核。它采用内存存储，适合在本地演示完整的制备流程，不需要数据库或外部网络服务。

## 用户与流程

- 制备员接收标本，并为处于 `received` 状态的标本创建制备方案。
- 制备员按清理、加固、成像等阶段提交观察文本。
- 制备员提交具备足够观察证据的方案，复核员批准或退回。
- 馆藏协调员通过摘要、时间线、建议和仪表盘接口观察整体状态。

## 目录结构

- `cmd/paleo-prep`：服务入口和端口配置。
- `internal/domain`：标本、方案、观察、复核、材质规则和状态机。
- `internal/store`：并发安全的内存持久层与摘要查询。
- `internal/app`：业务流程、事件发布、准备度与建议计算。
- `internal/api`：HTTP 路由、请求解析和错误映射。
- `internal/notify` 与 `internal/metrics`：业务事件和统计收集。

## 运行、构建与测试

```bash
go build ./...
go test ./...
PORT=8080 go run ./cmd/paleo-prep
```

服务启动后可访问 `GET /healthz`。默认使用 `8080` 端口；设置 `PORT` 环境变量可以使用其它本地端口。

## API 入口

- `POST /api/specimens` 接收标本。
- `POST /api/specimens/{id}/plans` 创建制备方案。
- `POST /api/plans/{id}/observations` 登记阶段观察。
- `POST /api/plans/{id}/submit` 提交复核。
- `POST /api/plans/{id}/reviews` 批准或退回方案。
- `GET /api/specimens/{id}/summary`、`/timeline`、`/advisory` 查询状态。
- `GET /api/dashboard`、`GET /api/activities` 查询整体情况。

所有请求和返回均为 JSON。服务使用内存保存运行期间的资料，重启后会清空演示数据。
