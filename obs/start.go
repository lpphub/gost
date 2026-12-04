package obs

import (
	"context"

	"github.com/lpphub/gost/log"
	"github.com/lpphub/gost/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Start 是「没有 HTTP 入口」的执行边界：定时任务、后台协程、消息消费都用它起头。
// 它开一个 span，并让 ctx 里的 logger 携带 ctx —— 之后这个作用域里的 log.Ctx(ctx)
// 每行都会带上当前 span 的 trace_id/span_id。
func Start(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	opts := make([]trace.SpanStartOption, 0, 1)
	if len(attrs) > 0 {
		opts = append(opts, trace.WithAttributes(attrs...))
	}
	ctx, span := otel.Span(ctx, name, opts...)
	return log.Bind(ctx), span
}
