# flot-k1：Go 一级浮选回收率 Web 服务（Rmax·(1−e^{−kt}) + 多槽串联 + 前端控制台）

输入每槽最大回收率 Rmax、一级速率常数 k 与浮选时间 t，算出单槽 R(t)=Rmax(1−e^{−kt})，再按尾矿进下一槽串成回路。N 个全混槽趋近间歇槽但不得超过；中断只保留已完成槽的累计回收；开路与闭路循环回收率不同，金属在精矿与尾矿之间守恒。

## 构建 / 运行 / 测试

```text
go build ./...
./flot-k1 -http :8080
curl -s http://127.0.0.1:8080/api/example
go run . recover example/cu-rougher.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name flot-k1-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port flot-k1-b14 8080 | cut -d: -f2)/api/example
docker rm -f flot-k1-b14
```
