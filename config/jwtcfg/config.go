package jwtcfg

import (
	"github.com/kyle-hy/common/loader"
	"github.com/kyle-hy/common/utils"

	"github.com/kyle-hy/component/jwt"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	JWTCfg jwt.Config `json:"jwtCfg"`
}

func init() {
	loader.TryLoadCfg(&C, "server.json")
	if C.JWTCfg.Key == "" {
		C.JWTCfg.Key = utils.RandStr(8)

	}
	if C.JWTCfg.Duration <= 0 {
		C.JWTCfg.Duration = 3600 * 24 * 7
	}
}
