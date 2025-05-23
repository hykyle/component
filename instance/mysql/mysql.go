package mysql

import (
	"sync"

	mCfg "github.com/kyle-hy/component/config/mysql"
	"github.com/kyle-hy/component/dao"
	"gorm.io/gorm"
)

// 模块唯一全局变量
var mySQLHelper *gorm.DB
var mySQLOnce sync.Once

// Inst .
func Inst() *gorm.DB {
	mySQLOnce.Do(func() {
		mySQLHelper = dao.NewMysqlHelper(&mCfg.C.DBCfg)
	})
	return mySQLHelper
}
