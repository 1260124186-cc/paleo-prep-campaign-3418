# 被拒绝请求后存储锁未释放复现

## 项目与标准命令

本项目是 Go HTTP 服务，使用内存存储保存古生物标本、制备方案、观察和复核记录。

```bash
go build ./...
PORT=8080 go run ./cmd/paleo-prep
```

## 环境构建与编译

Bug 环境可以完成 `go build ./...`。故障发生在运行中的存储错误路径：方法先取得 `sync.RWMutex`，再在拒绝分支提前返回，导致锁没有释放。

## 故障触发步骤

1. 启动服务后请求不存在标本的摘要：

   ```bash
   curl -i http://127.0.0.1:8080/api/specimens/missing/summary
   ```

   该请求返回 `404`，但 `GetSpecimen` 的读锁被保留。

2. 再登记一个正常标本：

   ```bash
   curl --max-time 2 -i -X POST http://127.0.0.1:8080/api/specimens \
     -H 'Content-Type: application/json' \
     -d '{"catalog_code":"LOCK-200","locality":"South Shelf","material":"shale"}'
   ```

3. 同样地，重复创建已存在活动方案会从 `CreatePlan` 的冲突分支返回并保留写锁，随后为另一独立标本创建方案将阻塞。

## 实际错误输出

公开错误请求本身会返回，例如：

```text
HTTP/1.1 404 Not Found
{"error":"not found: specimen missing"}
```

但紧随其后的正常请求在两秒内没有响应，`curl` 会报：

```text
curl: (28) Operation timed out after 2000 milliseconds with 0 bytes received
```

## 期望行为

被拒绝的请求应保持原有 `400`、`404` 或 `409` 错误语义，但在返回前释放所有读写锁。之后不相关的标本登记、观察、方案创建和复核流程必须继续响应。
