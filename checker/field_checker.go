package checker

import (
	"os"
	"reflect"
	"strings"
	"unsafe"
)

var isDev = strings.ToLower(os.Getenv("GO_ENV")) != "prod"

// Bind 对目标字段进行赋值、并绑定源字段已处理标记
func Bind[T any](ck *FieldChecker, dst *T, src *T) {
	if src != nil {
		*dst = *src
	}

	if ck.dev {
		// 通过target指针地址，自动查找对应的字段名
		ptr := uintptr(unsafe.Pointer(src))
		fieldName, ok := ck.ptrToField[ptr]
		if !ok {
			panic("Bind: 源变量不是被检查的结构体字段")
		}
		ck.fieldMark[fieldName] = true
	}
}

// Ignore 泛型：自动推导源字段名，杜绝拼写错误 ✅
func Ignore[T any](ck *FieldChecker, src *T) {
	if ck.dev {
		ptr := uintptr(unsafe.Pointer(src))
		fieldName, ok := ck.ptrToField[ptr]
		if !ok {
			panic("Ignore: 源变量不是被检查的结构体字段")
		}
		ck.fieldMark[fieldName] = true
	}
}

// Validate 检查未处理的字段
func Validate(ck *FieldChecker) []string {
	return ck.Validate()
}

// FieldChecker 结构体字段检测器，确保所有字段都被处理或显式忽略
// 开发环境(GO_ENV!=prod)：反射扫描字段，漏处理则panic
// 生产环境(GO_ENV==prod)：关闭所有检查，零性能损耗
type FieldChecker struct {
	dev        bool               // 运行环境判断
	fieldMark  map[string]bool    // 字段处理标记
	ptrToField map[uintptr]string // 字段指针地址->字段名
}

// NewFieldChecker 自适应支持结构体或结构体指针的字段检测
func NewFieldChecker(srcObj any) *FieldChecker {
	// 生产环境直接跳过反射相关的逻辑
	devMode := isDev
	if !devMode {
		return &FieldChecker{dev: false}
	}

	// 反射并自动解引用指针
	val := reflect.ValueOf(srcObj)
	elemVal := val
	if val.Kind() == reflect.Pointer {
		elemVal = val.Elem()
	}

	// 必须是结构体
	if elemVal.Kind() != reflect.Struct {
		panic("NewFieldChecker: 只支持结构体或结构体指针")
	}

	checker := &FieldChecker{
		dev:        true,
		fieldMark:  make(map[string]bool),
		ptrToField: make(map[uintptr]string),
	}

	// 遍历所有字段：缓存字段名 + 字段地址映射
	typ := elemVal.Type()
	for i := 0; i < elemVal.NumField(); i++ {
		field := typ.Field(i)
		fieldName := field.Name
		checker.fieldMark[fieldName] = false

		// 缓存：字段指针地址 -> 字段名（用于Bind自动推导）
		fieldPtr := elemVal.Field(i).UnsafeAddr()
		checker.ptrToField[fieldPtr] = fieldName
	}

	return checker
}

// Handle 处理fn函数逻辑并绑定源字段已处理标记
func (c *FieldChecker) Handle(field string, fn func()) {
	fn()
	if c.dev {
		c.fieldMark[field] = true
	}
}

// Ignore 显式忽略字段
func (c *FieldChecker) Ignore(field string) {
	if c.dev {
		c.fieldMark[field] = true
	}
}

// Validate 检查未处理的字段
func (c *FieldChecker) Validate() []string {
	if !c.dev {
		return nil
	}

	var unprocessed []string
	for field, processed := range c.fieldMark {
		if !processed {
			unprocessed = append(unprocessed, field)
		}
	}
	return unprocessed
}
