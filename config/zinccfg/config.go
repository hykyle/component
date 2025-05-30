package zinccfg

import (
	"github.com/kyle-hy/common/loader"

	"github.com/kyle-hy/component/zinc"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	ZincCfg zinc.Config `json:"zincCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
	if C.ZincCfg.Addr == "" {
		C.ZincCfg.Addr = "http://localhost:4080"
	}
	if C.ZincCfg.User == "" {
		C.ZincCfg.User = "admin"
	}
	if C.ZincCfg.Pswd == "" {
		C.ZincCfg.Pswd = "Complexpass#123"
	}
	if C.ZincCfg.Analyzer == "" {
		C.ZincCfg.Analyzer = zinc.GseSearch
	}
}
