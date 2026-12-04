package obs

import (
	"context"
	"time"

	"github.com/lpphub/gost/log"
	"github.com/rs/zerolog"
)

// loggerDefaults 是 GORM / Redis 日志共用的四个旋钮：两个适配器只差默认慢阈值。
type loggerDefaults struct {
	SlowThreshold time.Duration
	MaxLen        int
	CallerSkip    int
	Level         zerolog.Level
}

// withDefaults 补齐未设置项；slow 是各自默认的慢阈值。
func (c loggerDefaults) withDefaults(slow time.Duration) loggerDefaults {
	if c.SlowThreshold == 0 {
		c.SlowThreshold = slow
	}
	if c.MaxLen == 0 {
		c.MaxLen = 1024
	}
	return c
}

// event 按级别取一条带 ctx 的 event；低于配置级别返回 nil（调用方据此跳过格式化开销）。
func event(ctx context.Context, min, level zerolog.Level, callerSkip int) *zerolog.Event {
	if level < min {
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
	if callerSkip > 0 {
		ev = ev.Caller(callerSkip)
	}
	return ev
}

// classify 把「出错 / 慢 / 正常」压成一条级别 + 文案，两个适配器共用同一套判定。
func classify(failed bool, elapsed time.Duration, slow time.Duration, msg string) (zerolog.Level, string) {
	switch {
	case failed:
		return zerolog.ErrorLevel, msg + " error"
	case slow > 0 && elapsed > slow:
		return zerolog.WarnLevel, msg + " slow"
	default:
		return zerolog.InfoLevel, msg + " done"
	}
}

func truncate(s string, maxLen int) string {
	if maxLen > 0 && len(s) > maxLen {
		return s[:maxLen] + " ...[truncated]"
	}
	return s
}
