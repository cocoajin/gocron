# GoCron 2.1.0 架构

只运行 HTTP 任务时，启动一个 `gocron` 进程即可。它提供管理页面和 API，维护执行计划，将任务与日志保存在本地 SQLite 文件中。需要执行 Shell 命令时，在目标机器上启动 `gocron-node`，同一台机器也可以同时运行这两个进程。

## 组件与数据流

```mermaid
flowchart TB
    browser["浏览器"]
    subgraph scheduler["gocron · 调度器"]
        web["内嵌管理页与 API"]
        cron["Cron 调度与执行控制"]
        notify["异步通知队列"]
        web -->|更新计划或手动触发| cron
        cron -->|符合通知条件| notify
    end
    browser <-->|HTTP · 5920| web
    web <-->|账号、配置、任务查询| db[("SQLite")]
    cron <-->|加载计划、记录结果| db
    cron -->|HTTP 任务 · GET 或 POST| target["目标接口"]
    cron -->|Shell 任务 · gRPC 5921| node["一个或多个 gocron-node"]
    node -->|在节点本机执行| shell["系统命令"]
    notify --> channel["Webhook、Slack 或邮件"]
```

管理页由 [Vue 源码](../web/vue/src/)构建，静态资源嵌入调度器。[路由层](../internal/routers/routers.go)提供页面、校验登录会话和权限、处理 `/api` 请求。关闭浏览器不影响任务运行，执行节点也无需访问数据库。

## 一次任务如何执行

1. **登记计划**　[调度器启动](../cmd/gocron/gocron.go)后，分页读取已启用的主任务，在内存中登记 Cron 计划。[任务保存](../internal/routers/task/task.go)先将任务与节点关联写入同一事务，再更新计划。[执行预览](../internal/routers/task/schedule.go)与调度器使用相同的解析器和服务器时区。
2. **触发与排队**　定时、手动和父任务触发共用[执行逻辑](../internal/service/task.go)。选择「仍在执行时跳过」后，同一任务上一次尚未结束时，新触发会记录为「取消」。其余任务先写入「执行中」日志，再等待并发名额，因此日志耗时包含排队和重试等待时间。
3. **执行与重试**　调度器按任务类型执行下表中的操作。失败后按任务配置重试，重试间隔为零时依次等待 1 分钟、2 分钟、3 分钟，依此类推。等待重试期间仍占用并发名额。
4. **记录结果**　调度器更新同一条[执行日志](../internal/models/task_log.go)，保存最终状态、输出、结束时间和重试次数。管理员可通过任务 ID 和日志 ID 停止一次排队中、执行中或等待重试的 Shell 任务。
5. **后续操作**　取消的执行不会发送通知或触发子任务。其余执行按规则[异步发送通知](../internal/modules/notify/notify.go)。强依赖要求主任务成功，弱依赖允许主任务失败，符合条件且已启用的子任务并发启动。

| 类型 | 执行位置 | 结果判定与限制 |
| --- | --- | --- |
| HTTP | 调度器直接[请求目标接口](../internal/modules/httpclient/http_client.go) | 最终响应为 HTTP 200 才算成功。POST 将地址中 `?` 后的参数作为表单提交。单次请求最长 300 秒。 |
| Shell | 调度器通过 [gRPC 客户端](../internal/modules/rpc/client/client.go)并发调用选中的[执行节点](../internal/modules/rpc/server/server.go) | 汇总各节点的输出，任一节点出错即判定本次尝试失败。单次调用最长 24 小时。 |

**多节点重试会再次调用所有选中的节点。** 如果某台机器已执行成功，重试时它也会再次收到命令。对写入、扣减等操作，请先确保重复执行不会产生额外影响。

## 数据与部署边界

[首次安装](../internal/routers/install/install.go)只需管理员账号和密码。程序生成认证密钥，创建数据库表、索引和管理员，启动调度器后返回登录会话。数据根目录可通过 `GOCRON_DATA_DIR` 指定。

| 位置 | 用途 |
| --- | --- |
| `conf/app.ini` | 默认只写入数据库路径和认证密钥。其他参数由[配置模块](../internal/modules/setting/setting.go)提供默认值。 |
| `conf/install.lock`、`conf/.version` | 记录安装完成状态与数据版本。 |
| `data/gocron.db` | [SQLite 数据库](../internal/models/model.go)，保存账号、任务、节点及关联、通知配置、执行和登录记录。 |
| `log/cron.log` | 调度器运行日志。管理页中的「执行日志」来自 SQLite。 |

- **单个调度器**　SQLite 启用 WAL，调度器使用单个数据库连接。Cron 计划、单实例检查和并发控制均在进程内完成。多个调度器共用同一数据库会造成重复调度。备份时先正常停止服务，再一起复制 `conf/` 和 `data/`。
- **并发范围**　`concurrency.queue` 默认允许同时执行 500 个任务。一个多节点 Shell 任务占用一个名额，实际运行的命令数可能更多。
- **跨机部署**　[调度器](../cmd/gocron/gocron.go)和[节点](../cmd/node/node.go)默认分别监听 `127.0.0.1:5920` 和 `127.0.0.1:5921`。「连接本机」指调度器所在的机器。远程节点应限制访问来源并在两端启用[双向 TLS](../internal/modules/rpc/auth/)，命令使用节点进程的系统权限运行。
