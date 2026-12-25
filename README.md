# daedro

按项目类型生成标准 Go 项目骨架。目前支持 `web` 类型，后续可按同样方式扩展其他类型（如 `cron`）。

## 使用

```bash
make build
./bin/daedro <kind> new <project> [--module <name>] [--go-module <path>] [--dir <parent>] [--no-tidy]
```

命令层级：

```
daedro
└── web                       HTTP 服务项目（gin + gorm）
    └── new <project>         按模板生成新的 web 项目
```

示例：

```bash
./bin/daedro web new demo                          # 小项目：模块名、go module 路径都取项目名
./bin/daedro web new demo --module account         # 项目 demo 下的 account 模块
./bin/daedro web new demo --module account --go-module example.com/demo --dir ./apps
```

参数：

- `project`：项目名，同时是项目根目录名、go module 路径默认值、配置文件 `config/<project>.yaml`、`application.name`、docker-compose 服务/镜像/容器名，须匹配 `^[a-z][a-z0-9]*$`，且不能是 Go 关键字或 `main`。
- `--module`：模块名，同时是 `cmd/<module>`、`internal/<module>`、`pkg/api/<module>/v1` 目录名、包名和 `bin/<module>` 二进制名，校验规则同项目名；不指定时等于项目名。
- `--go-module`：Go module 路径，默认等于项目名。
- `--dir`：生成项目的父目录，默认当前目录。
- `--no-tidy`：跳过生成后的 `go mod tidy`（需要 go 命令在 PATH 中，默认会执行）。

项目名与模块名的分工：

| 名字 | 用于 |
| --- | --- |
| 项目名 project | 根目录、go module 路径默认值、`config/<project>.yaml`、`application.name`、docker-compose 服务/镜像/容器/网络名、README 标题 |
| 模块名 module | `cmd/<module>`、`internal/<module>`（含 `<module>.go` 包名）、`pkg/api/<module>/v1`、`bin/<module>`、Makefile 构建目标、Dockerfile 构建目标 |

一个项目可由多个模块构成：先按项目名建项目，再为每个可运行单元指定 `--module` 生成 `cmd/<module>`、`internal/<module>` 等骨架。

## 生成的 web 项目结构

```
<project>/
├── api/docs/docs.go                Swagger 文档（最小占位，make swag 重新生成）
├── cmd/<module>/main.go            入口：注入构建信息，统一处理错误与退出码
├── internal/<module>/
│   ├── <module>.go                 配置加载、日志、DB 初始化、HTTP 服务生命周期
│   ├── config/                     配置定义
│   ├── handler/                    HTTP 处理器（占位）
│   ├── service/                    业务逻辑（空壳装配）
│   ├── repo/                       数据访问（空壳装配）
│   ├── svc/                        服务上下文
│   └── router/                     路由注册（/ping、404、pprof、swagger）
├── internal/pkg/
│   ├── middleware/                 gin 中间件（日志、CORS、RequestID 等）
│   ├── model/                      GORM 模型（占位）
│   ├── response/                   统一响应
│   └── xerr/                       统一业务错误
├── pkg/
│   ├── api/request/                通用请求结构（分页等）
│   ├── api/<module>/v1/            请求/响应 DTO（占位）
│   ├── conf/                       yaml 配置加载
│   ├── db/                         gorm 连接与连接池
│   └── logger/                     slog + lumberjack 日志
├── config/<project>.yaml           配置
├── Dockerfile / docker-compose.yaml
├── Makefile
├── README.md
└── script/build-image.sh
```

骨架只包含基础设施代码，不包含任何业务模块（登录、用户等由开发人员按 handler/service/repo 分层自行添加）。

## 模板约定

- 模板放在仓库根 `templates/<kind>/`，模板数据与生成逻辑都在 `templates` 包内。
- 内容中 `{{.Project}}` / `{{.Module}}` / `{{.GoModule}}` 由 `text/template` 渲染；路径中 `__PROJECT__` / `__MODULE__` 分别替换为项目名、模块名。
- Go 源码、`go.mod` 等会被 go 工具扫描的模板带 `.tmpl` 后缀，输出时去掉；`.go` 文件生成时经 gofmt 校验。
- 新增模板文件直接放进对应类型的模板目录，无需改动代码。

## 新增一种项目类型

1. 在 `templates/<kind>/` 下按上述约定添加模板。
2. 在 `templates/templates.go` 的 `//go:embed` 列表中加入该目录，并在 `templates/kinds.go` 的 `kinds` 中注册该类型，`daedro <kind> new <project>` 与对应参数会自动生成。
