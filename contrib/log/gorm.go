// Package log 已弃用：实现搬到了 obs 包（obs.SQL / obs.Redis / obs.Gin）。
// 这里只保留兼容别名，v1.0 删除。
package log

import (
	"github.com/lpphub/gost/obs"
	gormlogger "gorm.io/gorm/logger"
)

// Deprecated: 用 obs.SQLConfig。
type GORMLogCfg = obs.SQLConfig

// Deprecated: 用 obs.NewSQLLogger。
func NewGORMLogger(cfg GORMLogCfg) gormlogger.Interface { return obs.NewSQLLogger(cfg) }
