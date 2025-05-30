package corscfg

import (
	"github.com/kyle-hy/common/loader"
)

// C 全局的默认配置
var C = Config{
	CORSCfg: Cfg{
		OpenCORS:         "false",
		AllowOrigin:      "*",
		AllowHeaders:     "Content-Type,AccessToken,X-Access-Token,X-CSRF-Token,Token,x-token,x-timestamp,tenant-id",
		AllowMethods:     "POST,GET,OPTIONS,DELETE,PATCH,PUT",
		ExposeHeaders:    "Content-Length,Access-Control-Allow-Origin,Access-Control-Allow-Headers,Content-Type",
		AllowCredentials: "true",
	},
}

// Cfg http 跨域配置(Cross-Origin Resource Sharing)
type Cfg struct {
	OpenCORS         string `json:"openCORS"`         // 是否开启跨域访问
	AllowOrigin      string `json:"allowOrigin"`      // 支持访问的域名，
	AllowHeaders     string `json:"allowHeaders"`     // 运行获取的响应头 请按照自己需求添加
	AllowMethods     string `json:"allowMethods"`     // 支持的http动作
	ExposeHeaders    string `json:"exposeHeaders"`    // 公开的响应头
	AllowCredentials string `json:"allowCredentials"` // 是否运行跨域鞋带cookie
}

// Config .
type Config struct {
	CORSCfg Cfg `json:"corsCfg"`
}

func init() {
	var cfg Config
	err := loader.TryLoadCfg(&cfg, "server.json")
	if err != nil {
		return
	}

	if cfg.CORSCfg.OpenCORS != "" {
		C.CORSCfg.OpenCORS = cfg.CORSCfg.OpenCORS
	}
	if cfg.CORSCfg.AllowOrigin != "" {
		C.CORSCfg.AllowOrigin = cfg.CORSCfg.AllowOrigin
	}
	if cfg.CORSCfg.AllowHeaders != "" {
		C.CORSCfg.AllowHeaders = cfg.CORSCfg.AllowHeaders
	}
	if cfg.CORSCfg.AllowMethods != "" {
		C.CORSCfg.AllowMethods = cfg.CORSCfg.AllowMethods
	}
	if cfg.CORSCfg.ExposeHeaders != "" {
		C.CORSCfg.ExposeHeaders = cfg.CORSCfg.ExposeHeaders
	}
	if cfg.CORSCfg.AllowCredentials != "" {
		C.CORSCfg.AllowCredentials = cfg.CORSCfg.AllowCredentials
	}

}
