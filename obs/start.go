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
	ctx, span := otel.Span(ctx, name, trace.WithAttributes(attrs...))
	return log.Bind(ctx), span
}
