# flot-k1：一级浮选回收率核算命令行工具

flot-k1 用一级动力学模型 `R = Rmax * (1 - e^{-kt})` 核算浮选回收率，支持多槽串联组合，并给出精矿产率与是否接近终点。

## 构建 / 运行 / 测试

```text
go build ./...
flot-k1 recover example/cu-rougher.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
