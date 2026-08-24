# 项目与标准命令

项目为古生物标本制备协同服务。运行 `go build ./...` 可完成服务构建；本次在 Docker 的 `golang:1.26.2` 镜像（linux/arm64）中已实际完成 `go build ./...`。

# 环境构建与编译

```bash
docker build -f benzhi.Dockerfile -t paleo-prep-bug .
docker run --rm paleo-prep-bug sh -c 'go version && go build ./...'
```

实际构建使用 Go 1.26.2，平台为 linux/arm64，编译成功。

# 故障触发步骤

在初始含缺陷代码上注入项目验证依赖后，执行以下定向项目命令：

```bash
go test -count=1 -run TestRegressionWindowDurationsHandleUnobservedStages ./internal/domain
```

```bash
go test -count=1 -run TestRegressionCompletedPlanHasNoActiveWindowButStillRenders ./internal/app
```

# 实际错误输出

命令：`go test -count=1 -run TestRegressionWindowDurationsHandleUnobservedStages ./internal/domain`

```text
--- FAIL: TestRegressionWindowDurationsHandleUnobservedStages (0.00s)
    phase_window_regression_test.go:5: unobserved phase window panicked: runtime error: invalid memory address or nil pointer dereference
FAIL
FAIL	example.com/paleo-prep-campaign/internal/domain	0.415s
FAIL
```

命令：`go test -count=1 -run TestRegressionCompletedPlanHasNoActiveWindowButStillRenders ./internal/app`

```text
--- FAIL: TestRegressionCompletedPlanHasNoActiveWindowButStillRenders (0.00s)
    phase_completion_regression_test.go:26: completed phase view panicked: runtime error: invalid memory address or nil pointer dereference
FAIL
FAIL	example.com/paleo-prep-campaign/internal/app	0.579s
FAIL
```

# 期望行为

没有观察或所有阶段完成时，阶段窗口接口应返回可用视图而不是崩溃。
