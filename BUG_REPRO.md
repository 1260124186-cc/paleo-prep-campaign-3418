# 修复前故障复现（Docker）

## 项目与标准命令

构建服务镜像后，使用下列命令复现交错制备流程：

```text
go test -count=1 -run TestRegressionObservationUsesItsPlanSpecimenAfterAnotherPlanStarts ./internal/api
go test -count=1 -run TestRegressionReviewKeepsStateWithReviewedPlansSpecimen ./internal/app
```

## 环境构建与编译

执行 `go build ./...` 应能通过；故障发生在服务连续处理两件不同材质标本的方案时。

## 故障触发步骤

1. 登记 bone 与 amber 两件标本，并分别创建方案。
2. 在第二个方案创建后，继续为第一个 bone 方案记录观察，或完成提交和批准。
3. 查询两件标本的结果。

## 实际错误输出

bone 的短观察按 amber 的最小长度规则被拒绝；在完整复核路径中，方案会完成但被复核标本没有进入 `preserved`，无关的 amber 标本被错误推进状态。

## 期望行为

观察校验、提交和复核必须从当前方案关联的标本获取材质与状态。另一个方案的创建不能改变既有方案的处理对象。
