package mysqlinst

import (
	"sync"

	"github.com/hykyle/component/config/mysqlcfg"
	"github.com/hykyle/component/dao"
	"gorm.io/gorm"
)

// 模块唯一全局变量
var mySQLHelper *gorm.DB
var mySQLOnce sync.Once

// Inst .
func Inst() *gorm.DB {
	mySQLOnce.Do(func() {
		mySQLHelper = dao.NewMysqlHelper(&mysqlcfg.C.DBCfg)
	})
	return mySQLHelper
}
