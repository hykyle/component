package yoloonnx

import (
	"sync"

	yoloCfg "github.com/kyle-hy/component/config/yoloonnx"
	yoloComp "github.com/kyle-hy/component/yoloonnx"
)

// 模块唯一全局变量
var modelSession *yoloComp.ModelSession
var clientOnce sync.Once

// InstYolo yolo的onnx会话
func InstYolo() *yoloComp.ModelSession {
	clientOnce.Do(func() {
		modelSession = yoloComp.NewYolo(&yoloCfg.C.YoloCfg)
	})
	return modelSession
}
