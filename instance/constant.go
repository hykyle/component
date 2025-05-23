package instance

import (
	"errors"
)

// 常量定义
const (
	TeamMaxUserCount = 4
	MaxCCPoolSize    = 2048
)

// 常用错误
var (
	ErrNotFound = errors.New("not found")     // 不存在
	ErrNotConds = errors.New("not condition") // 缺失条件
)
