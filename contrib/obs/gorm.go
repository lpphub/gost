package obs

import (
	"github.com/lpphub/gost/obs"
	"gorm.io/gorm"
)

// Deprecated: 用 obs.SQL(db, obs.WithSQLTrace())。
func DB(db *gorm.DB, opts ...any) *gorm.DB { return obs.SQL(db, obs.WithSQLTrace()) }
