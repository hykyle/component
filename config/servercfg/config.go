package servercfg

import (
	"github.com/kyle-hy/common/loader"
)

// 全局的配置
var (
	C Config
)

// 环境名
const (
	// 开发环境
	EnvDev = "dev"
	// 测试环境
	EnvTest = "test"
	// 生成环境
	EnvPro = "pro"
	// 日志等级
	LevelInfo = "info"
)

// Config .
type Config struct {
	Env     string `json:"env"`     // 运行的环境
	Addr    string `json:"addr"`    // 监听地址
	Level   string `json:"level"`   // 日志等级
	LogFile string `json:"logFile"` // 日志文件
}

func init() {
	loader.MustLoadCfg(&C, "server.json")
	if C.Env == "" {
		C.Env = EnvPro
	}
	if C.Level == "" {
		C.Level = LevelInfo
	}
}
