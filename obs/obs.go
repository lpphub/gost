// Package obs 是「日志 + 追踪」的装配口：把 gost/log 与 gost/otel 一次装齐，
// 并托管 gin / gorm / redis 的埋点，让业务侧只写 log.Ctx(ctx) 就能带出 trace。
package obs

import (
	"context"
	"io"

	"github.com/lpphub/gost/log"
	"github.com/lpphub/gost/otel"
	"github.com/rs/zerolog"
)

// Config 是进程级可观测性配置。
type Config struct {
	// Service 是 trace 里的服务名。
	Service string
	// Level 是日志级别；nil 表示沿用 log 的默认（Info）。想开 Debug 就显式给指针。
	Level *zerolog.Level
	// Writers 是日志输出；为空时写 stdout。
	Writers []io.Writer
	// OmitSpanID 关闭 span_id 输出（默认输出，便于在 tracing 后端定位到具体 span）。
	OmitSpanID bool
	// NoTrace 关闭 span 字段注入，只保留纯日志（排查「是不是 hook 引起的」时用）。
	NoTrace bool
}

// Init 装配日志与追踪：日志挂 TraceHook，trace 建进程级 provider。
//
// 边界（HTTP 中间件 / 定时任务入口）需要让 ctx 里的 logger 携带 ctx，
// 调 Gin(...) 或 Start(...) 时已自动完成，业务代码无需关心。
func Init(cfg Config) error {
	// 先装 trace：provider 起不来就整体失败，避免出现「日志已挂 hook、trace 却没有出口」的半初始化进程。
	if err := otel.Init(cfg.Service); err != nil {
		return err
	}
	service = cfg.Service

	opts := make([]log.Option, 0, 4)
	if cfg.Level != nil {
		opts = append(opts, log.WithLevel(*cfg.Level))
	}
	for _, w := range cfg.Writers {
		opts = append(opts, log.WithWriter(w))
	}
	if !cfg.NoTrace {
		opts = append(opts, log.WithHook(log.TraceHook{SpanID: !cfg.OmitSpanID}))
	}
	log.Init(opts...)
	return nil
}

// service 是 Init 记下的服务名：Gin 默认沿用它，避免每个路由再写一遍。
var service string

// Shutdown 刷出未发送的 span/metric。进程退出前必须调用，否则最后一批 trace 会丢。
func Shutdown(ctx context.Context) error {
	return otel.Shutdown(ctx)
}
