package elastic

import (
	"github.com/elastic/go-elasticsearch/v8"
)

// Config 数据库配置
type Config struct {
	Addr   []string `json:"addr"`   // 数据库地址
	Name   string   `json:"name"`   // 数据库名称
	User   string   `json:"user"`   // 数据库用户
	Pswd   string   `json:"pswd"`   // 数据库密码
	APIKey string   `json:"apiKey"` // 秘钥
}

// NewESHelper 构建elasticsearch连接
func NewESHelper(conf *Config) *elasticsearch.Client {
	cfg := elasticsearch.Config{
		Addresses: conf.Addr,
		Username:  conf.Name,
		Password:  conf.Pswd,
		APIKey:    conf.APIKey,
	}

	esc, err := elasticsearch.NewClient(cfg)
	if err != nil {
		panic(err)
	}

	return esc
}
