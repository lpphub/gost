# gost

Go 微服务工具包。

## 模块

### 核心

| 模块 | 说明 |
| ------ | ------ |
| `config` | 配置管理（基于 viper，支持环境变量覆盖） |
| `log` | 结构化日志（基于 zerolog；sink 可插拔，trace 字段由 `TraceHook` 按当前 span 逐行注入） |
| `otel` | OpenTelemetry 初始化（默认只本地录制 span 以支持日志 trace_id；配了 OTLP 地址才开始导出，导出器/地址/协议/采样全走标准环境变量，gRPC 等导出器用 `RegisterTraceExporter`/`RegisterMetricReader` 注册） |
| `errs` | 业务错误（错误码 + 对外文案 + 状态码 + 只进日志的原因链） |
| `httpx` | HTTP 工具（Gin JSON 响应封装、pprof） |
| `jwt` | JWT 鉴权（HS256，access/refresh 双令牌） |
| `dbx` | 数据库工具（泛型仓库、基于 context 的事务管理） |

### 可观测性

| 模块 | 说明 |
| ------ | ------ |
| `obs` | 日志 + 追踪的统一装配口：`Init`/`Shutdown`、任务入口 `Start`、以及 Gin / GORM / Redis 的埋点 |

`obs` 把 `log` 与 `otel` 装在一起：日志挂 `log.TraceHook`，边界（HTTP 中间件、定时任务）调用一次后，
作用域内每一行 `log.Ctx(ctx)` 都自动带上当前 span 的 `trace_id` / `span_id`。

## 使用

推荐按以下顺序初始化各组件：

```go
import (
    "context"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/lpphub/gost/config"
    "github.com/lpphub/gost/errs"
    "github.com/lpphub/gost/httpx"
    "github.com/lpphub/gost/obs"
)

// 1. 加载配置（最前置）
cfg, _ := config.LoadFile[AppConfig]("./config.yml")

// 2. 一次装齐日志 + 追踪：日志挂 TraceHook，trace 建进程级 provider
//    （导出/采样全走标准 OTEL_* 环境变量；什么都不配时只录制、不导出）
if err := obs.Init(obs.Config{
    Service: "my-app",
    Level:   log.InfoLevel,
    Writers: []io.Writer{os.Stdout}, // 扩展点：控制台/文件/VictoriaLogs/FluentBit
    OmitSpanID: false,               // true 则日志不带 span_id
}); err != nil {
    panic(err)
}
defer func() { _ = obs.Shutdown(context.Background()) }() // 不调会丢最后一批 span

// 3. Gin：otelgin（开 span）+ access log，顺序由 obs 排好
r := gin.New()
r.Use(obs.Gin(obs.WithSkipPaths("/health", "/metrics"))...) // 服务名沿用 Init

// 4. Recovery 放最内层：panic 时它写 500 并追加 c.Errors，外层 access log 才能记下这条错误
r.Use(gin.CustomRecoveryWithWriter(os.Stderr, func(c *gin.Context, rec any) {
    httpx.Fail(c, errs.ErrUnclassified.Wrapf("panic: %v", rec))
}))

// 5. GORM / Redis：默认只记慢查询与错误；要每条语句一个 span 时加 Trace 选项
db = obs.SQL(db, obs.SQLConfig{SlowThreshold: 200 * time.Millisecond})   // 只记慢查询与错误
rdb = obs.Redis(rdb, obs.RedisConfig{})                                   // 只记慢命令与错误
// 想让每条语句/命令都进 trace：SQLConfig{Trace: true} / RedisConfig{Trace: true}

// 6. 没有 HTTP 入口的执行（定时任务、后台协程、消息消费）用 obs.Start 起头
ctx, span := obs.Start(ctx, "job.daily-report")
defer span.End()
log.Ctx(ctx).Info().Msg("start") // 这行自动带 trace_id / span_id

// 7. 启动
httpx.StartPprof(httpx.WithPprofPort(6060))
r.Run(":8080")
```

**trace 是怎么串起来的**：`log.TraceHook` 在每条日志产出时，从 Event 携带的 ctx 里取当前 span
（`zerolog.Context.Ctx` + `Event.GetCtx`）并追加 `trace_id`/`span_id`。所以

- 一行只写一次，嵌套多少层 span 都不会出现两组 `trace_id`；
- 拿到的永远是**当前（最内层）** span，不是某个祖先；
- 不往 logger 字段里塞东西，`Bind` 之前 logger 上的字段（user_id 等）全部保留。

边界处（`obs.Gin` / `obs.Start`）已经替你调过 `log.Bind(ctx)`；业务代码只需要 `log.Ctx(ctx)`。

## 错误处理

`errs` 只做错误定义，不带注册表、不带内置错误码；业务码、文案、状态码全部由应用侧声明。

```go
const (
    CodeUserNotFound = 1001
    CodeBalanceShort = 1002
    CodeInternal     = 9000
)

var (
    // 业务失败：HTTP 200 + body.code，不记 error 日志、不告警
    ErrUserNotFound = errs.New(CodeUserNotFound, "用户不存在")
    ErrBalanceShort = errs.New(CodeBalanceShort, "余额不足")
    // 内部错误必须显式写状态码，漏写就只会静默返回 200
    ErrInternal = errs.NewWithStatus(CodeInternal, "internal error", http.StatusInternalServerError)
)
```

```go
return ErrUserNotFound.Wrapf("查询用户 uid=%d 失败: %w", uid, err)   // service 层，不认识 HTTP
return ErrBalanceShort.With("余额不足，还差 %d 元", diff)
return ErrInternal.Wrapf("扣款失败 uid=%d order=%s: %w", uid, oid, err)

if errs.IsCode(err, CodeUserNotFound) { /* 兜底建号 */ }

httpx.Respond(ctx, svc.Do(req))   // handler 唯一的错误出口
```

