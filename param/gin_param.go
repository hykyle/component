package param

import (
	"net/url"
	"strings"

	"github.com/kyle-hy/common/utils"

	"github.com/gin-gonic/gin"
)

// PathString 获取路径参数
func PathString(c *gin.Context, name string) string {
	return c.Param(name)
}

// PathInt 获取路径参数
func PathInt(c *gin.Context, name string) int {
	v := c.Param(name)
	return utils.StrToInt(v)
}

// PathInt32 获取路径参数
func PathInt32(c *gin.Context, name string) int32 {
	v := c.Param(name)
	return utils.StrToInt32(v)
}

// PathInt64 获取路径参数
func PathInt64(c *gin.Context, name string) int64 {
	v := c.Param(name)
	return utils.StrToInt64(v)
}

// String 获取get的query参数
func String(c *gin.Context, name string) string {
	if value, exist := c.GetQuery(name); exist {
		return value
	}
	return ""
}

// StringUnescape 获取get的query参数,url解码
func StringUnescape(c *gin.Context, name string) string {
	if value, exist := c.GetQuery(name); exist {
		unescape, err := url.QueryUnescape(value)
		if err == nil {
			value = unescape
		}
		return value
	}
	return ""
}

// DefaultString 获取get的query参数，不存在则返回默认值
func DefaultString(c *gin.Context, name string, defaultValue string) string {
	if value, exist := c.GetQuery(name); exist {
		return value
	}
	return defaultValue
}

// DefaultStringUnescape  获取ge的queryt参数，不存在则返回默认值,url解码
func DefaultStringUnescape(c *gin.Context, name string, defaultValue string) string {
	if value, exist := c.GetQuery(name); exist {
		unescape, err := url.QueryUnescape(value)
		if err == nil {
			value = unescape
		}
		return value
	}
	return defaultValue
}

// Int64 获取get的query参数
func Int64(c *gin.Context, name string) int64 {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt64(value)
	}
	return 0
}

// DefaultInt64 .
func DefaultInt64(c *gin.Context, name string, defaultValue int64) int64 {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt64(value)
	}
	return defaultValue
}

// Int32 .
func Int32(c *gin.Context, name string) int32 {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt32(value)
	}
	return 0
}

// DefaultInt32 .
func DefaultInt32(c *gin.Context, name string, defaultValue int32) int32 {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt32(value)
	}
	return defaultValue
}

// Int .
func Int(c *gin.Context, name string) int {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt(value)
	}
	return 0
}

// DefaultInt .
func DefaultInt(c *gin.Context, name string, defaultValue int) int {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToInt(value)
	}
	return defaultValue
}

// Bool .
func Bool(c *gin.Context, name string) bool {
	if value, exist := c.GetQuery(name); exist {
		return utils.StrToBool(value)
	}
	return false
}

// StringSplit 获取get的query参数，按分隔符拆分获取string列表
func StringSplit(c *gin.Context, name string, seps ...string) []string {
	sep := ","
	if len(seps) > 0 {
		sep = seps[0]
	}
	if value, exist := c.GetQuery(name); exist {
		value = strings.Trim(value, sep)
		return strings.Split(value, sep)
	}
	return []string{}
}

// StringArray .
func StringArray(c *gin.Context, name string) []string {
	v, _ := c.GetQueryArray(name)
	return v
}

// Int32Split 获取get的query参数，按分隔符拆分获取列表
func Int32Split(c *gin.Context, name string, seps ...string) []int32 {
	sep := ","
	if len(seps) > 0 {
		sep = seps[0]
	}
	if value, exist := c.GetQuery(name); exist {
		value = strings.Trim(value, sep)
		arr := strings.Split(value, sep)
		return utils.ArrayStrToInt32(arr)
	}
	return []int32{}
}

// Int32Array .
func Int32Array(c *gin.Context, name string) []int32 {
	v := c.QueryArray(name)
	return utils.ArrayStrToInt32(v)
}

