package obs

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/lpphub/gost/log"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// ChildSpan 返回的 ctx 打日志时，span_id 是子 span 的；父 ctx 打日志仍是父 span 的（同 trace_id）。
func TestChildSpanBindsItsOwnSpan(t *testing.T) {
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf), log.WithHook(log.TraceHook{SpanID: true}))
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(old)
		_ = tp.Shutdown(context.Background())
	})

	parentCtx, parent := Start(context.Background(), "parent")
	defer parent.End()
	childCtx, child := ChildSpan(parentCtx, "child")
	defer child.End()

	log.Ctx(parentCtx).Info().Msg("on parent")
	log.Ctx(childCtx).Info().Msg("on child")

	out := buf.String()
	if !strings.Contains(out, parent.SpanContext().SpanID().String()) {
		t.Errorf("parent line should carry parent span_id: %s", out)
	}
	if !strings.Contains(out, child.SpanContext().SpanID().String()) {
		t.Errorf("child line should carry child span_id: %s", out)
	}
	if strings.Count(out, child.SpanContext().TraceID().String()) != 2 {
		t.Errorf("both lines should share one trace_id: %s", out)
	}
}
