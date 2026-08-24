# 修复前故障复现（Docker）

## 项目与标准命令

构建服务镜像后，使用 `go test -count=1 -run TestRegressionCreatePlanPreservesTechniqueValidationError ./internal/api` 复现方案创建接口的校验响应。

## 环境构建与编译

执行 `go build ./...` 应能通过；该问题发生在已启动服务接收创建方案请求时。

## 故障触发步骤

先登记一个 amber 标本，再提交 technique 为 `dry-brushing` 的方案创建请求。

## 实际错误输出

```text
plan status=500 body={"error":"create plan request failed: plan validation failed: technique \"dry-brushing\" is not accepted for amber"}
```

## 期望行为

该技术与材料不兼容属于可修正的输入校验问题，接口应返回 400，而不是服务器异常。
