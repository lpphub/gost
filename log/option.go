package log

import (
	"io"
	"os"
	"time"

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
	durUnit    time.Duration
	durFormat  string
}

func defaultOptions() *options {
	return &options{
		level:      zerolog.InfoLevel,
		outputs:    []io.Writer{os.Stdout},
		timeFormat: "2006-01-02 15:04:05.000Z07:00",
		durUnit:    time.Millisecond,
		durFormat:  zerolog.DurationFormatInt,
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

// WithWriter 追加日志输出端；多次传入会同时写入。
func WithWriter(w io.Writer) Option {
	return func(o *options) {
		o.outputs = append(o.outputs, w)
	}
}

// WithHook 挂 zerolog.Hook 做逐行加工（拿不到 gin.Context，别用它写业务字段）。
func WithHook(hooks ...zerolog.Hook) Option {
	return func(o *options) {
		o.hooks = append(o.hooks, hooks...)
	}
}

// WithDurationUnit 设置 Dur 字段的计量单位（默认毫秒）。
func WithDurationUnit(unit time.Duration) Option {
	return func(o *options) {
		if unit > 0 {
			o.durUnit = unit
		}
	}
}

// WithDurationFormat 设置 Dur 字段的数值形态：zerolog.DurationFormatInt（默认）或 DurationFormatFloat。
func WithDurationFormat(format string) Option {
	return func(o *options) {
		if format != "" {
			o.durFormat = format
		}
	}
}

// WithTimeFormat 设置时间字段格式（默认 "2006-01-02 15:04:05.000Z07:00"）。
func WithTimeFormat(format string) Option {
	return func(o *options) {
		o.timeFormat = format
	}
}
