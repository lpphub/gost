package obs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lpphub/gost/log"
	"github.com/rs/zerolog"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"go.opentelemetry.io/otel"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// SQLConfig 是 GORM 日志的配置。
type SQLConfig struct {
	// SlowThreshold 超过即按 warn 记一条（0 用默认 2s）。
	SlowThreshold time.Duration
	// SQLMaxLen 日志里 SQL 的最大长度（0 用默认 1024）。
	SQLMaxLen int
	// CallerSkip 调用栈跳过的层数（指向业务调用点）。
	CallerSkip int
	// Level 低于该级别不打（0 表示按 Info 全打）。
	Level zerolog.Level
}

// SQLLogger 把 GORM 的 SQL 日志接到 zerolog，走 log.Ctx(ctx) 所以自动带 trace 字段。
type SQLLogger struct {
	cfg SQLConfig
}

func NewSQLLogger(cfg SQLConfig) gormlogger.Interface {
	if cfg.SlowThreshold == 0 {
		cfg.SlowThreshold = 2 * time.Second
	}
	if cfg.SQLMaxLen == 0 {
		cfg.SQLMaxLen = 1024
	}
	return &SQLLogger{cfg: cfg}
}

func (l *SQLLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	cfg := l.cfg
	switch level {
	case gormlogger.Silent:
		cfg.Level = zerolog.Disabled
	case gormlogger.Error:
		cfg.Level = zerolog.ErrorLevel
	case gormlogger.Warn:
		cfg.Level = zerolog.WarnLevel
	case gormlogger.Info:
		cfg.Level = zerolog.InfoLevel
	}
	return &SQLLogger{cfg: cfg}
}

func (l *SQLLogger) Info(ctx context.Context, msg string, data ...any) {
	if ev := l.event(ctx, zerolog.InfoLevel); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Warn(ctx context.Context, msg string, data ...any) {
	if ev := l.event(ctx, zerolog.WarnLevel); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Error(ctx context.Context, msg string, data ...any) {
	if ev := l.event(ctx, zerolog.ErrorLevel); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	sql = truncate(sql, l.cfg.SQLMaxLen)

	switch {
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound):
		if ev := l.event(ctx, zerolog.ErrorLevel); ev != nil {
			ev.Err(fmt.Errorf("query error: %w", err)).
				Str("sql", sql).Int64("rows", rows).Int64("cost_ms", elapsed.Milliseconds()).Msg("sql error")
		}
	case l.cfg.SlowThreshold > 0 && elapsed > l.cfg.SlowThreshold:
		if ev := l.event(ctx, zerolog.WarnLevel); ev != nil {
			ev.Str("sql", sql).Int64("rows", rows).Int64("cost_ms", elapsed.Milliseconds()).Msg("slow query")
		}
	case l.cfg.Level <= zerolog.InfoLevel:
		if ev := l.event(ctx, zerolog.InfoLevel); ev != nil {
			ev.Str("sql", sql).Int64("rows", rows).Int64("cost_ms", elapsed.Milliseconds()).Msg("sql done")
		}
	}
}

func (l *SQLLogger) event(ctx context.Context, level zerolog.Level) *zerolog.Event {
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

type sqlOptions struct {
	cfg   SQLConfig
	trace bool
}

// SQLOption 配置 SQL 埋点。
type SQLOption func(*sqlOptions)

// WithSQLConfig 设定日志阈值与级别（默认只记慢查询与错误）。
func WithSQLConfig(cfg SQLConfig) SQLOption { return func(o *sqlOptions) { o.cfg = cfg } }

// WithSQLTrace 额外把每条 SQL 变成一个 span（会让 trace 体积明显变大，按需开）。
func WithSQLTrace() SQLOption { return func(o *sqlOptions) { o.trace = true } }

// SQL 给 GORM 接上日志（默认）与可选追踪。默认日志级别是 warn：
// 只记慢查询与错误，避免每条 SQL 都刷一行。
func SQL(db *gorm.DB, opts ...SQLOption) *gorm.DB {
	o := sqlOptions{cfg: SQLConfig{Level: zerolog.WarnLevel}}
	for _, opt := range opts {
		opt(&o)
	}
	db = db.Session(&gorm.Session{Logger: NewSQLLogger(o.cfg)})
	if o.trace {
		if err := db.Use(otelgorm.NewPlugin()); err != nil {
			otel.Handle(err)
		}
	}
	return db
}
