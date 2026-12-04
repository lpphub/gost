package log

import (
	"io"

	"github.com/rs/zerolog"
)

// 与 zerolog 同名类型的别名：调用方不必再 import zerolog 就能写 Level / Event。
type (
	Event = zerolog.Event
	Level = zerolog.Level
)

// Option 是 Init 的配置项。
type Option func(*config)

// WithLevel 设置最低输出级别。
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

// WithHook 挂一个 zerolog.Hook。Hook 能拿到 Event 携带的 ctx（见 Context.Ctx），
// 适合做「按当前 span 注入 trace 字段」这类逐行加工；不要用它写业务字段（它拿不到 gin.Context）。
func WithHook(hooks ...zerolog.Hook) Option {
	return func(c *config) {
		c.hooks = append(c.hooks, hooks...)
	}
}

// WithTimeFormat 设置时间字段格式（默认 "2006-01-02 15:04:05.000Z07:00"）。
func WithTimeFormat(format string) Option {
	return func(c *config) {
		c.timeFormat = format
	}
}

// WithCaller 在每条日志上附带调用点（短路径 + 行号）。
func WithCaller(enabled bool) Option {
	return func(c *config) {
		c.caller = enabled
	}
}
