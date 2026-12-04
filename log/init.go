package log

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

var std *zerolog.Logger

func Init(opts ...Option) {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}
	l := newZerolog(o)
	std = &l
	zerolog.DefaultContextLogger = std
}

// L 返回全局 logger（不含 trace 字段：它没有 ctx）。需要 trace 时用 Ctx(ctx)。
func L() *zerolog.Logger {
	if std == nil {
		l := zerolog.Nop()
		return &l
	}
	return std
}

func newZerolog(o *options) zerolog.Logger {
	zerolog.TimeFieldFormat = o.timeFormat
	zerolog.CallerMarshalFunc = callerShortFunc
	// Dur 字段默认输出整数毫秒（zerolog 默认是带小数的毫秒，和 latency_ms/cost_ms 不齐）。
	zerolog.DurationFieldUnit = o.durUnit
	zerolog.DurationFieldFormat = o.durFormat

	l := zerolog.New(o.writer()).Level(o.level).With().Timestamp().Logger()
	// Hook 返回派生的 logger，必须在这里落成新的基准，否则挂不上。
	if len(o.hooks) > 0 {
		l = l.Hook(o.hooks...)
	}
	return l
}

func callerShortFunc(_ uintptr, file string, line int) string {
	parts := strings.Split(filepath.ToSlash(file), "/")
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return strings.Join(parts, "/") + ":" + strconv.Itoa(line)
}
