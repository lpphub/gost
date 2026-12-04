package obs

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/lpphub/gost/log"
	"github.com/redis/go-redis/extra/rediscmd/v9"
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel"
)

// RedisConfig 是 Redis 日志的配置。
type RedisConfig struct {
	// SlowThreshold 超过即按 warn 记一条（0 用默认 100ms）。
	SlowThreshold time.Duration
	// CmdMaxLen 日志里命令的最大长度（0 用默认 1024）。
	CmdMaxLen int
	// CallerSkip 调用栈跳过的层数。
	CallerSkip int
	// Level 低于该级别不打。
	Level zerolog.Level
}

// RedisLogger 把 go-redis 的钩子接到 zerolog，走 log.Ctx(ctx) 所以自动带 trace 字段。
type RedisLogger struct {
	cfg RedisConfig
}

func NewRedisLogger(cfg RedisConfig) *RedisLogger {
	if cfg.SlowThreshold == 0 {
		cfg.SlowThreshold = 100 * time.Millisecond
	}
	if cfg.CmdMaxLen == 0 {
		cfg.CmdMaxLen = 1024
	}
	return &RedisLogger{cfg: cfg}
}

func (l *RedisLogger) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		start := time.Now()
		conn, err := next(ctx, network, addr)
		cost := time.Since(start).Milliseconds()

		if err != nil {
			if ev := l.event(ctx, zerolog.ErrorLevel); ev != nil {
				ev.Err(err).Str("addr", addr).Int64("cost_ms", cost).Msg("redis connect failed")
			}
		} else if ev := l.event(ctx, zerolog.InfoLevel); ev != nil {
			ev.Str("addr", addr).Int64("cost_ms", cost).Msg("redis connected")
		}
		return conn, err
	}
}

func (l *RedisLogger) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmd)
		l.logResult(ctx, err, time.Since(start), l.buildCmd(cmd), "redis", "redis")
		return err
	}
}

func (l *RedisLogger) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		start := time.Now()
		err := next(ctx, cmds)
		l.logResult(ctx, err, time.Since(start), l.buildPipelineCmd(cmds), "redis pipeline", "redis pipeline")
		return err
	}
}

func (l *RedisLogger) logResult(ctx context.Context, err error, elapsed time.Duration,
	cmd, okMsg, slowMsg string) {
	switch {
	case err != nil && !errors.Is(err, redis.Nil):
		if ev := l.event(ctx, zerolog.ErrorLevel); ev != nil {
			ev.Err(err).Str("cmd", cmd).Int64("cost_ms", elapsed.Milliseconds()).Msg(slowMsg + " error")
		}
	case l.cfg.SlowThreshold > 0 && elapsed > l.cfg.SlowThreshold:
		if ev := l.event(ctx, zerolog.WarnLevel); ev != nil {
			ev.Str("cmd", cmd).Int64("cost_ms", elapsed.Milliseconds()).Msg(slowMsg + " slow")
		}
	case l.cfg.Level <= zerolog.InfoLevel:
		if ev := l.event(ctx, zerolog.InfoLevel); ev != nil {
			ev.Str("cmd", cmd).Int64("cost_ms", elapsed.Milliseconds()).Msg(okMsg + " done")
		}
	}
}

func (l *RedisLogger) event(ctx context.Context, level zerolog.Level) *zerolog.Event {
	if l.cfg.Level != zerolog.DebugLevel && level < l.cfg.Level {
		return nil
	}
	var ev *zerolog.Event
	switch level {
	case zerolog.InfoLevel:
		ev = log.Ctx(ctx).Info()
	case zerolog.WarnLevel:
		ev = log.Ctx(ctx).Warn()
	case zerolog.ErrorLevel:
		ev = log.Ctx(ctx).Error()
	default:
		return nil
	}
	return withCaller(ev, l.cfg.CallerSkip)
}

func (l *RedisLogger) buildCmd(cmd redis.Cmder) string {
	return truncate(rediscmd.CmdString(cmd), l.cfg.CmdMaxLen)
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
		if i >= 5 {
			sb.WriteString("... (")
			sb.WriteString(strconv.Itoa(len(cmds) - 5))
			sb.WriteString(" more)")
			break
		}
		sb.WriteString(rediscmd.CmdString(cmd))
	}
	return truncate(sb.String(), l.cfg.CmdMaxLen)
}

type redisOptions struct {
	cfg   RedisConfig
	trace bool
}

// RedisOption 配置 Redis 埋点。
type RedisOption func(*redisOptions)

// WithRedisConfig 设定日志阈值与级别（默认只记慢命令与错误）。
func WithRedisConfig(cfg RedisConfig) RedisOption { return func(o *redisOptions) { o.cfg = cfg } }

// WithRedisTrace 额外给每条命令建 span。
func WithRedisTrace() RedisOption { return func(o *redisOptions) { o.trace = true } }

// Redis 给 go-redis 接上日志（默认）与可选追踪。
func Redis(client *redis.Client, opts ...RedisOption) *redis.Client {
	o := redisOptions{cfg: RedisConfig{Level: zerolog.WarnLevel}}
	for _, opt := range opts {
		opt(&o)
	}
	client.AddHook(NewRedisLogger(o.cfg))
	if o.trace {
		if err := redisotel.InstrumentTracing(client); err != nil {
			otel.Handle(err)
		}
	}
	return client
}
