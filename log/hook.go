package log

import (
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel/trace"
)

// TraceHook 在每条日志产出时，从 Event 携带的 ctx 里取当前 span 并补上 trace 字段。
//
// 好处是「一行只写一次」：无论嵌套多少层 span，都不会出现两组 trace_id/span_id；
// 拿到的也一定是当前（最内层）span，而不是某个祖先。代价是每行多一次
// SpanFromContext（有 span 时几十 ns），相对 JSON 序列化可以忽略。
//
// 用法：Init(WithHook(TraceHook{}))；边界处调 Bind(ctx) 让 logger 携带 ctx。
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
