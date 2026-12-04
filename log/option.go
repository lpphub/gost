package log

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

// 与 zerolog 同名类型的别名：调用方不必再 import zerolog 就能写 Level / Event。
type (
	Event = zerolog.Event
	Level = zerolog.Level
)

// options 是 Init 解析后的配置；只有本文件与 init.go 用到。
type options struct {
	level      Level
	outputs    []io.Writer
	hooks      []zerolog.Hook
	timeFormat string
}

func defaultOptions() *options {
	return &options{
		level:      zerolog.InfoLevel,
		outputs:    []io.Writer{os.Stdout},
		timeFormat: "2006-01-02 15:04:05.000Z07:00",
	}
}

func (o *options) writer() io.Writer {
	if len(o.outputs) == 1 {
		return o.outputs[0]
	}
	return io.MultiWriter(o.outputs...)
}

// Option 是 Init 的配置项。
type Option func(*options)

// WithLevel 设置最低输出级别。
func WithLevel(level Level) Option {
	return func(o *options) {
		o.level = level
	}
}

// WithWriter adds a log output sink. Pass it multiple times to write to
// several sinks at once (they are combined with io.MultiWriter).
func WithWriter(w io.Writer) Option {
	return func(o *options) {
		o.outputs = append(o.outputs, w)
	}
}

// WithHook 挂一个 zerolog.Hook。Hook 能拿到 Event 携带的 ctx（见 Context.Ctx），
// 适合做「按当前 span 注入 trace 字段」这类逐行加工；不要用它写业务字段（它拿不到 gin.Context）。
func WithHook(hooks ...zerolog.Hook) Option {
	return func(o *options) {
		o.hooks = append(o.hooks, hooks...)
	}
}

// WithTimeFormat 设置时间字段格式（默认 "2006-01-02 15:04:05.000Z07:00"）。
func WithTimeFormat(format string) Option {
	return func(o *options) {
		o.timeFormat = format
	}
}
