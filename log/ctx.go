package log

import (
	"context"

	"github.com/rs/zerolog"
)

// Ctx 取 ctx 里的 logger（zerolog 别名）；没存则拿到全局 logger，不含 trace 字段。
var Ctx = zerolog.Ctx

// Bind 只把 ctx 挂到 logger 上（不动字段），让 TraceHook 能取到当前 span。
func Bind(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return attach(ctx, Ctx(ctx))
}

// WithFields 追加业务字段并顺手挂 ctx；奇数个参数时最后一项被忽略。
func WithFields(ctx context.Context, kv ...any) context.Context {
	if len(kv) == 0 {
		return Bind(ctx)
	}
	logger := Ctx(ctx).With().Fields(kv).Logger()
	return attach(ctx, &logger)
}

// attach 把 ctx 挂到 logger 上并存回 ctx（Ctx 是值接收者，必须接住返回值）。
func attach(ctx context.Context, l *zerolog.Logger) context.Context {
	logger := l.With().Ctx(ctx).Logger()
	return logger.WithContext(ctx)
}
