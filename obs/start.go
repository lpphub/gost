package obs

import (
	"context"

	"github.com/lpphub/gost/log"
	"github.com/lpphub/gost/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Start 是没有 HTTP 入口的执行边界：开 span 并挂 ctx，之后每行日志都带 trace 字段。
func Start(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return ChildSpan(ctx, name, attrs...)
}

// ChildSpan 开一个「会在日志里露脸」的子 span：建完立刻 Bind，用返回的 ctx 打日志才会带该 span 的 id。
// 只想在 trace 上多一段、不关心日志归属时，直接用 otel.Span 即可（不 Bind 才有这个区别）。
func ChildSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	ctx, span := otel.Span(ctx, name, trace.WithAttributes(attrs...))
	return log.Bind(ctx), span
}
