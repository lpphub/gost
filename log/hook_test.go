package log

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// withTracing 装一个真 provider，并把日志打到 buffer，返回读取函数。
func withTracing(t *testing.T) (*bytes.Buffer, *sdktrace.TracerProvider) {
	t.Helper()
	var buf bytes.Buffer
	Init(WithWriter(&buf), WithHook(TraceHook{SpanID: true}))

	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(old)
		_ = tp.Shutdown(context.Background())
	})
	return &buf, tp
}

// 一行日志里 trace_id/span_id 各出现一次，取值与当前 span 一致。
func TestTraceHookInjectsCurrentSpanOnce(t *testing.T) {
	buf, tp := withTracing(t)

	ctx, span := tp.Tracer("test").Start(context.Background(), "op")
	defer span.End()
	Ctx(Bind(ctx)).Info().Msg("line")

	line := lastLine(t, buf)
	sc := span.SpanContext()
	assertFieldCount(t, line, "trace_id", 1)
	assertFieldCount(t, line, "span_id", 1)
	if got := field(t, line, "trace_id"); got != sc.TraceID().String() {
		t.Errorf("trace_id = %q, want %q", got, sc.TraceID())
	}
	if got := field(t, line, "span_id"); got != sc.SpanID().String() {
		t.Errorf("span_id = %q, want %q", got, sc.SpanID())
	}
}

// 嵌套 span：trace_id 不变、span_id 跟着最内层走，且仍然各出现一次。
func TestTraceHookFollowsNestedSpan(t *testing.T) {
	buf, tp := withTracing(t)

	ctx, parent := tp.Tracer("test").Start(context.Background(), "parent")
	childCtx, child := tp.Tracer("test").Start(ctx, "child")
	defer parent.End()
	defer child.End()

	Ctx(Bind(childCtx)).Info().Msg("nested")

	line := lastLine(t, buf)
	assertFieldCount(t, line, "trace_id", 1)
	assertFieldCount(t, line, "span_id", 1)
	if got, want := field(t, line, "span_id"), child.SpanContext().SpanID().String(); got != want {
		t.Errorf("span_id = %q, want child %q", got, want)
	}
	if got, want := field(t, line, "trace_id"), parent.SpanContext().TraceID().String(); got != want {
		t.Errorf("trace_id = %q, want %q", got, want)
	}
}

// 没有 span 时不输出 trace 字段（而不是输出空串）。
func TestTraceHookSkipsWithoutSpan(t *testing.T) {
	buf, _ := withTracing(t)

	Ctx(Bind(context.Background())).Info().Msg("no span")

	line := lastLine(t, buf)
	if strings.Contains(line, "trace_id") {
		t.Errorf("line should not carry trace_id without span: %s", line)
	}
}

// Bind 只挂 ctx，不动已有字段：user_id 保留，trace_id 仍然只有一份。
func TestBindKeepsExistingFields(t *testing.T) {
	buf, tp := withTracing(t)

	base := Ctx(context.Background()).With().Str("user_id", "u1").Logger().WithContext(context.Background())
	ctx, span := tp.Tracer("test").Start(base, "op")
	defer span.End()

	Ctx(Bind(ctx)).Info().Msg("with fields")

	line := lastLine(t, buf)
	if got := field(t, line, "user_id"); got != "u1" {
		t.Errorf("user_id = %q, want u1", got)
	}
	assertFieldCount(t, line, "trace_id", 1)
}

// SpanID=false 时只输出 trace_id，日志更短。
func TestTraceHookWithoutSpanID(t *testing.T) {
	var buf bytes.Buffer
	Init(WithWriter(&buf), WithHook(TraceHook{}))
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(old)
		_ = tp.Shutdown(context.Background())
	})

	ctx, span := tp.Tracer("test").Start(context.Background(), "op")
	defer span.End()
	Ctx(Bind(ctx)).Info().Msg("no span id")

	line := lastLine(t, &buf)
	assertFieldCount(t, line, "trace_id", 1)
	assertFieldCount(t, line, "span_id", 0)
}

func lastLine(t *testing.T, buf *bytes.Buffer) string {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) == 0 || lines[0] == "" {
		t.Fatal("no log output")
	}
	return lines[len(lines)-1]
}

func field(t *testing.T, line, key string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("parse log line: %v (%s)", err, line)
	}
	v, _ := m[key].(string)
	return v
}

// assertFieldCount 直接数原始行里 key 出现的次数：重复 key 是 JSON 解析看不出来的。
func assertFieldCount(t *testing.T, line, key string, want int) {
	t.Helper()
	if got := strings.Count(line, `"`+key+`":`); got != want {
		t.Errorf("%s appears %d times, want %d: %s", key, got, want, line)
	}
}

// Dur 默认输出整数毫秒（3.546s → 3546），与 latency_ms / cost_ms 同构。
func TestDurDefaultsToIntegerMilliseconds(t *testing.T) {
	var buf bytes.Buffer
	Init(WithWriter(&buf))

	Ctx(context.Background()).Info().Dur("elapsed", 3546*time.Millisecond+392*time.Microsecond).Msg("done")

	line := lastLine(t, &buf)
	assertFieldCount(t, line, "elapsed", 1)
	if got := fieldNumber(t, line, "elapsed"); got != 3546 {
		t.Errorf("elapsed = %v, want 3546 (integer ms)", got)
	}
}

func fieldNumber(t *testing.T, line, key string) float64 {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("parse log line: %v (%s)", err, line)
	}
	v, _ := m[key].(float64)
	return v
}
