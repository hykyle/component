package elasticinst

import (
	"sync"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/kyle-hy/component/config/elasticcfg"
	escom "github.com/kyle-hy/component/elastic"
)

// 模块唯一全局变量
var esHelper *elasticsearch.Client
var esOnce sync.Once

// Inst .
func Inst() *elasticsearch.Client {
	esOnce.Do(func() {
		esHelper = escom.NewESHelper(&elasticcfg.C.ESCfg)
	})
	return esHelper
}
