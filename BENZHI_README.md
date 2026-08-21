# Sonartrace Benzhi 评测说明

本项目是无外部服务依赖的 Go HTTP 服务，数据保存在 SQLite。镜像构建脚本接受两个参数：镜像名和目标平台。

```bash
bash build_benzhi_docker.sh sonartrace linux/amd64
bash build_benzhi_docker.sh sonartrace linux/arm64
docker run -it sonartrace:latest
```

源码根目录直接包含 `go.mod`，容器使用 Go 1.26.3 编译全部包。服务启动示例：

```bash
GOTOOLCHAIN=local go run ./cmd/sonartrace --addr :8098 --db sonartrace.db
```

无外部服务的健康验收：

```bash
GOTOOLCHAIN=local go run ./cmd/sonartrace --smoke-test
```
