package obs

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/lpphub/gost/log"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// 一次请求产生一条 access log：带 status/path，且 trace_id 只出现一次（由 TraceHook 补）。
func TestGinAccessLogCarriesTraceOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	log.Init(log.WithWriter(&buf), log.WithHook(log.TraceHook{SpanID: true}))

	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.AlwaysSample()))
	old := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(old)
		_ = tp.Shutdown(context.Background())
	})

	r := gin.New()
	service = "gost-test"
	r.Use(Gin(WithSkipPaths("/health"))...)
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })
	r.GET("/health", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ping", nil))
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	out := buf.String()
	if got := strings.Count(out, `"trace_id":`); got != 1 {
		t.Errorf("trace_id appears %d times, want 1 (only the access log line): %s", got, out)
	}
	for _, want := range []string{`"path":"/ping"`, `"status":200`, `"latency_ms":`, "http access"} {
		if !strings.Contains(out, want) {
			t.Errorf("access log missing %q: %s", want, out)
		}
	}
	if strings.Contains(out, "/health") {
		t.Errorf("skipped path should not be logged: %s", out)
	}
}
