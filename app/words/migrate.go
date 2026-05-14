package words

import (
	"github.com/canfire/goar/dbtools"
	"gorm.io/gorm"
)

// InitDB 在指定数据库上创建本模块所需的所有表.
//
// 应在应用启动阶段调用, 通常在 dbtools.InitMutilDBConn 之后.
func InitDB(db *gorm.DB) error {
	return dbtools.InitModel(db,
		&Word{},
		&WordImage{},
		&WordSentence{},
		&WordPrerequisite{},
		&UserWordProgress{},
		&ReviewLog{},
	)
}
