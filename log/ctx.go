package log

import (
	"context"

	"github.com/rs/zerolog"
)

var Ctx = zerolog.Ctx

// Bind 让 ctx 里当前的 logger 携带 ctx 本身，使 TraceHook 能从 Event 里取到 span。
// 只挂 ctx、不追加任何字段，所以 ctx logger 上已有的字段（user_id 等）全部保留。
// 边界（HTTP 中间件 / 定时任务 / goroutine）调一次即可，业务代码照旧用 Ctx(ctx)。
func Bind(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	l := zerolog.Ctx(ctx).With().Ctx(ctx).Logger()
	return l.WithContext(ctx)
}

// Deprecated: 往 logger 字段里塞 trace id，嵌套时会输出两组 trace_id/span_id，
// 且子 span 想刷新只能重建 logger（丢掉其它字段）。改用 WithHook(TraceHook{}) + Bind。
func WithTrace(ctx context.Context, traceID, spanID string) context.Context {
	if traceID == "" {
		return ctx
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return zerolog.Ctx(ctx).With().
		Str("trace_id", traceID).
		Str("span_id", spanID).
		Logger().
		WithContext(ctx)
}
