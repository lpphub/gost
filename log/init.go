package log

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

var std *zerolog.Logger

func Init(opts ...Option) {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}
	l := newZerolog(cfg)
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

type config struct {
	level      Level
	outputs    []io.Writer
	hooks      []zerolog.Hook
	timeFormat string
	caller     bool
}

func defaultConfig() *config {
	return &config{
		level:      zerolog.InfoLevel,
		outputs:    []io.Writer{os.Stdout},
		timeFormat: "2006-01-02 15:04:05.000Z07:00",
	}
}

func newZerolog(cfg *config) zerolog.Logger {
	zerolog.TimeFieldFormat = cfg.timeFormat
	zerolog.CallerMarshalFunc = callerShortFunc

	builder := zerolog.New(cfg.writer()).Level(cfg.level).With().Timestamp()
	if cfg.caller {
		builder = builder.Caller()
	}
	l := builder.Logger()
	// Hook 返回派生的 logger，必须在这里落成新的基准，否则挂不上。
	if len(cfg.hooks) > 0 {
		l = l.Hook(cfg.hooks...)
	}
	return l
}

func (c *config) writer() io.Writer {
	if len(c.outputs) == 1 {
		return c.outputs[0]
	}
	return io.MultiWriter(c.outputs...)
}

func callerShortFunc(_ uintptr, file string, line int) string {
	parts := strings.Split(filepath.ToSlash(file), "/")
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return strings.Join(parts, "/") + ":" + strconv.Itoa(line)
}
