package obs

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/lpphub/gost/log"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// 超过阈值的 SQL 记一条 warn，并带上当前 span 的 trace 字段。
func TestSQLLoggerLogsSlowQueryWithTrace(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf), log.WithHook(log.TraceHook{SpanID: true}))

	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(old)
		_ = tp.Shutdown(context.Background())
	})

	ctx, span := tp.Tracer("test").Start(context.Background(), "db")
	defer span.End()
	ctx = log.Bind(ctx)

	l := NewSQLLogger(SQLConfig{SlowThreshold: 10 * time.Millisecond, Level: zerolog.WarnLevel})
	l.Trace(ctx, time.Now().Add(-time.Second), func() (string, int64) { return "select * from t", 1 }, nil)

	line := buf.String()
	if !strings.Contains(line, "slow query") {
		t.Fatalf("want slow query log, got: %s", line)
	}
	if strings.Count(line, `"trace_id":`) != 1 {
		t.Errorf("trace_id should appear once: %s", line)
	}
	if !strings.Contains(line, `"sql":"select * from t"`) {
		t.Errorf("sql should be logged: %s", line)
	}
}

// 默认级别（warn）下正常 SQL 不打日志，避免每条 SQL 刷屏。
func TestSQLLoggerSkipsFastQueryAtWarnLevel(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf))

	l := NewSQLLogger(SQLConfig{SlowThreshold: time.Second, Level: zerolog.WarnLevel})
	l.Trace(context.Background(), time.Now(), func() (string, int64) { return "select 1", 1 }, nil)

	if buf.Len() != 0 {
		t.Errorf("want no log for fast query, got: %s", buf.String())
	}
}
