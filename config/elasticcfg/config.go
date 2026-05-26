package elasticcfg

import (
	"github.com/hykyle/common/loader"

	es "github.com/hykyle/component/elastic"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	ESCfg es.Config `json:"esCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
	if len(C.ESCfg.Addr) == 0 {
		C.ESCfg.Addr = []string{"http://127.0.0.1:9200"}
	}
}
