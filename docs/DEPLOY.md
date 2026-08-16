# 部署指南

## 构建可执行文件

```bash
go build -o radioscheduler ./cmd/radioscheduler
```

## 容器化部署

项目已包含 Dockerfile、benzhi.Dockerfile 以及构建脚本 `build_docker.sh`、`build_benzhi_docker.sh`，支持 linux/amd64 和 linux/arm64 多架构构建。

### 构建 Docker 镜像（常规）

```bash
./build_docker.sh
```

### 构建 Benzhi Docker 镜像

```bash
./build_benzhi_docker.sh
```

构建完成后，可运行容器：

```bash
docker run -p 8080:8080 radioscheduler:latest
```

## 离线运行验收

所有镜像均为无外部依赖的自包含二进制，启动后仅监听 HTTP 端口，可在无网络环境下运行。

## 性能与测试

建议在部署前执行：

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

确保在 go1.26.5、GOTOOLCHAIN=local、linux/amd64 和 linux/arm64 环境中通过。