`New` 默认 200，`NewWithStatus` 显式指定，`With` 覆写文案并保留 code/status（要参数化文案就用它，别在调用点重写 `NewWithStatus`，否则状态码会散落多处）。`< 500` 视为预期内的业务失败，不记 error、不告警。响应体只取 `Message()`，日志记原始 `err`（`httpx.Fail` 把它交给 `ctx.Error`）；内部细节只进 `cause`。中间层只 `Wrap`/`Wrapf`/`With`，不打日志。

### panic 兜底

沿用 gin 自带的 `Recovery`，只换掉它的 handler（见上面第 4 步），不额外写中间件：它本身不崩、请求 dump 里的 `Authorization` 也已脱敏，唯一缺口是 `defaultHandleRecovery` 只写状态码导致空 body。位置必须在 access log 中间件（`obs.Gin` 的第二个）内层，否则被 panic 的请求在 zerolog 里完全没有记录。

## 自定义导出器（例如 gRPC）

`otel` 只内置 OTLP/HTTP 导出器，gRPC 导出器不进 gost 依赖。想让「改环境变量就能切协议」的项目，注册一次即可：

```go
import (
    "context"

    "github.com/lpphub/gost/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    metricsdk "go.opentelemetry.io/otel/sdk/metric"
    tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

// 放在自己包的 init 里，例如 telemetry/otel_grpc.go
func init() {
    otel.RegisterTraceExporter(otel.ProtocolGRPC, func(ctx context.Context) (tracesdk.SpanExporter, error) {
        return otlptracegrpc.New(ctx)
    })
    otel.RegisterMetricReader(otel.ProtocolGRPC, func(ctx context.Context) (metricsdk.Reader, error) {
        exp, err := otlpmetricgrpc.New(ctx)
        if err != nil {
            return nil, err
        }
        return metricsdk.NewPeriodicReader(exp), nil
    })
}
```

之后就是纯环境变量切换：`OTEL_EXPORTER_OTLP_PROTOCOL=grpc`（或 `http/protobuf`）。

traces 与 metrics 各有一张表（`RegisterTraceExporter` / `RegisterMetricReader`），**按需注册**：只想要 traces 用 `console` 就只注册 traces 那一条，metrics 不受影响。内置 HTTP 是两张表里的默认条目（不需要注册，也可以用 `ProtocolHTTP` 作 key 覆盖）。表的 key 既可以是 OTLP 协议（由 `OTEL_EXPORTER_OTLP_PROTOCOL` 选中），也可以是 `OTEL_TRACES_EXPORTER` / `OTEL_METRICS_EXPORTER` 的取值（例如 `console`，命中后不需要 endpoint）：

```go
otel.RegisterTraceExporter("console", func(context.Context) (tracesdk.SpanExporter, error) {
    return stdouttrace.New(stdouttrace.WithPrettyPrint())
})
// OTEL_TRACES_EXPORTER=console
```

`console` / `prometheus` 这类实现不在 gost 依赖里，由使用方自己 `go get` 并注册；gost 只提供「名字 → 导出器」的机制。

环境变量值是非法或未注册的，`Init` 一开头就报错（不静默降级、也不等到真要建导出器时才报）。

## 环境变量

`otel` 自己只读 6 个判定变量；其余（headers/压缩/超时/证书等连接参数、`OTEL_SERVICE_NAME`、`OTEL_RESOURCE_ATTRIBUTES`、`OTEL_TRACES_SAMPLER`）由 SDK 与导出器自动读取。服务名优先级：`Init` 参数 > `OTEL_SERVICE_NAME` / `OTEL_RESOURCE_ATTRIBUTES`（后者经 SDK 的 `resource.Default()`，进程内只读一次），都没有则用 SDK 默认的 `unknown_service:*`。

| 变量 | 取值 | 行为 |
| --- | --- | --- |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | 任意 | 出现即视为「要导出」，作为 traces/metrics 的兜底端点 |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | 任意 | 同上，traces 专用 |
| `OTEL_EXPORTER_OTLP_METRICS_ENDPOINT` | 任意 | 同上，metrics 专用 |
| `OTEL_TRACES_EXPORTER` | 空 / `otlp` | 按 endpoint 导出；直接写 `otlp` 却没配 endpoint 会报错 |
| | `none` | 关闭导出；span 仍本地录制，日志 trace_id 照常可用 |
| | 已注册的名字（如 `console`） | 用 `RegisterTraceExporter` 注册的实现；不需要 endpoint |
| | 其它 | 报错，不静默降级 |
| `OTEL_METRICS_EXPORTER` | 空 / `otlp` / `none` / 已注册的名字 | 同上（metrics 侧注册函数是 `RegisterMetricReader`） |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | 空 / `http/protobuf` | 内置 OTLP/HTTP |
| | 已注册的值（如 `grpc`） | 用注册的导出器，见上一节 |
| | 其它 | 报错 |

没有配置任何 endpoint 就等同于不需要导出：不创建导出器、不报错；此时 span 仍会本地录制，日志里的 trace_id 照常可用。

```go
if err := otel.Init("my-app"); err != nil {   // 最简形式；Init("") 则走 OTEL_SERVICE_NAME
    panic(err)
}
defer func() { _ = otel.Shutdown(context.Background()) }()
```

`Shutdown` 幂等，未初始化时调用返回 nil；重复 `Init` 会用新的一对 provider 覆盖包内记录，旧的那对不会自动关闭（进程级组件按约定只初始化一次）。

## 安装

```shell
go get github.com/lpphub/gost
```
