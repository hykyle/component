package mysqlcfg

import (
	"fmt"

	"github.com/hykyle/common/loader"

	"github.com/hykyle/component/dao"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	DBCfg dao.Config `json:"dbCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
	if C.DBCfg.Host == "" || C.DBCfg.Port == 0 {
		panic("dbCfg is empty in server.json" + fmt.Sprintf("%+v", C))
	}
}
