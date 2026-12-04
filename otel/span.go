package otel

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

const instrumentationName = "github.com/lpphub/gost/otel"

// Span 在 ctx 上开启一个 span，返回派生的 context 与该 span。
func Span(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	return otel.Tracer(instrumentationName).Start(ctx, name, opts...)
}

// SpanFrom 返回 ctx 上的当前 span（没有则返回 noop）。业务代码用它取 trace 信息，
// 不必再直接 import go.opentelemetry.io/otel/trace。
func SpanFrom(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}
