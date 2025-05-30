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
}
