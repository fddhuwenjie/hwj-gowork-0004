# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0004`
- 项目名称：水文采样瓶交接服务
- 项目说明：水文采样瓶交接服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0004:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0004:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0004:benzhi-amd64 bash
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

# 水文采样瓶交接服务

本服务提供了基于标准库 HTTP 的 JSON API，用于管理水文采样瓶的批次、领用、采样登记、交接入库及按河段查询待检测样品。服务使用内存存储，支持可注入时钟，方便测试。

## 功能特性

- 批次管理：创建批次并关联采样瓶。
- 现场领用：空瓶（available）可被领用，领用后状态变为 assigned。
- 采样登记：已领用的瓶子可登记采样，采样时间不能早于领用时间，登记后状态变为 sampled。
- 交接入库：已采样的瓶子可交接，交接后状态变为 handed_over，已交接的瓶子不能再次交接。
- 河段筛选：可按河段查询待检测样品（状态为 sampled 的瓶子）。
- 同一采样瓶编号不能同时属于两个未结束流程（由状态机保证）。
- 交接时记录交出人、接收人和交接时间。
- 内存存储，无外部依赖。
- 可注入时钟，便于测试。

## 目录结构

```
.
├── cmd/
│   └── server/
│       └── main.go           # 服务入口
├── internal/
│   ├── clock/
│   │   └── clock.go          # 时钟接口及实现
│   ├── handler/
│   │   └── handler.go        # HTTP 处理器
│   ├── model/
│   │   └── model.go          # 领域模型
│   ├── service/
│   │   ├── service.go        # 业务逻辑
│   │   └── service_test.go   # 业务逻辑测试
│   └── store/
│       └── memory.go         # 内存存储实现
├── docs/
│   └── api.md                # API 详细说明
├── go.mod
└── README.md
```

## 快速开始

### 本地运行

要求 Go 1.21 或更高版本。

```bash
go run ./cmd/server
```

服务默认监听 `:8080`。

### 测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 接口

详见 [docs/api.md](docs/api.md)。

主要端点：

- `POST /batches` - 创建批次
- `GET /batches` - 列出所有批次
- `POST /bottles/assign` - 领用采样瓶
- `POST /bottles/sample` - 登记采样
- `POST /bottles/handover` - 交接入库
- `GET /samples/pending?river=xxx` - 按河段查询待检测样品

## 请求示例

### 创建批次

```bash
curl -X POST http://localhost:8080/batches \
  -H "Content-Type: application/json" \
  -d '{"batch_id":"B001","bottle_ids":["BTL001","BTL002"]}'
```

### 领用采样瓶

```bash
curl -X POST http://localhost:8080/bottles/assign \
  -H "Content-Type: application/json" \
  -d '{"bottle_id":"BTL001","assignee":"张三"}'
```

### 登记采样

```bash
curl -X POST http://localhost:8080/bottles/sample \
  -H "Content-Type: application/json" \
  -d '{"bottle_id":"BTL001","river":"长江","sampler":"李四","sampled_at":"2024-01-01T10:00:00Z"}'
```

### 交接入库

```bash
curl -X POST http://localhost:8080/bottles/handover \
  -H "Content-Type: application/json" \
  -d '{"bottle_id":"BTL001","handed_over_by":"李四","received_by":"王五","handed_over_at":"2024-01-02T09:00:00Z"}'
```

### 按河段查询待检测样品

```bash
curl 'http://localhost:8080/samples/pending?river=长江'
```

## 容器运行

项目提供了 Dockerfile、benzhi.Dockerfile、build_docker.sh、build_benzhi_docker.sh 及 .dockerignore 等固定环境文件（已存在于仓库中）。可使用以下命令构建并运行：

```bash
./build_docker.sh
# 或
./build_benzhi_docker.sh
```

容器默认监听 8080 端口。

## 环境与验收

- Go 语言版本：go 1.21 (go.mod)
- 实际构建环境：go 1.26.5，GOTOOLCHAIN=local
- 通过检查：`go test ./...`、`go test -race ./...`、`go vet ./...`、`go build ./...`
- 支持 linux/amd64 和 linux/arm64 容器构建，无网络离线运行。

## 许可证

本项目仅用于演示。
