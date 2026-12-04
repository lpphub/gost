package log

import (
	"context"

	"github.com/rs/zerolog"
)

// Ctx 取 ctx 里当前的 logger（zerolog.Ctx 的别名）。没有则拿到全局 logger，因此不带 trace 字段。
var Ctx = zerolog.Ctx

// Bind 让 ctx 里的 logger 携带 ctx 本身，使 TraceHook 能从 Event 里取到 span。
//
// 只挂 ctx、不追加任何字段，所以 ctx logger 上已有的字段（user_id 等）全部保留。
// 边界（HTTP 中间件 / 定时任务 / goroutine）调一次即可，业务代码照旧用 Ctx(ctx)。
func Bind(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return attach(ctx, Ctx(ctx))
}

// WithFields 在 ctx 的 logger 上追加业务字段（user_id / job_id 等）并顺手挂上 ctx，
// 之后的 Ctx(ctx) 都带这些字段。奇数个参数时最后一项被忽略（与 zerolog.Fields 一致）。
func WithFields(ctx context.Context, kv ...any) context.Context {
	if len(kv) == 0 {
		return Bind(ctx)
	}
	logger := Ctx(ctx).With().Fields(kv).Logger()
	return attach(ctx, &logger)
}

// attach 把 ctx 挂到 logger 上并存回 ctx。
//
// 注意这里有两个同名的东西：Ctx(ctx) 是「从 ctx 取 logger」，
// Context.Ctx(ctx) 是「把这个 ctx 挂到 logger 上供 hook 使用」。zerolog 只有后者能设置
// logger 的 ctx，两者不能省。
func attach(ctx context.Context, l *zerolog.Logger) context.Context {
	// Ctx 是值接收者：必须接住返回值，否则设置丢在副本上。
	logger := l.With().Ctx(ctx).Logger()
	return logger.WithContext(ctx)
}
