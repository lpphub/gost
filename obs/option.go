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

// ---- GORM ----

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

// ---- Redis ----

type redisOptions struct {
	cfg   RedisConfig
	trace bool
}

// RedisOption 配置 Redis 埋点。
type RedisOption func(*redisOptions)

// WithRedisConfig 设定日志阈值与级别（默认只记慢命令与错误）。
func WithRedisConfig(cfg RedisConfig) RedisOption { return func(o *redisOptions) { o.cfg = cfg } }

// WithRedisTrace 额外给每条命令建 span。
func WithRedisTrace() RedisOption { return func(o *redisOptions) { o.trace = true } }
