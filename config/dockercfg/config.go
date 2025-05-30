package dockercfg

import (
	"github.com/kyle-hy/common/loader"

	"github.com/kyle-hy/component/docker"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	DockerCfg docker.Config `json:"dockerCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
}
