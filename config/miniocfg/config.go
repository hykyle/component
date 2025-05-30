package miniocfg

import (
	"fmt"

	"github.com/kyle-hy/common/loader"
	"github.com/kyle-hy/component/minio"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	MinioCfg minio.Config `json:"minioCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
	if C.MinioCfg.Endpoint == "" ||
		C.MinioCfg.AccessKey == "" ||
		C.MinioCfg.SecretKey == "" ||
		C.MinioCfg.BucketName == "" {
		panic("minioCfg is empty in server.json" + fmt.Sprintf("%+v", C))
	}
}
