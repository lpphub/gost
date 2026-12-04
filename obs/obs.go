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
	// Level 是日志级别；0（Debug）视作未设置，按 Info 处理。
	Level zerolog.Level
	// Writers 是日志输出；为空时写 stdout。
	Writers []io.Writer
	// SpanID 控制日志是否输出 span_id（默认 true）。
	SpanID bool
	// NoTrace 关闭 span 字段注入，只保留纯日志（排查「是不是 hook 引起的」时用）。
	NoTrace bool
}

// Init 装配日志与追踪：日志挂 TraceHook，trace 建进程级 provider。
//
// 边界（HTTP 中间件 / 定时任务入口）需要让 ctx 里的 logger 携带 ctx，
// 调 Gin(...) 或 Start(...) 时已自动完成，业务代码无需关心。
func Init(cfg Config) error {
	level := cfg.Level
	if level == zerolog.DebugLevel {
		level = zerolog.InfoLevel
	}

	opts := make([]log.Option, 0, 3)
	opts = append(opts, log.WithLevel(level))
	for _, w := range cfg.Writers {
		opts = append(opts, log.WithWriter(w))
	}
	if !cfg.NoTrace {
		opts = append(opts, log.WithHook(log.TraceHook{SpanID: cfg.SpanID}))
	}
	log.Init(opts...)

	return otel.Init(cfg.Service)
}

// Shutdown 刷出未发送的 span/metric。进程退出前必须调用，否则最后一批 trace 会丢。
func Shutdown(ctx context.Context) error {
	return otel.Shutdown(ctx)
}
