# {{.Project}}

基于 gin + gorm 的 Go Web 服务骨架。项目名 `{{.Project}}`，当前模块名 `{{.Module}}`；同一项目的其他模块可按同样的分层结构在 `internal/<module>` 下扩展。

## 目录结构

```
cmd/{{.Module}}/                 程序入口
internal/{{.Module}}/            模块实现
  {{.Module}}.go                 启动、配置加载、依赖装配、HTTP 服务生命周期
  config/                        配置定义
  handler/                       HTTP 处理器（参数绑定、响应）
  service/                       业务逻辑
  repo/                          数据访问
  svc/                           服务上下文（依赖容器）
  router/                        路由注册
internal/pkg/                    项目内部共享的基础设施
  middleware/                    gin 中间件（日志、CORS、RequestID 等）
  model/                         GORM 模型
  response/                      统一响应
  xerr/                          统一业务错误
pkg/                             可被外部项目复用的公共组件
  api/request/                   通用请求结构（分页等）
  api/{{.Module}}/v1/            请求/响应 DTO
  conf/                          yaml 配置加载
  db/                            gorm 连接与连接池
  logger/                        slog + lumberjack 日志
api/docs/                        Swagger 文档（make swag 生成）
config/{{.Project}}.yaml         配置
script/build-image.sh            构建镜像
```

## 运行

```bash
go mod tidy
go run ./cmd/{{.Module}} -c config/{{.Project}}.yaml
```

默认监听 `0.0.0.0:8080`，数据使用 sqlite（`{{.Project}}.db`）。

```bash
curl http://127.0.0.1:8080/ping
```

`dev` 模式下可访问 Swagger 文档：http://127.0.0.1:8080/swagger/index.html （`prod` 模式关闭），安装 `swag` 后执行 `make swag` 按接口注释重新生成文档。

## 约定

- 请求参数绑定在 `handler` 完成，业务逻辑放 `service`，数据库操作放 `repo`，禁止跨层调用。
- 错误统一使用 `internal/pkg/xerr` 的 `*XError`，由 `response.Error` 转换为统一 JSON 响应。
- 新接口按 handler/service/repo 三件套添加，并在 `service.Service`、`repo.Repo`、`router.registerBizHandler` 中注册。
- 配置通过 `-c/--config` 指定，默认 `config/{{.Project}}.yaml`。
- 构建产物为 `bin/{{.Module}}`，容器服务名为 `{{.Project}}`。
