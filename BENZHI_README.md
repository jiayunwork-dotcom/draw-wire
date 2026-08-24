# draw-wire：圆线拉拔应力核算命令行工具（Sachs 模型 + 对数应变）

计算圆线过模拉拔的拉拔应力、安全系数与是否拉断。给定入口出口直径、屈服应力、模角和摩擦，输出真实应变、拉拔应力、load ratio 与判定。

## 构建 / 运行 / 测试

```text
go build ./...
go run . stress example/cu-awg.json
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
