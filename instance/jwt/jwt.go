package jwt

import (
	"sync"

	jwtcfg "github.com/kyle-hy/component/config/jwt"
	jwtcom "github.com/kyle-hy/component/jwt"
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
