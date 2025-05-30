package dockerinst

import (
	"sync"

	"github.com/docker/docker/client"
	"github.com/kyle-hy/component/config/dockercfg"
	compDoc "github.com/kyle-hy/component/docker"
)

// 模块唯一全局变量
var dockerCli *client.Client
var once sync.Once

// Inst .
func Inst() *client.Client {
	once.Do(func() {
		dockerCli = compDoc.New(dockercfg.C.DockerCfg.Host)
	})
	return dockerCli
}
