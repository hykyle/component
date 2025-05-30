package zincinst

import (
	"sync"

	"github.com/kyle-hy/component/config/zinccfg"
	"github.com/kyle-hy/component/zinc"
)

// 模块唯一全局变量
var zincInst *zinc.Client
var zincOnce sync.Once

// Inst .
func Inst() *zinc.Client {
	zincOnce.Do(func() {
		zincInst = zinc.NewZincHelper(&zinccfg.C.ZincCfg)
	})
	return zincInst
}
