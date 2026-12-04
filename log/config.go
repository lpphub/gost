package log

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
)

type (
	Event = zerolog.Event
	Level = zerolog.Level
)

func newZerolog(cfg *config) zerolog.Logger {
	zerolog.TimeFieldFormat = "2006-01-02 15:04:05.000Z07:00"
	zerolog.CallerMarshalFunc = callerShortFunc

	l := zerolog.New(cfg.writer()).
		Level(cfg.level).With().Timestamp().Logger()
	// Hook 返回派生的 logger，必须在这里落成新的基准，否则挂不上。
	if len(cfg.hooks) > 0 {
		l = l.Hook(cfg.hooks...)
	}
	return l
}

type config struct {
	level   Level
	outputs []io.Writer
	hooks   []zerolog.Hook
}

type Option func(*config)

func defaultConfig() *config {
	return &config{
		level:   zerolog.InfoLevel,
		outputs: []io.Writer{os.Stdout},
	}
}

// WithHook 挂一个 zerolog.Hook。Hook 能拿到 Event 携带的 ctx（见 Context.Ctx），
// 适合做「按当前 span 注入 trace 字段」这类逐行加工；不要用它写业务字段（它拿不到 gin.Context）。
func WithHook(hooks ...zerolog.Hook) Option {
	return func(c *config) {
		c.hooks = append(c.hooks, hooks...)
	}
}

func WithLevel(level Level) Option {
	return func(c *config) {
		c.level = level
	}
}

// WithWriter adds a log output sink. Pass it multiple times to write to
// several sinks at once (they are combined with io.MultiWriter).
func WithWriter(w io.Writer) Option {
	return func(c *config) {
		c.outputs = append(c.outputs, w)
	}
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
