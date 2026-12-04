package log

import "github.com/lpphub/gost/obs"

// Deprecated: 用 obs.RedisConfig。
type RedisLogCfg = obs.RedisConfig

// Deprecated: 用 obs.NewRedisLogger。
func NewRedisLogger(cfg RedisLogCfg) *obs.RedisLogger { return obs.NewRedisLogger(cfg) }
