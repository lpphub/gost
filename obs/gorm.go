package obs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rs/zerolog"
	"github.com/uptrace/opentelemetry-go-extra/otelgorm"
	"go.opentelemetry.io/otel"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// SQLConfig 是 GORM 日志与追踪的配置。零值 = 只记慢查询与错误（warn 起）。
type SQLConfig struct {
	SlowThreshold time.Duration // 超过即按 warn 记一条（默认 2s）
	MaxLen        int           // 日志里 SQL 的最大长度（默认 1024）
	CallerSkip    int           // 调用栈跳过层数
	Level         zerolog.Level // 输出下限；零值（Debug）表示全打
	Trace         bool          // 每条 SQL 额外建一个 span（trace 体积会明显变大）
}

// SQLLogger 把 GORM 的 SQL 日志接到 zerolog，走 log.Ctx(ctx) 所以自动带 trace 字段。
type SQLLogger struct {
	cfg loggerDefaults
}

func NewSQLLogger(cfg SQLConfig) gormlogger.Interface {
	return &SQLLogger{cfg: loggerDefaults{
		SlowThreshold: cfg.SlowThreshold, MaxLen: cfg.MaxLen,
		CallerSkip: cfg.CallerSkip, Level: cfg.Level,
	}.withDefaults(2 * time.Second)}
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
	if ev := event(ctx, l.cfg.Level, zerolog.InfoLevel, l.cfg.CallerSkip); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Warn(ctx context.Context, msg string, data ...any) {
	if ev := event(ctx, l.cfg.Level, zerolog.WarnLevel, l.cfg.CallerSkip); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Error(ctx context.Context, msg string, data ...any) {
	if ev := event(ctx, l.cfg.Level, zerolog.ErrorLevel, l.cfg.CallerSkip); ev != nil {
		ev.Msg(fmt.Sprintf(msg, data...))
	}
}

func (l *SQLLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	realErr := err != nil && !errors.Is(err, gorm.ErrRecordNotFound)
	level, msg := classify(realErr, elapsed, l.cfg.SlowThreshold, "sql")

	ev := event(ctx, l.cfg.Level, level, l.cfg.CallerSkip)
	if ev == nil {
		return
	}
	// fc() 会做参数格式化（reflect + regexp），只在真要打日志时调用。
	sql, rows := fc()
	ev.Str("sql", truncate(sql, l.cfg.MaxLen)).
		Int64("rows", rows).
		Int64("cost_ms", elapsed.Milliseconds())
	if realErr {
		ev = ev.Err(err)
	}
	ev.Msg(msg)
}

// SQL 给 GORM 接上日志（默认 warn 起：只记慢查询与错误）与可选追踪。
func SQL(db *gorm.DB, cfg SQLConfig) *gorm.DB {
	db = db.Session(&gorm.Session{Logger: NewSQLLogger(cfg)})
	if cfg.Trace {
		if err := db.Use(otelgorm.NewPlugin()); err != nil {
			otel.Handle(err)
		}
	}
	return db
}
