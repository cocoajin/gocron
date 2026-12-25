# GoCron SQLite

在浏览器里安排定时任务、查看下一次执行时间、追踪每次运行的结果。**一个 `gocron` 程序就能运行 HTTP 任务**，管理页面和 SQLite 都已内置。需要在本机或其他服务器上执行 Shell 命令时，再启动 `gocron-node`。

[下载 2.1.0](https://github.com/cocoajin/gocron/releases/tag/2.1.0) · [功能指南](docs/features.md) · [架构与执行流程](docs/architecture.md) · [版本说明](docs/releases/2.1.0.md)

![GoCron 2.1.0 任务列表，显示启用数量、今日执行和失败次数、最近结果及下次执行时间](assets/screenshot/task.png)

## 快速开始

从 [Releases](https://github.com/cocoajin/gocron/releases) 下载 Linux amd64、Linux arm64 或 Windows amd64 压缩包。解压到可写目录，进入该目录启动调度器。

```bash
./gocron
```

Windows 在 PowerShell 中运行 `.\gocron.exe`。打开 [http://127.0.0.1:5920](http://127.0.0.1:5920)，输入管理员账号和密码，点击「创建并进入」。程序自动建库、建表并登录，无需安装 MySQL、填写邮箱或配置邮件服务。

<details>
<summary>查看首次启动界面</summary>

![创建管理员，只需账号和密码](assets/screenshot/install.png)

</details>

### 试跑第一个 HTTP 任务

1. 点击「新建任务」，保留 **HTTP** 和 **GET**，名称填写 `本机状态检查`。
2. 请求地址填写 `http://127.0.0.1:5920/api/install/status`。选择「间隔」，设为每 5 分钟执行一次。
3. 核对右侧的服务器时区和接下来 3 次执行时间，点击「创建任务」。
4. 在任务列表点击「手动执行」，然后到「执行日志」点击「查看结果」。返回内容中的 `data` 应为 `true`。测试完成后可关闭「启用」开关。

![设置每 5 分钟执行一次本机状态检查，右侧预览未来三次执行时间](assets/screenshot/scheduler.png)

### 在本机运行 Shell 命令

保持调度器运行，在同一台机器上另开终端，以普通用户启动节点。

```bash
./gocron-node
```

Windows 使用 `.\gocron-node.exe`。在「新建任务」切换到 **Shell**，点击「连接本机」，输入 `echo hello`，选择周期并保存。「本机」指运行调度器的机器，默认节点地址为 `127.0.0.1:5921`。

[查看 Shell 任务](assets/screenshot/shell.png) · [执行日志](assets/screenshot/logs.png) · [移动端界面](assets/screenshot/mobile.png)

## SQLite 与数据目录

默认在程序所在目录生成 `conf/app.ini` 和 `data/gocron.db`。如果程序放在 `bin/` 下，则使用其上一级目录。想把数据与程序分开，可以从首次启动起指定一个固定目录，以后每次启动都沿用它。

```bash
GOCRON_DATA_DIR="$HOME/gocron-data" ./gocron
```

- **备份**　正常停止调度器后，一起复制 `conf/` 和 `data/`。配置目录包含认证密钥，数据库包含账号、任务、节点和日志。
- **部署**　一个 SQLite 数据库只运行一个调度器，可连接多个执行节点。调度器和节点默认仅监听本机。跨机部署前请阅读[部署说明](docs/architecture.md#数据与部署边界)。

## 相比原项目的变化

| 方面 | 当前实现 |
| --- | --- |
| 安装 | SQLite 自动初始化，首次只需设置管理员账号和密码 |
| 管理页面 | Vue 3、Element Plus 和 Vite，支持桌面与手机浏览器 |
| 任务调度 | 点选常用周期，预览实际执行时间，支持自定义 Cron、重试、并发控制和父子任务 |
| 账号与权限 | 支持账号密码登录，邮箱选填，密码使用 Argon2id 加盐存储。可分配管理员或只读权限 |
| 日常运维 | 首页展示执行统计，支持按任务查日志、停止运行中的 Shell 任务。Webhook、Slack 和邮件按需启用 |

## 从源码构建

需要 Go 1.26 或更高版本、C 编译器和 CGO。仓库已包含内嵌页面，直接编译即可运行。

```bash
git clone https://github.com/cocoajin/gocron.git
cd gocron
CGO_ENABLED=1 go build -o bin/gocron ./cmd/gocron
CGO_ENABLED=1 go build -o bin/gocron-node ./cmd/node
./bin/gocron
```

修改管理页面后，请按[前端构建说明](https://github.com/cocoajin/gocron/blob/2.1.0/web/vue/README.md)重新嵌入资源。

## 来源与协议

本项目基于 [ouqiang/gocron](https://github.com/ouqiang/gocron)，遵循 [MIT License](LICENSE)。问题和建议可提交到 [Issues](https://github.com/cocoajin/gocron/issues)。

---

## 原项目介绍

[ouqiang/gocron](https://github.com/ouqiang/gocron) 是用 Go 编写的轻量级定时任务管理系统。它把分散在多台机器上的 crontab 任务集中到一个 Web 页面，支持秒级调度、HTTP 请求、多节点命令执行、失败重试和任务依赖，并提供执行日志、用户权限与结果通知。

[原项目 Wiki](https://github.com/ouqiang/gocron/wiki) · [独立的延迟队列项目](https://github.com/ouqiang/delay-queue)
