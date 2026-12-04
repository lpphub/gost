package log

import (
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

// TraceHook 逐行从 Event 的 ctx 取当前 span 补 trace 字段（嵌套不会重复、不会拿到祖先）。
type TraceHook struct {
	// SpanID 控制是否输出 span_id。只想要链路标识时关掉，日志更短。
	SpanID bool
}

func (h TraceHook) Run(e *zerolog.Event, _ zerolog.Level, _ string) {
	ctx := e.GetCtx()
	if ctx == nil {
		return
	}
	sc := trace.SpanFromContext(ctx).SpanContext()
	if !sc.IsValid() {
		return
	}
	e.Str("trace_id", sc.TraceID().String())
	if h.SpanID {
		e.Str("span_id", sc.SpanID().String())
	}
}
