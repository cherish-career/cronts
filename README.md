# cronts

[cherish-career](https://github.com/cherish-career) 维护的 Go 定时任务服务。模块路径为 `github.com/cherish-career/cronts`。

## 在本机运行

在项目根目录打开 PowerShell，确保 Docker Desktop 使用 Linux 容器。

```powershell
docker compose up -d --build --wait
docker compose ps
Invoke-RestMethod http://127.0.0.1:8998/healthz
```

浏览器可打开[网关信息](http://127.0.0.1:8998/)和[健康检查](http://127.0.0.1:8998/healthz)。健康检查返回 `ok`。本项目提供 HTTP API，没有前端管理页面。

| 目录或服务 | 用途 |
| --- | --- |
| `gateway/` | 在 `127.0.0.1:8998` 提供登录、用户查询和请求转发 |
| `user/` | 通过 gRPC 提供用户查询和登录所需的数据 |
| `cronts/` | 创建定时器，按北京时间调度任务并发出 HTTP 回调 |
| MySQL | 保存用户、定时器和执行记录，首次启动时导入 `user/sql` 和 `cronts/sql` 下的表结构 |
| Redis | 保存调度队列和分布式锁，支持网关限流 |
| etcd | 注册用户服务和定时器服务，供网关发现 |

仅网关端口映射到本机。预置的 `cherish-career` / `cronts-demo` 仅用于本地演示，与 GitHub 登录凭据无关。请勿将此配置直接发布到公网。网关重启后需要重新登录。

## 验证完整流程

```powershell
.\scripts\smoke.ps1
```

脚本会登录、查询用户、创建并激活一次性任务，等待内置回调成功后清理本次测试数据。使用 `.\scripts\smoke.ps1 -RestartScheduler` 可在激活任务后重启定时服务，验证恢复流程。重启时调度器会补查上一分钟和当前分钟，已领取的任务不会再次执行。

也可以在 PowerShell 中单独测试登录和用户查询。

```powershell
$base = 'http://127.0.0.1:8998'
$body = @{ username = 'cherish-career'; password = 'cronts-demo' } | ConvertTo-Json
$login = Invoke-RestMethod "$base/login" -Method Post -ContentType application/json -Body $body
$headers = @{ Authorization = "Bearer $($login.token)" }
Invoke-RestMethod "$base/get_user_info" -Headers $headers
```

## 定时器接口

[OpenAPI 定义](cronts/openapi.yaml) 描述了定时器的请求和响应格式。以下接口使用登录得到的 `Authorization: Bearer <token>` 请求头。

| 请求 | 说明 |
| --- | --- |
| `POST /api/cronts/createTimer` | 用 JSON 创建任务，响应的 `data.data.timerId` 是定时器 ID |
| `GET /api/cronts/enableTimer?app=demo&timerId=1` | 使用创建时的应用名和实际 ID 激活任务 |
| `GET /api/get_user_info` | 通过网关查询当前登录用户 |

以下请求体创建每分钟整点执行的任务，激活后会持续运行。七段表达式依次对应秒、分、时、日、月、星期和年。

```json
{
  "app": "demo",
  "name": "minute-callback",
  "cron": "0 * * * * * *",
  "notifyHTTPParam": {
    "url": "http://127.0.0.1:9001/cronts/callback",
    "method": "POST",
    "body": "hello"
  }
}
```

回调从 `cronts` 容器内发出，示例地址指向容器内置的测试接口。要回调 Windows 主机上的应用，可以用 `host.docker.internal` 加对应端口。

当前调度器在发出回调前将任务标记为执行中。进程若在回调期间异常退出，该任务可能停留在执行中，需人工核对结果。回调目标应由可信的开发者配置。

## 常用命令

```powershell
docker compose logs --tail 50 gateway user cronts
docker compose stop
docker compose start
```

`docker compose down` 会移除容器和网络，保留 MySQL 数据卷。重新运行 `docker compose up -d --build --wait` 即可启动。已有数据库不会自动重跑初始化 SQL。

本机安装 Go 后，可在根目录运行 `go test ./...` 和 `go vet ./...`。Redis 限流集成测试通过 `TEST_REDIS_ADDR` 指定测试实例，未设置时会跳过。第三方 Go 依赖保留上游模块名，原项目的 MIT 许可见各服务目录下的 `LICENSE`。

## 开发与构建

三个服务共用根目录的 Go 模块。仓库已包含生成的 Protobuf 和 Wire 代码，使用 Docker 启动时无需额外安装生成工具。修改依赖注入配置后执行 `go generate ./...` 和 `go mod tidy`。修改定时器的 gRPC 接口后，在 `cronts/` 中使用 `make api` 重新生成，并同步更新 HTTP 接口文档。

Go 构建入口分别为 `./gateway/cmd/gateway`、`./user/cmd/user`、`./cronts/cmd/cronts`。服务配置中的主机名由 Docker Compose 解析。
