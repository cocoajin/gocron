# GoCron 管理页面

使用 Vue 3、Element Plus 和 Vite。需要 Node.js 22.12+。

在仓库根目录启动调度器 `./bin/gocron`。另开终端，在本目录运行以下命令。

```bash
npm ci --ignore-scripts
npm run dev
```

打开 [本地开发页面](http://127.0.0.1:8080/public/)。开发服务器将 `/api` 请求转发至 `127.0.0.1:5920`，操作会使用该调度器的数据。

执行 `node --test` 测试调度规则。Go 环境要求见[构建说明](../../README.md#从源码构建)。

## 重新嵌入管理页面

在仓库根目录运行以下命令，确保调度器提供最新的静态资源。

```bash
npm --prefix web/vue ci --ignore-scripts
npm --prefix web/vue run build
go run github.com/rakyll/statik -src=web/vue/dist -dest=internal -f
gofmt -w internal/statik/statik.go
CGO_ENABLED=1 go build -o bin/gocron ./cmd/gocron
```
