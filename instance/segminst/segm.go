package segminst

import (
	"sync"

	"github.com/huichen/sego"
	"github.com/kyle-hy/component/segm"
)

var segInst *segm.Segm // 模块唯一全局变量
var once sync.Once     // 加载配置与单例初始化分开时，使用init加载配置，使用once创建单例

func init() {
	segInst = segm.NewSegm()
	segInst.LoadCfg("dictionary.txt")
}

// Inst 返回分词器
func Inst() *sego.Segmenter {
	return segInst.Seg
}

// Segm 返回分词器封装
func Segm() *segm.Segm {
	return segInst
}
