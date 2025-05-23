package docker

import (
	"sync"

	"github.com/docker/docker/client"
	cfg "github.com/kyle-hy/component/config/docker"
	compDoc "github.com/kyle-hy/component/docker"
)

// 模块唯一全局变量
var dockerCli *client.Client
var once sync.Once

// Inst .
func Inst() *client.Client {
	once.Do(func() {
		dockerCli = compDoc.New(cfg.C.DockerCfg.Host)
	})
	return dockerCli
}
