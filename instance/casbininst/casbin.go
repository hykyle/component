package casbininst

import (
	"sync"

	"github.com/kyle-hy/common/loader"
	"github.com/kyle-hy/component/instance/mysqlinst"

	"github.com/casbin/casbin/v2"
	adapter "github.com/casbin/gorm-adapter/v3"
)

// 模块唯一全局变量
var casbinInst *casbin.Enforcer
var casbinOnce sync.Once

// Inst .
func Inst() *casbin.Enforcer {
	casbinOnce.Do(func() {
		a, err := adapter.NewAdapterByDB(mysqlinst.Inst())
		if err != nil {
			panic(err.Error())
		}
		cfgFile := loader.FirstExistConfDir("rbac_model.conf")
		enforcer, err := casbin.NewEnforcer(cfgFile, a)
		if err != nil {
			panic(err.Error())
		}
		err = enforcer.LoadPolicy()
		if err != nil {
			panic(err.Error())
		}
		casbinInst = enforcer
	})
	return casbinInst
}
