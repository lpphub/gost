package obs

import "github.com/gin-gonic/gin"

// ---- Gin ----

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
