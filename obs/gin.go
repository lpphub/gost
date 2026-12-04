package obs

import (
	"bytes"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lpphub/gost/log"
	"github.com/rs/zerolog"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

// GinOption 配置请求日志。
type GinOption func(*ginConfig)

// WithSkipPaths 跳过指定路由的请求日志（健康检查、metrics 等）。
func WithSkipPaths(paths ...string) GinOption {
	return func(cfg *ginConfig) {
		for _, p := range paths {
			if p != "" {
				cfg.skipPaths[p] = struct{}{}
			}
		}
	}
}

// WithAccessFields 追加请求日志字段（如 user_id / tenant）。
func WithAccessFields(fn func(c *gin.Context) map[string]any) GinOption {
	return func(cfg *ginConfig) {
		cfg.fields = append(cfg.fields, fn)
	}
}

// WithResponseBody 把响应体带进日志（按 maxLen 截断）。
func WithResponseBody(maxLen int) GinOption {
	return func(cfg *ginConfig) {
		cfg.response = true
		cfg.maxBodyLen = maxLen
	}
}

type ginConfig struct {
	skipPaths  map[string]struct{}
	fields     []func(c *gin.Context) map[string]any
	response   bool
	maxBodyLen int
}

// Gin 返回 Gin 的埋点中间件：先 otelgin 开请求 span，再记一条 access log。
// access log 里的 trace_id/span_id 由 TraceHook 从 ctx 补，这里只负责让 logger 携带 ctx。
// 服务名沿用 Init 里给的那个，不必每个路由再写一遍。
func Gin(opts ...GinOption) []gin.HandlerFunc {
	cfg := &ginConfig{skipPaths: make(map[string]struct{})}
	for _, opt := range opts {
		opt(cfg)
	}
	return []gin.HandlerFunc{
		otelgin.Middleware(service),
		requestLog(cfg),
	}
}

func requestLog(cfg *ginConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		if _, ok := cfg.skipPaths[path]; ok {
			c.Next()
			return
		}

		ctx := log.Bind(c.Request.Context())
		c.Request = c.Request.WithContext(ctx)

		start := time.Now()
		var ww *bodyCaptureWriter
		if cfg.response {
			ww = &bodyCaptureWriter{ResponseWriter: c.Writer, limit: cfg.maxBodyLen}
			c.Writer = ww
		}

		c.Next()

		status := c.Writer.Status()
		l := log.Ctx(ctx)
		var ev *zerolog.Event
		if status >= http.StatusInternalServerError {
			ev = l.Error()
		} else {
			ev = l.Info()
		}

		ev = ev.
			Int("status", status).
			Int64("elapsed_ms", time.Since(start).Milliseconds()).
			Str("method", c.Request.Method).
			Str("path", c.Request.RequestURI)

		if msgs := c.Errors.Errors(); len(msgs) > 0 {
			ev = ev.Strs("error", msgs)
		}
		if ww != nil {
			ev = ev.Str("response", ww.captured())
		}
		for _, fn := range cfg.fields {
			for k, v := range fn(c) {
				ev = ev.Interface(k, v)
			}
		}
		ev.Msg("http access")
	}
}

// bodyCaptureWriter 只缓存前 limit 个字节：日志本来也只取这么多，没必要把整个响应体留在内存里。
type bodyCaptureWriter struct {
	gin.ResponseWriter
	body  bytes.Buffer
	limit int
}

func (w *bodyCaptureWriter) Write(b []byte) (int, error) {
	w.capture(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyCaptureWriter) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

func (w *bodyCaptureWriter) capture(b []byte) {
	if w.limit <= 0 || w.body.Len() >= w.limit {
		return
	}
	room := w.limit - w.body.Len()
	if len(b) > room {
		b = b[:room]
	}
	w.body.Write(b)
}

func (w *bodyCaptureWriter) captured() string {
	if w.limit > 0 && w.body.Len() >= w.limit {
		return w.body.String() + " ...[truncated]"
	}
	return w.body.String()
}
