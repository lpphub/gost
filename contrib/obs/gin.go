// Package obs 已弃用：内容搬到顶层 obs 包（obs.Gin）。v1.0 删除。
package obs

import (
	"github.com/gin-gonic/gin"
	"github.com/lpphub/gost/contrib/log"
	"github.com/lpphub/gost/obs"
)

// Deprecated: 用 obs.Gin（已含 otelgin + access log）。
func GinObs(serviceName string, logOpts ...log.RequestLogOption) []gin.HandlerFunc {
	return obs.Gin(serviceName)
}

// Deprecated: 用 obs.Gin。
func Gin(serviceName string) gin.HandlerFunc {
	h := obs.Gin(serviceName)
	return h[0]
}
