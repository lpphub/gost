package log

import (
	"context"

	"github.com/rs/zerolog"
)

var Ctx = zerolog.Ctx

// WithFields 在 ctx 的 logger 上追加业务字段（user_id / job_id 等）并顺手绑定 ctx，
// 之后的 Ctx(ctx) 都带这些字段。奇数个参数时最后一项被忽略（与 zerolog.Fields 一致）。
func WithFields(ctx context.Context, kv ...any) context.Context {
	if len(kv) == 0 {
		return Bind(ctx)
	}
	l := zerolog.Ctx(ctx).With().Fields(kv).Ctx(ctx).Logger()
	return l.WithContext(ctx)
}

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
