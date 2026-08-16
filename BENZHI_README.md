# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0015`
- 项目名称：无线电呼号值守排班服务
- 项目说明：无线电呼号值守排班服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0015:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0015:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0015:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 无线电呼号值守排班服务

本服务用于管理无线电值守班次，支持电台登记、呼号登记、班次创建、人员签到、提前结束以及按时间查询呼号占用情况。

## 功能特性

- 电台与呼号的登记管理
- 值守班次创建，同一呼号或同一电台的班次时间不能重叠
- 人员签到，签到时间必须落在班次允许窗口内（提前 15 分钟至班次结束）
- 已结束班次不能再次签到
- 提前结束班次，释放后续时段以便重新排班
- 按时间查询呼号占用情况，结果按开始时间和班次编号稳定排序
- 纯标准库实现，HTTP JSON 接口，线程安全内存存储，可注入时钟便于测试

## 快速开始

### 环境要求

- Go 1.21 或更高版本（本项目开发使用 go1.26.5，go.mod 声明为 go 1.21）

### 运行服务

```bash
go run ./cmd/radioscheduler
```

服务默认监听 `:8080`，可通过环境变量 `PORT` 修改。

### 构建

```bash
go build ./cmd/radioscheduler
```

## API 文档

详细接口说明见 [docs/API.md](docs/API.md)。

## 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 部署

容器化部署及多架构构建说明见 [docs/DEPLOY.md](docs/DEPLOY.md)。

## 目录结构

```
.
├── cmd/
│   └── radioscheduler/       # 程序入口
├── internal/
│   ├── clock/                # 时钟抽象及默认实现
│   ├── domain/               # 领域模型
│   ├── storage/              # 线程安全内存存储
│   ├── service/              # 业务逻辑层
│   └── httpapi/              # HTTP API 层
├── docs/
│   ├── API.md
│   └── DEPLOY.md
├── go.mod
└── README.md
```
