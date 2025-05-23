package yoloonnx

import (
	"fmt"

	"github.com/kyle-hy/common/loader"

	yolo "github.com/kyle-hy/component/yoloonnx"
)

// 全局的配置
var (
	C Config
)

// Config .
type Config struct {
	YoloCfg yolo.Config `json:"yoloCfg"`
}

func init() {
	loader.MustLoadCfg(&C, "yolo_onnx.json")
	if C.YoloCfg.ModelPath == "" || C.YoloCfg.OnnxLibPath == "" || len(C.YoloCfg.Classes) == 0 {
		panic("YoloCfg has empty in yolo_onnx.json" + fmt.Sprintf("%+v", C))
	}
}
