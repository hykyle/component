package yoloinst

import (
	"sync"

	"github.com/kyle-hy/component/config/yolocfg"
	yoloComp "github.com/kyle-hy/component/yoloonnx"
)

// 模块唯一全局变量
var modelSession *yoloComp.ModelSession
var clientOnce sync.Once

// InstYolo yolo的onnx会话
func InstYolo() *yoloComp.ModelSession {
	clientOnce.Do(func() {
		modelSession = yoloComp.NewYolo(&yolocfg.C.YoloCfg)
	})
	return modelSession
}
