package jwtinst

import (
	"sync"

	"github.com/hykyle/component/config/jwtcfg"
	jwtcom "github.com/hykyle/component/jwt"
)

// 模块唯一全局变量
var jwtInst *jwtcom.JWT
var iwtOnce sync.Once

// Inst .
func Inst() *jwtcom.JWT {
	iwtOnce.Do(func() {
		jwtInst = jwtcom.NewJWT(&jwtcfg.C.JWTCfg)
	})
	return jwtInst
}
