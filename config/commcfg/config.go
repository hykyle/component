package commcfg

import (
	"encoding/json"
	"fmt"

	"github.com/kyle-hy/common/loader"
)

// C 全局的默认配置
var C = Config{}

// Config 跨模块通用的配置
type Config struct {
	Comm map[string]interface{} `json:"comm"`
}

// Get 泛型函数，尝试将interface{}类型的数据转换为目标类型T
func Get[T any](key string) (T, error) {
	// 尝试获取配置项
	data, ok := C.Comm[key]
	if !ok {
		var zero T
		return zero, fmt.Errorf("not found %s", key)
	}

	// 尝试将 interface{} 类型的数据转换为 T 类型
	result, ok := data.(T)
	if !ok {
		var zero T
		return zero, fmt.Errorf("failed to convert data to type %T", zero)
	}
	return result, nil
}

func init() {
	loader.MustLoadCfg(&C, "comm.json")
	jd, _ := json.Marshal(C)
	fmt.Println(string(jd))
}
