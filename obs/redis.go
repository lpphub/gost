package obs

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/extra/rediscmd/v9"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel"
)

// RedisConfig 是 Redis 日志与追踪的配置。零值 = 只记慢命令与错误（warn 起）。
type RedisConfig struct {
	SlowThreshold time.Duration // 超过即按 warn 记一条（默认 100ms）
	MaxLen        int           // 日志里命令的最大长度（默认 1024）
	CallerSkip    int           // 调用栈跳过层数
	Level         zerolog.Level // 输出下限；零值（Debug）表示全打
	Trace         bool          // 每条命令额外建一个 span
}

// RedisLogger 把 go-redis 的钩子接到 zerolog，走 log.Ctx(ctx) 所以自动带 trace 字段。
type RedisLogger struct {
	cfg loggerDefaults
}

func NewRedisLogger(cfg RedisConfig) *RedisLogger {
	return &RedisLogger{cfg: loggerDefaults{
		SlowThreshold: cfg.SlowThreshold, MaxLen: cfg.MaxLen,
		CallerSkip: cfg.CallerSkip, Level: cfg.Level,
	}.withDefaults(100 * time.Millisecond)}
}

func (l *RedisLogger) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		start := time.Now()
		conn, err := next(ctx, network, addr)
		elapsed := time.Since(start)
		level, msg := classify(err != nil, elapsed, l.cfg.SlowThreshold, "redis connect")

		if ev := event(ctx, l.cfg.Level, level, l.cfg.CallerSkip); ev != nil {
			ev.Str("addr", addr).Int64("cost_ms", elapsed.Milliseconds())
			if err != nil {
				ev = ev.Err(err)
			}
			ev.Msg(msg)
		}
		return conn, err
	}
}

func (l *RedisLogger) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		l.logResult(ctx, err, time.Since(start), "redis", func() string { return l.buildCmd(cmd) })
		return err
	}
}

func (l *RedisLogger) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		l.logResult(ctx, err, time.Since(start), "redis pipeline", func() string { return l.buildPipelineCmd(cmds) })
		return err
	}
}

// logResult 只在真的要打日志时才格式化命令（CmdString 会分配并拷贝），默认 warn 级别下绝大多数命令直接跳过。
func (l *RedisLogger) logResult(ctx context.Context, err error, elapsed time.Duration, msg string, buildCmd func() string) {
	// redis.Nil 是未命中，不是错误。
	level, text := classify(err != nil && !isRedisNil(err), elapsed, l.cfg.SlowThreshold, msg)

	ev := event(ctx, l.cfg.Level, level, l.cfg.CallerSkip)
	if ev == nil {
		return
	}
	ev.Str("cmd", buildCmd()).Int64("cost_ms", elapsed.Milliseconds())
	if err != nil && !isRedisNil(err) {
		ev = ev.Err(err)
	}
	ev.Msg(text)
}

func isRedisNil(err error) bool { return err == redis.Nil }

func (l *RedisLogger) buildCmd(cmd redis.Cmder) string {
	return truncate(rediscmd.CmdString(cmd), l.cfg.MaxLen)
}

func (l *RedisLogger) buildPipelineCmd(cmds []redis.Cmder) string {
	if len(cmds) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, cmd := range cmds {
		if i > 0 {
			sb.WriteString("; ")
		}
		if i == 5 {
			sb.WriteString("... (")
			sb.WriteString(strconv.Itoa(len(cmds) - 5))
			sb.WriteString(" more)")
			break
		}
		sb.WriteString(rediscmd.CmdString(cmd))
		if sb.Len() >= l.cfg.MaxLen {
			break
		}
	}
	return truncate(sb.String(), l.cfg.MaxLen)
}

// Redis 给 go-redis 接上日志（默认 warn 起）与可选追踪。
func Redis(client *redis.Client, cfg RedisConfig) *redis.Client {
	client.AddHook(NewRedisLogger(cfg))
	if cfg.Trace {
		if err := redisotel.InstrumentTracing(client); err != nil {
			otel.Handle(err)
		}
	}
	return client
}
