package obs

import (
	"github.com/lpphub/gost/obs"
	"github.com/redis/go-redis/v9"
)

// Deprecated: 用 obs.Redis(client, obs.WithRedisTrace())。
func Redis(client *redis.Client) *redis.Client { return obs.Redis(client, obs.WithRedisTrace()) }
