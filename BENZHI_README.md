# paleo-prep-campaign__008 Docker 交付说明

## 项目概览
- 该 Go HTTP 服务为馆藏制备团队记录标本接收、制备方案、阶段观察和同行复核。它采用内存存储，适合在本地演示完整的制备流程，不需要数据库或外部网络服务。
- Go module: `example.com/paleo-prep-campaign`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/paleo-prep
```

## Docker 构建

```bash
./build_benzhi_docker.sh paleo-prep-campaign__008-benzhi linux/amd64
docker run --rm -it paleo-prep-campaign__008-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8080`