// Int64Split 获取get的query参数，按分隔符拆分获取列表
func Int64Split(c *gin.Context, name string, seps ...string) []int64 {
	sep := ","
	if len(seps) > 0 {
		sep = seps[0]
	}
	if value, exist := c.GetQuery(name); exist {
		value = strings.Trim(value, sep)
		arr := strings.Split(value, sep)
		return utils.ArrayStrToInt64(arr)
	}
	return []int64{}
}

// Int64Array .
func Int64Array(c *gin.Context, name string) []int64 {
	v := c.QueryArray(name)
	return utils.ArrayStrToInt64(v)
}

// IntSplit 获取get的query参数，按分隔符拆分获取列表
func IntSplit(c *gin.Context, name string, seps ...string) []int {
	sep := ","
	if len(seps) > 0 {
		sep = seps[0]
	}
	if value, exist := c.GetQuery(name); exist {
		value = strings.Trim(value, sep)
		arr := strings.Split(value, sep)
		return utils.ArrayStrToInt(arr)
	}
	return []int{}
}

// IntArray .
func IntArray(c *gin.Context, name string) []int {
	v := c.QueryArray(name)
	return utils.ArrayStrToInt(v)
}

// PostString .
func PostString(c *gin.Context, name string) string {
	if value, exist := c.GetPostForm(name); exist {
		return value
	}
	return ""
}

// PostStringUnescape .
func PostStringUnescape(c *gin.Context, name string) string {
	if value, exist := c.GetPostForm(name); exist {
		unescape, err := url.QueryUnescape(value)
		if err == nil {
			value = unescape
		}
		return value
	}
	return ""
}

// PostDefaultString .
func PostDefaultString(c *gin.Context, name string, defaultValue string) string {
	if value, exist := c.GetPostForm(name); exist {
		return value
	}
	return defaultValue
}

// PostDefaultStringUnescape .
func PostDefaultStringUnescape(c *gin.Context, name string, defaultValue string) string {
	if value, exist := c.GetPostForm(name); exist {
		unescape, err := url.QueryUnescape(value)
		if err == nil {
			value = unescape
		}
		return value
	}
	return defaultValue
}

// PostInt64 .
func PostInt64(c *gin.Context, name string) int64 {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt64(value)
	}
	return 0
}

// PostDefaultInt64 .
func PostDefaultInt64(c *gin.Context, name string, defaultValue int64) int64 {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt64(value)
	}
	return defaultValue
}

// PostInt32 .
func PostInt32(c *gin.Context, name string) int32 {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt32(value)
	}
	return 0
}

// PostDefaultInt32 .
func PostDefaultInt32(c *gin.Context, name string, defaultValue int32) int32 {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt32(value)
	}
	return defaultValue
}

// PostInt .
func PostInt(c *gin.Context, name string) int {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt(value)
	}
	return 0
}

// PostDefaultInt .
func PostDefaultInt(c *gin.Context, name string, defaultValue int) int {
	if value, exist := c.GetPostForm(name); exist {
		return utils.StrToInt(value)
	}
	return defaultValue
}

// PostStringArray .
func PostStringArray(c *gin.Context, name string) []string {
	return c.PostFormArray(name)
}

// PostStringArrayUnescape .
func PostStringArrayUnescape(c *gin.Context, name string) []string {
	values := []string{}
	array := c.PostFormArray(name)
	for _, value := range array {
		unescape, err := url.QueryUnescape(value)
		if err == nil {
			value = unescape
		}
		values = append(values, value)
	}
	return values
}

// PostInt32Array .
func PostInt32Array(c *gin.Context, name string) []int32 {
	return utils.ArrayStrToInt32(c.PostFormArray(name))
}

// PostInt64Array .
func PostInt64Array(c *gin.Context, name string) []int64 {
	return utils.ArrayStrToInt64(c.PostFormArray(name))
}
