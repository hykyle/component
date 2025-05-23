package segm

import (
	"github.com/huichen/sego"
	"github.com/kyle-hy/common/loader"
)

// Segm 地市词典
type Segm struct {
	Seg *sego.Segmenter // 分词器
}

// NewSegm 创建分词器对象
func NewSegm() *Segm {
	t := &Segm{
		Seg: &sego.Segmenter{},
	}
	return t
}

// LoadCfg 加载分词器字典配置文件
func (s *Segm) LoadCfg(name string) {
	s.Seg.LoadDictionary(loader.FirstExistConfDir(name))
}
